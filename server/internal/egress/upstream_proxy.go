package egress

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/http/httpguts"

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

func writeUpstreamProxyConnect(conn net.Conn, targetHost string, targetPort uint32, authorization string) error {
	authority := net.JoinHostPort(targetHost, strconv.FormatUint(uint64(targetPort), 10))

	var request strings.Builder
	request.Grow(len(authority)*2 + len(authorization) + upstreamProxyRequestOverheadBytes)
	fmt.Fprintf(&request, "CONNECT %s %s\r\nHost: %s\r\n", authority, httpProtocol11, authority)

	if authorization != "" {
		fmt.Fprintf(&request, "Proxy-Authorization: %s\r\n", authorization)
	}

	request.WriteString("\r\n")

	_, err := io.WriteString(conn, request.String())
	if err != nil {
		return upstreamproxy.NewProfileError("", upstreamProxyReasonWriteConnect, err)
	}

	return nil
}

func rejectUpstreamProxyStatus(profileID string, status uint32) *executionError {
	fact := upstreamProxyConnectRejectedFact
	if status == http.StatusProxyAuthRequired {
		fact = upstreamProxyAuthenticationFact
	}

	failure := upstreamProxyFailure(fact)
	failure.upstreamStatus = &status
	logUpstreamProxyFailure(profileID, failure)

	return failure
}

func (c *upstreamProxyConnector) phaseFailure(ctx context.Context, profileID, fact string, err error) *executionError {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return mapHTTPError(ctx, err)
	}

	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return timeoutFailure()
	}

	failure := upstreamProxyFailure(fact)
	logUpstreamProxyFailure(profileID, failure)

	return failure
}

func upstreamProxyInstructionFailure() *executionError {
	return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, upstreamProxyInstructionInvalidFact)
}

func upstreamProxyFailure(fact string) *executionError {
	return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE, fact)
}

func logUpstreamProxyFailure(profileID string, failure *executionError) {
	if failure.upstreamStatus == nil {
		slog.Warn("upstream proxy CONNECT failed", "upstream_proxy_id", profileID, "fact", failure.fact)

		return
	}

	slog.Warn("upstream proxy CONNECT failed", "upstream_proxy_id", profileID, "fact", failure.fact, "upstream_status", *failure.upstreamStatus)
}

func readUpstreamProxyResponse(reader *bufio.Reader) (uint32, error) {
	total := 0

	statusLine, err := readUpstreamProxyLine(reader, &total)
	if err != nil {
		return 0, err
	}

	status, err := parseUpstreamProxyStatusLine(statusLine)
	if err != nil {
		return 0, err
	}

	for {
		line, err := readUpstreamProxyLine(reader, &total)
		if err != nil {
			return 0, err
		}

		if len(line) == 0 {
			return status, nil
		}

		err = validateUpstreamProxyHeader(line)
		if err != nil {
			return 0, err
		}
	}
}

func validateUpstreamProxyHeader(line []byte) error {
	name, value, err := parseUpstreamProxyHeader(line)
	if err != nil {
		return err
	}

	switch name {
	case "transfer-encoding":
		return upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	case headerContentLength:
		length, parseErr := strconv.ParseUint(value, 10, 63)
		if parseErr != nil || length != 0 {
			return upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
		}
	}

	return nil
}

func parseUpstreamProxyHeader(line []byte) (string, string, error) {
	if line[0] == ' ' || line[0] == '\t' {
		return "", "", upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	colon := bytes.IndexByte(line, ':')
	if colon <= 0 || !httpguts.ValidHeaderFieldName(string(line[:colon])) || hasHTTPControl(line[colon+1:]) {
		return "", "", upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	name := strings.ToLower(string(line[:colon]))
	value := strings.TrimSpace(string(line[colon+1:]))

	return name, value, nil
}

func readUpstreamProxyLine(reader *bufio.Reader, total *int) ([]byte, error) {
	line := make([]byte, 0, upstreamProxyResponseLineCapacity)

	for {
		fragment, err := reader.ReadSlice('\n')
		if len(fragment) > upstreamProxyResponseHeaderBytes-*total-len(line) {
			return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonHeaderTooLarge, nil)
		}

		line = append(line, fragment...)

		if err == nil {
			break
		}

		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, err)
		}
	}

	*total += len(line)
	if len(line) < 2 || line[len(line)-2] != '\r' || line[len(line)-1] != '\n' {
		return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	return line[:len(line)-2], nil
}

