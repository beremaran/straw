package egress

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/http/httpguts"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/proxytemplate"
)

const (
	upstreamProxyDefaultUsernameTemplate = "{{.Username}}"
	upstreamProxyResponseHeaderBytes     = 32 << 10
	upstreamProxyRequestOverheadBytes    = 96
	upstreamProxyResponseLineCapacity    = 128
	upstreamProxyAuthNone                = "none"
	upstreamProxyAuthBasic               = "basic"
	upstreamProxySentinelSession         = "0123456789abcdef0123456789abcdef"
	upstreamProxySecondSentinelSession   = "fedcba9876543210fedcba9876543210"

	upstreamProxyInstructionInvalidFact = "upstream_proxy_instruction_invalid"
	upstreamProxyConnectFailedFact      = "upstream_proxy_connect_failed"
	upstreamProxyTLSFailedFact          = "upstream_proxy_tls_failed"
	upstreamProxyProtocolErrorFact      = "upstream_proxy_protocol_error"
	upstreamProxyAuthenticationFact     = "upstream_proxy_authentication_failed"
	upstreamProxyConnectRejectedFact    = "upstream_proxy_connect_rejected"

	upstreamProxyReasonHeaderTooLarge           = "upstream proxy response header too large"
	upstreamProxyReasonProtocol                 = "invalid upstream proxy response"
	upstreamProxyReasonProfileDuplicated        = "profile is duplicated"
	upstreamProxyReasonProfileIDInvalid         = "upstream proxy profile id is invalid"
	upstreamProxyReasonEndpointInvalid          = "endpoint is invalid"
	upstreamProxyReasonDefaultsInvalid          = "defaults are invalid"
	upstreamProxyReasonAuthInvalid              = "auth is invalid"
	upstreamProxyReasonUsernameEnvInvalid       = "username environment variable name is invalid"
	upstreamProxyReasonUsernameEnvUnset         = "username environment variable is unset or empty"
	upstreamProxyReasonPasswordEnvInvalid       = "password environment variable name is invalid"
	upstreamProxyReasonPasswordEnvUnset         = "password environment variable is unset"
	upstreamProxyReasonPasswordInvalid          = "password is invalid"
	upstreamProxyReasonUsernameTemplateInvalid  = "username template is invalid"
	upstreamProxyReasonUsernameFunctionInvalid  = "username template uses an unsupported function"
	upstreamProxyReasonDefaultRenderingInvalid  = "default credential rendering is invalid"
	upstreamProxyReasonSentinelRenderingInvalid = "sentinel credential rendering is invalid"
	upstreamProxyReasonUsernameRenderingFailed  = "upstream proxy username rendering failed"
	upstreamProxyReasonRenderedUsernameInvalid  = "rendered upstream proxy username is invalid"
	upstreamProxyReasonAuthorizationTooLarge    = "upstream proxy authorization is too large"
	upstreamProxyReasonCredentialTooLarge       = "rendered upstream proxy credential too large"
	upstreamProxyReasonWriteConnect             = "write upstream proxy CONNECT request"
	upstreamProxyReasonBufferedConnectionRead   = "read buffered upstream proxy connection"
)

type upstreamProxyError struct {
	ProfileID string
	Reason    string
	Cause     error
}

func (e *upstreamProxyError) Error() string {
	message := e.Reason
	if e.ProfileID != "" {
		message = fmt.Sprintf("upstream proxy profile %q: %s", e.ProfileID, message)
	}

	if e.Cause != nil {
		message = fmt.Sprintf("%s: %v", message, e.Cause)
	}

	return message
}

func (e *upstreamProxyError) Unwrap() error {
	return e.Cause
}

func newUpstreamProxyError(profileID, reason string, cause error) *upstreamProxyError {
	return &upstreamProxyError{ProfileID: profileID, Reason: reason, Cause: cause}
}

