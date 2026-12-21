package egress

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"

	utls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"

	"github.com/beremaran/straw/server/internal/egress/profilecatalog"
)

func (e *Executor) doProfiledRoundTrip(
	ctx context.Context,
	dials []profiledDialFunc,
	target target,
	profile profilecatalog.ClientProfile,
	sessionCache utls.ClientSessionCache,
	req outboundRequest,
) (*http.Response, net.Conn, error) {
	address := net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10))

	var lastErr error

	for _, dial := range dials {
		if ctx.Err() != nil {
			break
		}

		conn, err := dial(ctx, "tcp", address)
		if err != nil {
			lastErr = fmt.Errorf("dial profiled target: %w", err)
			if errors.Is(err, errProfiledDialTargetRejected) || ctx.Err() != nil {
				break
			}

			continue
		}

		if req.request.URL.Scheme == schemeHTTPS {
			profiledConn, tlsErr := e.upgradeProfiledTLS(ctx, conn, target.host, profile.GetClientHelloID(), sessionCache)
			if tlsErr != nil {
				_ = conn.Close()
				lastErr = tlsErr
				if ctx.Err() != nil {
					break
				}

				continue
			}

			conn = profiledConn
		}

		stopCancellationWatch := watchProfiledCancellation(ctx, conn)

		response, err := roundTripProfiledProtocol(req, conn, profile)
		if err != nil {
			stopCancellationWatch()
			_ = conn.Close()

			return nil, nil, err
		}

		response.Body = &profiledWatchedBody{ReadCloser: response.Body, stop: stopCancellationWatch}

		return response, conn, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("dial profiled target: %w", ctx.Err())
	}

	return nil, nil, lastErr
}

func (e *Executor) newUTLSConfig(host string, sessionCache utls.ClientSessionCache) *utls.Config {
	base := e.tlsClientConfig(host, nil)

	return &utls.Config{
		ServerName:         base.ServerName,
		RootCAs:            base.RootCAs,
		InsecureSkipVerify: base.InsecureSkipVerify,
		ClientSessionCache: sessionCache,
		OmitEmptyPsk:       true,
	}
}

func (e *Executor) upgradeProfiledTLS(ctx context.Context, conn net.Conn, host string, profile utls.ClientHelloID, sessionCache utls.ClientSessionCache) (*utls.UConn, error) {
	profiledConn := utls.UClient(conn, e.newUTLSConfig(host, sessionCache), profile, true, false, true)

	err := profiledConn.HandshakeContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("profiled TLS handshake: %w", err)
	}

	return profiledConn, nil
}

func roundTripProfiledProtocol(req outboundRequest, conn net.Conn, profile profilecatalog.ClientProfile) (*http.Response, error) {
	if stateConn, ok := conn.(interface{ ConnectionState() utls.ConnectionState }); ok && stateConn.ConnectionState().NegotiatedProtocol == http2.NextProtoTLS {
		return doProfiledHTTP2(req, conn, newProfiledHTTP2Config(profile))
	}

	return doProfiledHTTP1(req, conn)
}

func doProfiledHTTP1(req outboundRequest, conn net.Conn) (*http.Response, error) {
	if err := writeProfiledHTTP1Request(conn, req); err != nil {
		return nil, err
	}

	return readProfiledHTTP1Response(bufio.NewReader(conn), req.request)
}

func writeProfiledHTTP1Request(w io.Writer, req outboundRequest) error {
	var header bytes.Buffer

	requestURI := req.request.URL.RequestURI()
	if requestURI == "" {
		requestURI = "/"
	}

	fmt.Fprintf(&header, "%s %s HTTP/1.1\r\nHost: %s\r\n", req.request.Method, requestURI, req.request.URL.Host)

	for _, name := range req.headerOrder {
		for _, value := range req.request.Header.Values(name) {
			fmt.Fprintf(&header, "%s: %s\r\n", http.CanonicalHeaderKey(name), value)
		}
	}

	if req.request.ContentLength > 0 {
		fmt.Fprintf(&header, "Content-Length: %d\r\n", req.request.ContentLength)
	}

	header.WriteString("Connection: close\r\n\r\n")

	if _, err := w.Write(header.Bytes()); err != nil {
		return fmt.Errorf("write profiled HTTP/1.1 request headers: %w", err)
	}

	if req.request.Body != nil {
		if _, err := io.Copy(w, req.request.Body); err != nil {
			return fmt.Errorf("write profiled HTTP/1.1 request body: %w", err)
		}
	}

	return nil
}

func readProfiledHTTP1Response(reader *bufio.Reader, request *http.Request) (*http.Response, error) {
	for {
		response, err := http.ReadResponse(reader, request)
		if err != nil {
			return nil, fmt.Errorf("read profiled HTTP/1.1 response: %w", err)
		}

		if response.StatusCode >= 200 || response.StatusCode == http.StatusSwitchingProtocols {
			return response, nil
		}

		_ = response.Body.Close()
	}
}