func parseUpstreamProxyStatusLine(line []byte) (uint32, error) {
	if !validUpstreamProxyStatusLine(line) {
		return 0, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	status := uint32(line[9]-'0')*100 + uint32(line[10]-'0')*10 + uint32(line[11]-'0')
	if status < http.StatusContinue {
		return 0, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	return status, nil
}

func validUpstreamProxyStatusLine(line []byte) bool {
	if len(line) < 12 || string(line[:8]) != httpProtocol11 || line[8] != ' ' {
		return false
	}

	if !isHTTPStatusDigit(line[9]) || !isHTTPStatusDigit(line[10]) || !isHTTPStatusDigit(line[11]) {
		return false
	}

	return (len(line) == 12 || line[12] == ' ') && !hasHTTPControl(line)
}

func isHTTPStatusDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func hasHTTPControl(value []byte) bool {
	for _, c := range value {
		if c < ' ' || c == 0x7f {
			return true
		}
	}

	return false
}

type bufferedProxyConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedProxyConn) Read(value []byte) (int, error) {
	n, err := c.reader.Read(value)
	if err != nil {
		return n, upstreamproxy.NewProfileError("", upstreamProxyReasonBufferedConnectionRead, err)
	}

	return n, nil
}

func validateUpstreamProxyBinding(start *strawpb.RequestStart, profiles map[string]upstreamproxy.Profile, pools map[string]string) (string, *executionError) {
	if start == nil || start.GetDestinationPolicy() == nil {
		return "", nil
	}

	mode := start.GetDestinationPolicy().GetResolutionMode()
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL && mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return "", nil
	}

	boundID, bound := pools[start.GetSelectedPoolId()]

	instruction := start.GetUpstreamProxy()
	if bound {
		return validateBoundUpstreamProxy(mode, boundID, instruction, profiles)
	}

	return validateUnboundUpstreamProxy(mode, instruction)
}

func validateBoundUpstreamProxy(mode strawpb.DestinationResolutionMode, boundID string, instruction *strawpb.UpstreamProxyInstruction, profiles map[string]upstreamproxy.Profile) (string, *executionError) {
	profile, profileExists := profiles[boundID]
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE || instruction == nil || instruction.GetUpstreamProxyId() != boundID || !profileExists || profile.ID() != boundID {
		return boundID, upstreamProxyInstructionFailure()
	}

	return boundID, nil
}

func validateUnboundUpstreamProxy(mode strawpb.DestinationResolutionMode, instruction *strawpb.UpstreamProxyInstruction) (string, *executionError) {
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL || instruction != nil {
		return instruction.GetUpstreamProxyId(), upstreamProxyInstructionFailure()
	}

	return "", nil
}

func validateRemoteLiteralTarget(start *strawpb.RequestStart, target target) *executionError {
	if start.GetDestinationPolicy().GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return nil
	}

	addr, literal := parseLiteralTarget(target.host)
	if !literal {
		return nil
	}

	return validateResolvedIP(start.GetDestinationPolicy(), addr)
}

func parseLiteralTarget(host string) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(host)

	return addr, err == nil
}

func proxyDialTargetMatches(address string, target target) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}

	return strings.TrimSuffix(strings.ToLower(host), ".") == target.host && port == strconv.FormatUint(uint64(target.port), 10)
}