// UpstreamProxyProfile is an immutable, environment-resolved upstream proxy
// profile suitable for passing from worker composition into ExecutorOptions.
// Its credential-bearing fields are deliberately package-private.
type UpstreamProxyProfile struct {
	id              string
	endpointScheme  string
	endpointHost    string
	endpointPort    string
	endpointAddress string
	auth            upstreamProxyAuth
	defaults        upstreamProxyDefaults
}

// UpstreamProxyConfig is the static, secret-name-only profile input supplied
// by worker composition.
type UpstreamProxyConfig struct {
	ID       string                  `json:"id"`
	Endpoint string                  `json:"endpoint"`
	Auth     UpstreamProxyAuthConfig `json:"auth"`
	Defaults UpstreamProxyDefaults   `json:"defaults,omitzero"`
}

// UpstreamProxyAuthConfig configures none or environment-backed Basic auth.
type UpstreamProxyAuthConfig struct {
	Type             string `json:"type"`
	UsernameEnv      string `json:"username_env,omitempty"`
	PasswordEnv      string `json:"password_env,omitempty"`
	UsernameTemplate string `json:"username_template,omitempty"`
}

// UpstreamProxyDefaults supplies provider routing values when instructions
// omit them.
type UpstreamProxyDefaults struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	IPType  string `json:"ip_type,omitempty"`
}

// UpstreamProxyCapabilities holds worker routing values used to validate
// profile defaults.
type UpstreamProxyCapabilities struct {
	Countries []string
	Regions   []string
	IPTypes   []string
}

type upstreamProxyAuth struct {
	basic            bool
	username         string
	password         string
	usernameTemplate *template.Template
}

type upstreamProxyDefaults struct {
	country string
	region  string
	ipType  string
}

type upstreamUsernameData struct {
	Username string
	Session  string
	Country  string
	Region   string
	IPType   string
}

// ResolveUpstreamProxyProfiles resolves environment-backed credentials once
// and validates each profile at the executor composition boundary.
func ResolveUpstreamProxyProfiles(configs []UpstreamProxyConfig, capabilities UpstreamProxyCapabilities) (map[string]UpstreamProxyProfile, error) {
	profiles := make(map[string]UpstreamProxyProfile, len(configs))
	for _, configured := range configs {
		profile, err := resolveUpstreamProxyProfile(configured, capabilities)
		if err != nil {
			return nil, err
		}

		if _, duplicate := profiles[profile.id]; duplicate {
			return nil, newUpstreamProxyError(profile.id, upstreamProxyReasonProfileDuplicated, nil)
		}

		profiles[profile.id] = profile
		slog.Info("validated upstream proxy profile", "upstream_proxy_id", profile.id, "endpoint_host", profile.endpointHost, "endpoint_port", profile.endpointPort)
	}

	return profiles, nil
}

