package egress

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

const (
	upstreamProxyResponseHeaderBytes    = 32 << 10
	upstreamProxyRequestOverheadBytes   = 96
	upstreamProxyResponseLineCapacity   = 128
	upstreamProxyInstructionInvalidFact = "upstream_proxy_instruction_invalid"
	upstreamProxyConnectFailedFact      = "upstream_proxy_connect_failed"
	upstreamProxyTLSFailedFact          = "upstream_proxy_tls_failed"
	upstreamProxyProtocolErrorFact      = "upstream_proxy_protocol_error"
	upstreamProxyAuthenticationFact     = "upstream_proxy_authentication_failed"
	upstreamProxyConnectRejectedFact    = "upstream_proxy_connect_rejected"

	upstreamProxyReasonHeaderTooLarge         = "upstream proxy response header too large"
	upstreamProxyReasonProtocol               = "invalid upstream proxy response"
	upstreamProxyReasonWriteConnect           = "write upstream proxy CONNECT request"
	upstreamProxyReasonBufferedConnectionRead = "read buffered upstream proxy connection"
)

type upstreamProxyConnector struct {
	profiles    map[string]upstreamproxy.Profile
	dialContext func(context.Context, string, string) (net.Conn, error)
	rootCAs     *x509.CertPool
}

func newUpstreamProxyConnector(profiles map[string]upstreamproxy.Profile, dialContext func(context.Context, string, string) (net.Conn, error), rootCAs *x509.CertPool) *upstreamProxyConnector {
	return &upstreamProxyConnector{profiles: profiles, dialContext: dialContext, rootCAs: rootCAs}
}

func (c *upstreamProxyConnector) Open(ctx context.Context, instruction *strawpb.UpstreamProxyInstruction, targetHost string, targetPort uint32) (net.Conn, *executionError) {
	profile, authorization, failure := c.openProfile(instruction, targetHost, targetPort)
	if failure != nil {
		return nil, failure
	}

	rawConn, failure := c.dialUpstreamProxy(ctx, profile)
	if failure != nil {
		return nil, failure
	}

	keepOpen := false
	defer func() {
		if !keepOpen {
			_ = rawConn.Close()
		}
	}()

	stopCancellation := context.AfterFunc(ctx, func() { _ = rawConn.Close() })
	defer stopCancellation()

	if deadline, ok := ctx.Deadline(); ok {
		_ = rawConn.SetDeadline(deadline)
	}

	conn, failure := c.establishUpstreamProxyTunnel(ctx, rawConn, profile, authorization, targetHost, targetPort)
	if failure != nil {
		return nil, failure
	}

	if !stopCancellation() || ctx.Err() != nil {
		ctxErr := ctx.Err()
		if ctxErr == nil {
			ctxErr = context.Canceled
		}

		return nil, mapHTTPError(ctx, ctxErr)
	}

	_ = conn.SetDeadline(time.Time{})
	keepOpen = true

	return conn, nil
}

func (c *upstreamProxyConnector) openProfile(instruction *strawpb.UpstreamProxyInstruction, targetHost string, targetPort uint32) (upstreamproxy.Profile, string, *executionError) {
	if c == nil || instruction == nil {
		return upstreamproxy.Profile{}, "", upstreamProxyInstructionFailure()
	}

	profile, ok := c.profiles[instruction.GetUpstreamProxyId()]

	invalidTarget := targetHost == "" || targetPort == 0 || targetPort > uint32(^uint16(0))
	if !ok || profile.ID() != instruction.GetUpstreamProxyId() || invalidTarget {
		return upstreamproxy.Profile{}, "", upstreamProxyInstructionFailure()
	}

	authorization, err := profile.ProxyAuthorization(instruction)
	if err != nil {
		return upstreamproxy.Profile{}, "", upstreamProxyInstructionFailure()
	}

	return profile, authorization, nil
}

func (c *upstreamProxyConnector) dialUpstreamProxy(ctx context.Context, profile upstreamproxy.Profile) (net.Conn, *executionError) {
	rawConn, err := c.dialContext(ctx, "tcp", profile.EndpointAddress())
	if err == nil {
		return rawConn, nil
	}

	if rawConn != nil {
		_ = rawConn.Close()
	}

	return nil, c.phaseFailure(ctx, profile.ID(), upstreamProxyConnectFailedFact, err)
}

func (c *upstreamProxyConnector) establishUpstreamProxyTunnel(ctx context.Context, rawConn net.Conn, profile upstreamproxy.Profile, authorization, targetHost string, targetPort uint32) (net.Conn, *executionError) {
	conn, failure := c.upgradeUpstreamProxyTLS(ctx, rawConn, profile)
	if failure != nil {
		return nil, failure
	}

	err := writeUpstreamProxyConnect(conn, targetHost, targetPort, authorization)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.ID(), upstreamProxyConnectFailedFact, err)
	}

	reader := bufio.NewReader(conn)

	status, err := readUpstreamProxyResponse(reader)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.ID(), upstreamProxyProtocolErrorFact, err)
	}

	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, rejectUpstreamProxyStatus(profile.ID(), status)
	}

	return &bufferedProxyConn{Conn: conn, reader: reader}, nil
}

func (c *upstreamProxyConnector) upgradeUpstreamProxyTLS(ctx context.Context, rawConn net.Conn, profile upstreamproxy.Profile) (net.Conn, *executionError) {
	if !profile.IsTLS() {
		return rawConn, nil
	}

	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: profile.ServerName(),
		RootCAs:    c.rootCAs,
		NextProtos: []string{profileHTTP11},
	})

	err := tlsConn.HandshakeContext(ctx)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.ID(), upstreamProxyTLSFailedFact, err)
	}

	return tlsConn, nil
}
