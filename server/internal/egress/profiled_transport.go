package egress

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

type profiledResponse struct {
	statusCode int
	header     http.Header
	trailer    http.Header
	body       io.ReadCloser
}

var errProfiledDialTargetRejected = errors.New("profiled dial target rejected")

type profiledDialFunc func(context.Context, string, string) (net.Conn, error)

func (e *Executor) profiledDial(ctx context.Context, target target, start *strawpb.RequestStart) ([]profiledDialFunc, *executionError) {
	if start.GetDestinationPolicy().GetResolutionMode() == strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return []profiledDialFunc{e.profiledProxyDialContext(ctx, target, start.GetUpstreamProxy())}, nil
	}

	ips, failure := e.validatedIPs(ctx, target.host, start.GetDestinationPolicy())
	if failure != nil {
		return nil, failure
	}

	if len(ips) == 0 {
		return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE, dnsNoRecordsFact)
	}

	dials := make([]profiledDialFunc, 0, len(ips))
	for _, ip := range ips {
		dials = append(dials, e.profiledDialContext(ctx, target, ip))
	}

	return dials, nil
}

func (e *Executor) doProfiledRequest(ctx context.Context, target target, start *strawpb.RequestStart, body []byte) (profiledResponse, func(), *executionError) {
	profileName := start.GetFingerprintInstruction().GetProfileName()

	profile, ok := executableFingerprintProfiles[profileName]
	if !ok {
		return profiledResponse{}, func() {}, executorFailure(strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT, unsupportedFingerprint)
	}

	dials, dialFailure := e.profiledDial(ctx, target, start)
	if dialFailure != nil {
		return profiledResponse{}, func() {}, dialFailure
	}

	req, requestFailure := buildOutboundRequest(ctx, start, body)
	if requestFailure != nil {
		return profiledResponse{}, func() {}, requestFailure
	}

	req.request.Close = true

	resp, conn, err := e.doProfiledRoundTrip(ctx, dials, target, profile, e.profileSessionCaches[profileName], req)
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