func resolveUpstreamProxyProfile(configured UpstreamProxyConfig, capabilities UpstreamProxyCapabilities) (UpstreamProxyProfile, error) {
	if !strawpb.ValidUpstreamProxyID(configured.ID) {
		return UpstreamProxyProfile{}, newUpstreamProxyError("", upstreamProxyReasonProfileIDInvalid, nil)
	}

	endpoint, err := resolveUpstreamProxyEndpoint(configured.ID, configured.Endpoint)
	if err != nil {
		return UpstreamProxyProfile{}, err
	}

	defaults, err := resolveUpstreamProxyDefaults(configured.ID, configured.Defaults, capabilities)
	if err != nil {
		return UpstreamProxyProfile{}, err
	}

	auth, err := resolveUpstreamProxyAuth(configured.ID, configured.Auth)
	if err != nil {
		return UpstreamProxyProfile{}, err
	}

	profile := UpstreamProxyProfile{
		id:              configured.ID,
		endpointScheme:  endpoint.Scheme,
		endpointHost:    strings.TrimSuffix(strings.ToLower(endpoint.Hostname()), "."),
		endpointPort:    endpoint.Port(),
		endpointAddress: net.JoinHostPort(endpoint.Hostname(), endpoint.Port()),
		auth:            auth,
		defaults:        defaults,
	}
	if !auth.basic {
		return profile, nil
	}

	_, err = profile.proxyAuthorization(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		return UpstreamProxyProfile{}, newUpstreamProxyError(configured.ID, upstreamProxyReasonDefaultRenderingInvalid, err)
	}

	first := &strawpb.UpstreamProxyInstruction{ProviderSessionId: upstreamProxySentinelSession, Country: "AU", Region: "sentinel-region", IpType: "sentinel-ip-type"}
	second := &strawpb.UpstreamProxyInstruction{ProviderSessionId: upstreamProxySecondSentinelSession, Country: "AU", Region: "sentinel-region", IpType: "sentinel-ip-type"}
	firstValue, firstErr := profile.renderUsername(first)
	secondValue, secondErr := profile.renderUsername(second)

	if firstErr != nil || secondErr != nil {
		return UpstreamProxyProfile{}, newUpstreamProxyError(configured.ID, upstreamProxyReasonSentinelRenderingInvalid, errors.Join(firstErr, secondErr))
	}

	if firstValue == secondValue {
		slog.Warn("upstream proxy profile discards provider session", "upstream_proxy_id", configured.ID)
	}

	return profile, nil
}

func resolveUpstreamProxyEndpoint(profileID, raw string) (*url.URL, error) {
	if raw == "" || len(raw) > strawpb.MaxUpstreamProxyEndpointBytes {
		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonEndpointInvalid, nil)
	}

	endpoint, err := url.Parse(raw)
	if err != nil {
		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonEndpointInvalid, err)
	}

	if !validUpstreamProxyEndpointLocation(endpoint) {
		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonEndpointInvalid, nil)
	}

	port, err := strconv.ParseUint(endpoint.Port(), 10, 16)
	if err != nil || port == 0 || !validUpstreamProxyEndpointURL(endpoint, raw) {
		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonEndpointInvalid, err)
	}

	return endpoint, nil
}

func validUpstreamProxyEndpointLocation(endpoint *url.URL) bool {
	validScheme := endpoint.Scheme == "http" || endpoint.Scheme == schemeHTTPS

	return validScheme && endpoint.Hostname() != "" && endpoint.Port() != ""
}

func validUpstreamProxyEndpointURL(endpoint *url.URL, raw string) bool {
	validPath := endpoint.Path == "" || endpoint.Path == "/"
	validSuffix := endpoint.RawPath == "" && endpoint.RawQuery == "" && !endpoint.ForceQuery && endpoint.Fragment == ""

	return endpoint.User == nil && validPath && validSuffix && !strings.Contains(raw, "#")
}

func resolveUpstreamProxyDefaults(profileID string, configured UpstreamProxyDefaults, capabilities UpstreamProxyCapabilities) (upstreamProxyDefaults, error) {
	instruction := &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId: profileID,
		Country:         configured.Country,
		Region:          configured.Region,
		IpType:          configured.IPType,
	}
	if instruction.Validate() != nil {
		return upstreamProxyDefaults{}, newUpstreamProxyError(profileID, upstreamProxyReasonDefaultsInvalid, nil)
	}

	for _, constraint := range []struct {
		name         string
		value        string
		capabilities []string
	}{
		{name: "country", value: configured.Country, capabilities: capabilities.Countries},
		{name: "region", value: configured.Region, capabilities: capabilities.Regions},
		{name: "ip_type", value: configured.IPType, capabilities: capabilities.IPTypes},
	} {
		if constraint.value != "" && len(constraint.capabilities) != 0 && !slices.Contains(constraint.capabilities, constraint.value) {
			reason := fmt.Sprintf("%s: default %s contradicts worker capabilities", upstreamProxyReasonDefaultsInvalid, constraint.name)

			return upstreamProxyDefaults{}, newUpstreamProxyError(profileID, reason, nil)
		}
	}

	return upstreamProxyDefaults{country: configured.Country, region: configured.Region, ipType: configured.IPType}, nil
}

