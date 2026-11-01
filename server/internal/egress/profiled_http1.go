package egress

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"

	utls "github.com/bogdanfinn/utls"
	"golang.org/x/net/http2"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

func doProfiledRoundTrip(
	ctx context.Context,
	dial func(context.Context, string, string) (net.Conn, error),
	target target,
	profile profilecatalog.ClientProfile,
	tlsConfig profiledTLSConfig,
	req profiledRequest,
) (*http.Response, net.Conn, error) {
	address := net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10))

	conn, err := dial(ctx, "tcp", address)
	if err != nil {
		return nil, nil, fmt.Errorf("dial profiled target: %w", err)
	}

	closeOnError := func(err error) (*http.Response, net.Conn, error) {
		_ = conn.Close()

		return nil, nil, err
	}

	if req.request.URL.Scheme == schemeHTTPS {
		profiledConn, tlsErr := upgradeProfiledTLS(ctx, conn, target.host, profile.GetClientHelloID(), tlsConfig)
		if tlsErr != nil {
			return closeOnError(tlsErr)
		}

		conn = profiledConn
	}

	stopCancellationWatch := watchProfiledCancellation(ctx, conn)

	response, err := roundTripProfiledProtocol(req, conn, profile)
	if err != nil {
		stopCancellationWatch()

		return closeOnError(err)
	}

	response.Body = &profiledWatchedBody{ReadCloser: response.Body, stop: stopCancellationWatch}

	return response, conn, nil
}

func upgradeProfiledTLS(ctx context.Context, conn net.Conn, host string, profile utls.ClientHelloID, config profiledTLSConfig) (*utls.UConn, error) {
	profiledConn := utls.UClient(conn, &utls.Config{
		ServerName:         host,
		RootCAs:            config.rootCAs,
		InsecureSkipVerify: config.insecureSkipVerify,
		ClientSessionCache: config.sessionCache,
		OmitEmptyPsk:       true,
	}, profile, true, false, true)

	err := profiledConn.HandshakeContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("profiled TLS handshake: %w", err)
	}

	return profiledConn, nil
}

func roundTripProfiledProtocol(req profiledRequest, conn net.Conn, profile profilecatalog.ClientProfile) (*http.Response, error) {
	if stateConn, ok := conn.(interface{ ConnectionState() utls.ConnectionState }); ok && stateConn.ConnectionState().NegotiatedProtocol == http2.NextProtoTLS {
		return doProfiledHTTP2(req, conn, newProfiledHTTP2Config(profile))
	}

	return doProfiledHTTP1(req, conn)
}

func doProfiledHTTP1(req profiledRequest, conn net.Conn) (*http.Response, error) {
	wire, err := encodeProfiledHTTP1Request(req)
	if err != nil {
		return nil, err
	}

	_, err = conn.Write(wire)
	if err != nil {
		return nil, fmt.Errorf("write profiled HTTP/1.1 request: %w", err)
	}

	return readProfiledHTTP1Response(bufio.NewReader(conn), req.request)
}

func encodeProfiledHTTP1Request(req profiledRequest) ([]byte, error) {
	var wire bytes.Buffer

	requestURI := req.request.URL.RequestURI()
	if requestURI == "" {
		requestURI = "/"
	}

	fmt.Fprintf(&wire, "%s %s HTTP/1.1\r\nHost: %s\r\n", req.request.Method, requestURI, req.request.URL.Host)

	for _, name := range req.headerOrder {
		for _, value := range req.request.Header.Values(name) {
			fmt.Fprintf(&wire, "%s: %s\r\n", http.CanonicalHeaderKey(name), value)
		}
	}

	if req.request.ContentLength > 0 {
		fmt.Fprintf(&wire, "Content-Length: %d\r\n", req.request.ContentLength)
	}

	wire.WriteString("Connection: close\r\n\r\n")

	if req.request.Body != nil {
		body, err := io.ReadAll(req.request.Body)
		if err != nil {
			return nil, fmt.Errorf("read profiled HTTP/1.1 request body: %w", err)
		}

		wire.Write(body)
	}

	return wire.Bytes(), nil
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
