package egress

import (
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	utls "github.com/bogdanfinn/utls"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type profiledResponse struct {
	statusCode int
	header     http.Header
	trailer    http.Header
	body       io.ReadCloser
}

type profiledTLSConfig struct {
	rootCAs            *x509.CertPool
	insecureSkipVerify bool
	sessionCache       utls.ClientSessionCache
}

var errProfiledDialTargetRejected = errors.New("profiled dial target rejected")

// profiledDial selects the dial hook for a profiled request: the upstream proxy
// when resolution is remote, otherwise the first validated IP.
func (e *Executor) profiledDial(ctx context.Context, target target, start *strawpb.RequestStart) (func(context.Context, string, string) (net.Conn, error), *executionError) {
	if start.GetDestinationPolicy().GetResolutionMode() == strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return e.profiledProxyDialContext(ctx, target, start.GetUpstreamProxy()), nil
	}

	ips, failure := e.validatedIPs(ctx, target.host, start.GetDestinationPolicy())
	if failure != nil {
		return nil, failure
	}

	if len(ips) == 0 {
		return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE, dnsNoRecordsFact)
	}

	return e.profiledDialContext(ctx, target, ips[0]), nil
}

// doProfiledRequest executes one named profile request. Resolution is done by
// Straw before the profile dial hook is installed; the hook only accepts
// the original host/port and always dials the selected validated IP.
func (e *Executor) doProfiledRequest(ctx context.Context, target target, start *strawpb.RequestStart, body []byte) (profiledResponse, func(), *executionError) {
	profileName := start.GetFingerprintInstruction().GetProfileName()

	profile, ok := executableFingerprintProfiles[profileName]
	if !ok {
		return profiledResponse{}, func() {}, executorFailure(strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT, unsupportedFingerprint)
	}

	dial, dialFailure := e.profiledDial(ctx, target, start)
	if dialFailure != nil {
		return profiledResponse{}, func() {}, dialFailure
	}

	req, requestFailure := buildOutboundRequest(ctx, start, body)
	if requestFailure != nil {
		return profiledResponse{}, func() {}, requestFailure
	}

	req.request.Close = true

	resp, conn, err := doProfiledRoundTrip(ctx, dial, target, profile, profiledTLSConfig{
		rootCAs:            e.rootCAs,
		insecureSkipVerify: e.insecureSkipVerify,
		sessionCache:       e.profileSessionCaches[profileName],
	}, req)
	if err != nil {
		return profiledResponse{}, func() {}, mapHTTPError(ctx, err)
	}

	keepBodyOpen := false
	defer func() {
		if !keepBodyOpen {
			_ = resp.Body.Close()
			_ = conn.Close()
		}
	}()

	closeResponse := func() {
		_ = resp.Body.Close()
		_ = conn.Close()
	}

	result := profiledResponse{
		statusCode: resp.StatusCode,
		header:     resp.Header,
		trailer:    resp.Trailer,
		body:       resp.Body,
	}
	keepBodyOpen = true

	return result, closeResponse, nil
}

func (e *Executor) profiledProxyDialContext(requestCtx context.Context, target target, instruction *strawpb.UpstreamProxyInstruction) func(context.Context, string, string) (net.Conn, error) {
	return func(libraryCtx context.Context, _, address string) (net.Conn, error) {
		if !proxyDialTargetMatches(address, target) {
			return nil, upstreamProxyInstructionFailure()
		}

		ctx, cancel := joinedDialContext(requestCtx, libraryCtx)
		defer cancel()

		conn, failure := e.upstreamProxy.Open(ctx, instruction, target.host, target.port)
		if failure != nil {
			return nil, failure
		}

		return conn, nil
	}
}

func (e *Executor) profiledDialContext(requestCtx context.Context, target target, validatedIP netip.Addr) func(context.Context, string, string) (net.Conn, error) {
	return func(libraryCtx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || strings.TrimSuffix(strings.ToLower(host), ".") != target.host || port != strconv.FormatUint(uint64(target.port), 10) {
			return nil, errProfiledDialTargetRejected
		}

		ctx, cancel := joinedDialContext(requestCtx, libraryCtx)
		defer cancel()

		return e.dialContext(ctx, network, net.JoinHostPort(validatedIP.String(), port))
	}
}

func joinedDialContext(requestCtx, libraryCtx context.Context) (context.Context, context.CancelFunc) {
	if libraryCtx == nil {
		return context.WithCancel(requestCtx)
	}

	ctx, cancel := context.WithCancel(requestCtx)

	go func() {
		select {
		case <-libraryCtx.Done():
			cancel()
		case <-ctx.Done():
		}
	}()

	return ctx, cancel
}