func resolveUpstreamProxyAuth(profileID string, configured UpstreamProxyAuthConfig) (upstreamProxyAuth, error) {
	switch configured.Type {
	case upstreamProxyAuthNone:
		if configured.UsernameEnv != "" || configured.PasswordEnv != "" || configured.UsernameTemplate != "" {
			return upstreamProxyAuth{}, newUpstreamProxyError(profileID, upstreamProxyReasonAuthInvalid, nil)
		}

		return upstreamProxyAuth{}, nil
	case upstreamProxyAuthBasic:
	default:
		return upstreamProxyAuth{}, newUpstreamProxyError(profileID, upstreamProxyReasonAuthInvalid, nil)
	}

	username, password, err := resolveUpstreamProxyCredentials(profileID, configured)
	if err != nil {
		return upstreamProxyAuth{}, err
	}

	usernameTemplate, err := resolveUpstreamProxyUsernameTemplate(profileID, configured.UsernameTemplate)
	if err != nil {
		return upstreamProxyAuth{}, err
	}

	return upstreamProxyAuth{basic: true, username: username, password: password, usernameTemplate: usernameTemplate}, nil
}

func resolveUpstreamProxyCredentials(profileID string, configured UpstreamProxyAuthConfig) (string, string, error) {
	if !validUpstreamProxyEnvName(configured.UsernameEnv) {
		return "", "", newUpstreamProxyError(profileID, upstreamProxyReasonUsernameEnvInvalid, nil)
	}

	username, exists := os.LookupEnv(configured.UsernameEnv)
	if !exists || username == "" {
		return "", "", newUpstreamProxyError(profileID, upstreamProxyReasonUsernameEnvUnset, nil)
	}

	password, err := resolveUpstreamProxyPassword(profileID, configured.PasswordEnv)
	if err != nil {
		return "", "", err
	}

	if !validRenderedCredential(password) {
		return "", "", newUpstreamProxyError(profileID, upstreamProxyReasonPasswordInvalid, nil)
	}

	return username, password, nil
}

func resolveUpstreamProxyPassword(profileID, environment string) (string, error) {
	if environment == "" {
		return "", nil
	}

	if !validUpstreamProxyEnvName(environment) {
		return "", newUpstreamProxyError(profileID, upstreamProxyReasonPasswordEnvInvalid, nil)
	}

	password, exists := os.LookupEnv(environment)
	if !exists {
		return "", newUpstreamProxyError(profileID, upstreamProxyReasonPasswordEnvUnset, nil)
	}

	return password, nil
}

func resolveUpstreamProxyUsernameTemplate(profileID, configured string) (*template.Template, error) {
	rawTemplate := configured
	if rawTemplate == "" {
		rawTemplate = upstreamProxyDefaultUsernameTemplate
	}

	if len(rawTemplate) > strawpb.MaxUpstreamProxyUsernameTemplateBytes {
		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonUsernameTemplateInvalid, nil)
	}

	usernameTemplate, err := proxytemplate.Parse(profileID, rawTemplate)
	if err != nil {
		if errors.Is(err, proxytemplate.ErrUnsupportedFunction) {
			return nil, newUpstreamProxyError(profileID, upstreamProxyReasonUsernameFunctionInvalid, err)
		}

		return nil, newUpstreamProxyError(profileID, upstreamProxyReasonUsernameTemplateInvalid, err)
	}

	return usernameTemplate, nil
}

func validUpstreamProxyEnvName(name string) bool {
	if name == "" || len(name) > strawpb.MaxEnvVarNameBytes || !isASCIIAlpha(name[0]) && name[0] != '_' {
		return false
	}

	for _, c := range []byte(name[1:]) {
		if !isASCIIAlpha(c) && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}

	return true
}

func isASCIIAlpha(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func (p UpstreamProxyProfile) renderUsername(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	data := upstreamUsernameData{
		Username: p.auth.username,
		Session:  instruction.GetProviderSessionId(),
		Country:  firstNonEmpty(instruction.GetCountry(), p.defaults.country),
		Region:   firstNonEmpty(instruction.GetRegion(), p.defaults.region),
		IPType:   firstNonEmpty(instruction.GetIpType(), p.defaults.ipType),
	}

	var rendered boundedCredentialBuffer

	err := p.auth.usernameTemplate.Execute(&rendered, data)
	if err != nil {
		return "", newUpstreamProxyError(p.id, upstreamProxyReasonUsernameRenderingFailed, err)
	}

	username := rendered.String()
	if username == "" || strings.Contains(username, ":") || !validRenderedCredential(username) {
		return "", newUpstreamProxyError(p.id, upstreamProxyReasonRenderedUsernameInvalid, nil)
	}

	return username, nil
}

func (p UpstreamProxyProfile) proxyAuthorization(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	if !p.auth.basic {
		return "", nil
	}

	username, err := p.renderUsername(instruction)
	if err != nil {
		return "", err
	}

	if !validRenderedCredential(p.auth.password) {
		return "", newUpstreamProxyError(p.id, upstreamProxyReasonPasswordInvalid, nil)
	}

	value := "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+p.auth.password))
	if len(value) > strawpb.MaxProxyAuthorizationBytes {
		return "", newUpstreamProxyError(p.id, upstreamProxyReasonAuthorizationTooLarge, nil)
	}

	return value, nil
}

func validRenderedCredential(value string) bool {
	if len(value) > strawpb.MaxUpstreamProxyRenderedCredentialBytes || !utf8.ValidString(value) {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}

	return fallback
}

type boundedCredentialBuffer struct {
	value []byte
}

func (b *boundedCredentialBuffer) Write(value []byte) (int, error) {
	if len(value) > strawpb.MaxUpstreamProxyRenderedCredentialBytes-len(b.value) {
		return 0, newUpstreamProxyError("", upstreamProxyReasonCredentialTooLarge, nil)
	}

	b.value = append(b.value, value...)

	return len(value), nil
}

func (b *boundedCredentialBuffer) String() string {
	return string(b.value)
}

type upstreamProxyConnector struct {
	profiles    map[string]UpstreamProxyProfile
	dialContext func(context.Context, string, string) (net.Conn, error)
	rootCAs     *x509.CertPool
}

func newUpstreamProxyConnector(profiles map[string]UpstreamProxyProfile, dialContext func(context.Context, string, string) (net.Conn, error), rootCAs *x509.CertPool) *upstreamProxyConnector {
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

func (c *upstreamProxyConnector) openProfile(instruction *strawpb.UpstreamProxyInstruction, targetHost string, targetPort uint32) (UpstreamProxyProfile, string, *executionError) {
	if c == nil || instruction == nil {
		return UpstreamProxyProfile{}, "", upstreamProxyInstructionFailure()
	}

	profile, ok := c.profiles[instruction.GetUpstreamProxyId()]

	invalidTarget := targetHost == "" || targetPort == 0 || targetPort > uint32(^uint16(0))
	if !ok || profile.id != instruction.GetUpstreamProxyId() || invalidTarget {
		return UpstreamProxyProfile{}, "", upstreamProxyInstructionFailure()
	}

	authorization, err := profile.proxyAuthorization(instruction)
	if err != nil {
		return UpstreamProxyProfile{}, "", upstreamProxyInstructionFailure()
	}

	return profile, authorization, nil
}

func (c *upstreamProxyConnector) dialUpstreamProxy(ctx context.Context, profile UpstreamProxyProfile) (net.Conn, *executionError) {
	rawConn, err := c.dialContext(ctx, "tcp", profile.endpointAddress)
	if err == nil {
		return rawConn, nil
	}

	if rawConn != nil {
		_ = rawConn.Close()
	}

	return nil, c.phaseFailure(ctx, profile.id, upstreamProxyConnectFailedFact, err)
}

func (c *upstreamProxyConnector) establishUpstreamProxyTunnel(ctx context.Context, rawConn net.Conn, profile UpstreamProxyProfile, authorization, targetHost string, targetPort uint32) (net.Conn, *executionError) {
	conn, failure := c.upgradeUpstreamProxyTLS(ctx, rawConn, profile)
	if failure != nil {
		return nil, failure
	}

	err := writeUpstreamProxyConnect(conn, targetHost, targetPort, authorization)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.id, upstreamProxyConnectFailedFact, err)
	}

	reader := bufio.NewReader(conn)

	status, err := readUpstreamProxyResponse(reader)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.id, upstreamProxyProtocolErrorFact, err)
	}

	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, rejectUpstreamProxyStatus(profile.id, status)
	}

	return &bufferedProxyConn{Conn: conn, reader: reader}, nil
}

func (c *upstreamProxyConnector) upgradeUpstreamProxyTLS(ctx context.Context, rawConn net.Conn, profile UpstreamProxyProfile) (net.Conn, *executionError) {
	if profile.endpointScheme != schemeHTTPS {
		return rawConn, nil
	}

	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: profile.endpointHost,
		RootCAs:    c.rootCAs,
		NextProtos: []string{profileHTTP11},
	})

	err := tlsConn.HandshakeContext(ctx)
	if err != nil {
		return nil, c.phaseFailure(ctx, profile.id, upstreamProxyTLSFailedFact, err)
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
		return newUpstreamProxyError("", upstreamProxyReasonWriteConnect, err)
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
		return newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
	case headerContentLength:
		length, parseErr := strconv.ParseUint(value, 10, 63)
		if parseErr != nil || length != 0 {
			return newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
		}
	}

	return nil
}

func parseUpstreamProxyHeader(line []byte) (string, string, error) {
	if line[0] == ' ' || line[0] == '\t' {
		return "", "", newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
	}

	colon := bytes.IndexByte(line, ':')
	if colon <= 0 || !httpguts.ValidHeaderFieldName(string(line[:colon])) || hasHTTPControl(line[colon+1:]) {
		return "", "", newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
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
			return nil, newUpstreamProxyError("", upstreamProxyReasonHeaderTooLarge, nil)
		}

		line = append(line, fragment...)

		if err == nil {
			break
		}

		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, newUpstreamProxyError("", upstreamProxyReasonProtocol, err)
		}
	}

	*total += len(line)
	if len(line) < 2 || line[len(line)-2] != '\r' || line[len(line)-1] != '\n' {
		return nil, newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
	}

	return line[:len(line)-2], nil
}

func parseUpstreamProxyStatusLine(line []byte) (uint32, error) {
	if !validUpstreamProxyStatusLine(line) {
		return 0, newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
	}

	status := uint32(line[9]-'0')*100 + uint32(line[10]-'0')*10 + uint32(line[11]-'0')
	if status < http.StatusContinue {
		return 0, newUpstreamProxyError("", upstreamProxyReasonProtocol, nil)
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
		return n, newUpstreamProxyError("", upstreamProxyReasonBufferedConnectionRead, err)
	}

	return n, nil
}

func validateUpstreamProxyBinding(start *strawpb.RequestStart, profiles map[string]UpstreamProxyProfile, pools map[string]string) (string, *executionError) {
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

func validateBoundUpstreamProxy(mode strawpb.DestinationResolutionMode, boundID string, instruction *strawpb.UpstreamProxyInstruction, profiles map[string]UpstreamProxyProfile) (string, *executionError) {
	profile, profileExists := profiles[boundID]
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE || instruction == nil || instruction.GetUpstreamProxyId() != boundID || !profileExists || profile.id != boundID {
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
