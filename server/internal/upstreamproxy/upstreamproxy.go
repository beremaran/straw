// Package upstreamproxy defines the static upstream proxy configuration
// contract shared by configuration validation, dispatch-time request
// validation, and worker composition.
//
// It owns the upstream proxy identifier grammar, the wire instruction
// constraints, and the resolution of environment-backed credentials into
// immutable profiles. The dial and CONNECT behaviour that consumes resolved
// profiles lives in the egress executor.
package upstreamproxy

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/proxytemplate"
)

const (
	defaultUsernameTemplate = "{{.Username}}"
	maxIDBytes              = 128
	maxRegionBytes          = 128
	maxEndpointBytes        = 1024
	maxUsernameTemplate     = 4096
	maxRenderedCredential   = 4096
	maxAuthorizationBytes   = 16 * 1024
	maxEnvNameBytes         = 128
	providerSessionIDBytes  = 32

	reasonProfileDuplicated       = "profile is duplicated"
	reasonProfileIDInvalid        = "upstream proxy profile id is invalid"
	reasonEndpointInvalid         = "endpoint is invalid"
	reasonDefaultsInvalid         = "defaults are invalid"
	reasonAuthInvalid             = "auth is invalid"
	reasonUsernameEnvInvalid      = "username environment variable name is invalid"
	reasonUsernameEnvUnset        = "username environment variable is unset or empty"
	reasonPasswordEnvInvalid      = "password environment variable name is invalid"
	reasonPasswordEnvUnset        = "password environment variable is unset"
	reasonPasswordInvalid         = "password is invalid"
	reasonUsernameTemplateInvalid = "username template is invalid"
	reasonUsernameFunctionInvalid = "username template uses an unsupported function"
	reasonDefaultRenderingInvalid = "default credential rendering is invalid"
	reasonUsernameRenderingFailed = "upstream proxy username rendering failed"
	reasonRenderedUsernameInvalid = "rendered upstream proxy username is invalid"
	reasonAuthorizationTooLarge   = "upstream proxy authorization is too large"
	reasonCredentialTooLarge      = "rendered upstream proxy credential too large"
)

// AuthNone and AuthBasic name the supported upstream proxy auth types.
const (
	AuthNone  = "none"
	AuthBasic = "basic"
)

// ProfileError reports a configuration or rendering failure for an upstream
// proxy profile.
type ProfileError struct {
	ProfileID string
	Reason    string
	Cause     error
}

func (e *ProfileError) Error() string {
	message := e.Reason
	if e.ProfileID != "" {
		message = fmt.Sprintf("upstream proxy profile %q: %s", e.ProfileID, message)
	}

	if e.Cause != nil {
		message = fmt.Sprintf("%s: %v", message, e.Cause)
	}

	return message
}

func (e *ProfileError) Unwrap() error {
	return e.Cause
}

// NewProfileError builds a ProfileError scoped to profileID, or empty for
// failures outside a single profile.
func NewProfileError(profileID, reason string, cause error) *ProfileError {
	return &ProfileError{ProfileID: profileID, Reason: reason, Cause: cause}
}

// Config is the static, secret-name-only profile input supplied by worker
// composition.
type Config struct {
	ID       string     `json:"id"`
	Endpoint string     `json:"endpoint"`
	Auth     AuthConfig `json:"auth"`
	Defaults Defaults   `json:"defaults,omitzero"`
}

// AuthConfig configures none or environment-backed Basic auth.
type AuthConfig struct {
	Type             string `json:"type"`
	UsernameEnv      string `json:"username_env,omitempty"`
	PasswordEnv      string `json:"password_env,omitempty"`
	UsernameTemplate string `json:"username_template,omitempty"`
}

// Defaults supplies provider routing values when instructions omit them.
type Defaults struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	IPType  string `json:"ip_type,omitempty"`
}

// Capabilities holds worker routing values used to validate profile defaults.
type Capabilities struct {
	Countries []string
	Regions   []string
	IPTypes   []string
}

// Profile is an immutable, environment-resolved upstream proxy profile
// suitable for passing from worker composition into the executor. Its
// credential-bearing fields are deliberately package-private.
type Profile struct {
	id              string
	endpointScheme  string
	endpointHost    string
	endpointPort    string
	endpointAddress string
	auth            auth
	defaults        defaults
}

// ID returns the profile identifier.
func (p Profile) ID() string {
	return p.id
}

// EndpointAddress returns the host:port address to dial.
func (p Profile) EndpointAddress() string {
	return p.endpointAddress
}

// IsTLS reports whether the endpoint requires a TLS upgrade before CONNECT.
func (p Profile) IsTLS() bool {
	return p.endpointScheme == "https"
}

// ServerName returns the TLS server name for the endpoint.
func (p Profile) ServerName() string {
	return p.endpointHost
}

type auth struct {
	basic            bool
	username         string
	password         string
	usernameTemplate *template.Template
}

type defaults struct {
	country string
	region  string
	ipType  string
}

type usernameData struct {
	Username string
	Session  string
	Country  string
	Region   string
	IPType   string
}

// Resolve resolves environment-backed credentials once and validates each
// profile at the worker composition boundary.
func Resolve(configs []Config, capabilities Capabilities) (map[string]Profile, error) {
	profiles := make(map[string]Profile, len(configs))
	for _, configured := range configs {
		profile, err := resolveProfile(configured, capabilities)
		if err != nil {
			return nil, err
		}

		if _, duplicate := profiles[profile.id]; duplicate {
			return nil, NewProfileError(profile.id, reasonProfileDuplicated, nil)
		}

		profiles[profile.id] = profile
		slog.Info("validated upstream proxy profile", "upstream_proxy_id", profile.id, "endpoint_host", profile.endpointHost, "endpoint_port", profile.endpointPort)
	}

	return profiles, nil
}

func resolveProfile(configured Config, capabilities Capabilities) (Profile, error) {
	if !ValidID(configured.ID) {
		return Profile{}, NewProfileError("", reasonProfileIDInvalid, nil)
	}

	endpoint, err := resolveEndpoint(configured.ID, configured.Endpoint)
	if err != nil {
		return Profile{}, err
	}

	defaults, err := resolveDefaults(configured.ID, configured.Defaults, capabilities)
	if err != nil {
		return Profile{}, err
	}

	auth, err := resolveAuth(configured.ID, configured.Auth)
	if err != nil {
		return Profile{}, err
	}

	profile := Profile{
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

	_, err = profile.ProxyAuthorization(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		return Profile{}, NewProfileError(configured.ID, reasonDefaultRenderingInvalid, err)
	}

	return profile, nil
}

func resolveEndpoint(profileID, raw string) (*url.URL, error) {
	if raw == "" || len(raw) > maxEndpointBytes {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, nil)
	}

	endpoint, err := url.Parse(raw)
	if err != nil {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, err)
	}

	if !validEndpointLocation(endpoint) {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, nil)
	}

	port, err := strconv.ParseUint(endpoint.Port(), 10, 16)
	if err != nil || port == 0 || !validEndpointURL(endpoint, raw) {
		return nil, NewProfileError(profileID, reasonEndpointInvalid, err)
	}

	return endpoint, nil
}

func validEndpointLocation(endpoint *url.URL) bool {
	validScheme := endpoint.Scheme == "http" || endpoint.Scheme == "https"

	return validScheme && endpoint.Hostname() != "" && endpoint.Port() != ""
}

func validEndpointURL(endpoint *url.URL, raw string) bool {
	validPath := endpoint.Path == "" || endpoint.Path == "/"
	validSuffix := endpoint.RawPath == "" && endpoint.RawQuery == "" && !endpoint.ForceQuery && endpoint.Fragment == ""

	return endpoint.User == nil && validPath && validSuffix && !strings.Contains(raw, "#")
}

func resolveDefaults(profileID string, configured Defaults, capabilities Capabilities) (defaults, error) {
	instruction := &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId: profileID,
		Country:         configured.Country,
		Region:          configured.Region,
		IpType:          configured.IPType,
	}
	if !ValidInstruction(instruction) {
		return defaults{}, NewProfileError(profileID, reasonDefaultsInvalid, nil)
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
			reason := fmt.Sprintf("%s: default %s contradicts worker capabilities", reasonDefaultsInvalid, constraint.name)

			return defaults{}, NewProfileError(profileID, reason, nil)
		}
	}

	return defaults{country: configured.Country, region: configured.Region, ipType: configured.IPType}, nil
}

func resolveAuth(profileID string, configured AuthConfig) (auth, error) {
	switch configured.Type {
	case AuthNone:
		if configured.UsernameEnv != "" || configured.PasswordEnv != "" || configured.UsernameTemplate != "" {
			return auth{}, NewProfileError(profileID, reasonAuthInvalid, nil)
		}

		return auth{}, nil
	case AuthBasic:
	default:
		return auth{}, NewProfileError(profileID, reasonAuthInvalid, nil)
	}

	username, password, err := resolveCredentials(profileID, configured)
	if err != nil {
		return auth{}, err
	}

	usernameTemplate, err := resolveUsernameTemplate(profileID, configured.UsernameTemplate)
	if err != nil {
		return auth{}, err
	}

	return auth{basic: true, username: username, password: password, usernameTemplate: usernameTemplate}, nil
}

func resolveCredentials(profileID string, configured AuthConfig) (string, string, error) {
	if !validEnvName(configured.UsernameEnv) {
		return "", "", NewProfileError(profileID, reasonUsernameEnvInvalid, nil)
	}

	username, exists := os.LookupEnv(configured.UsernameEnv)
	if !exists || username == "" {
		return "", "", NewProfileError(profileID, reasonUsernameEnvUnset, nil)
	}

	password, err := resolvePassword(profileID, configured.PasswordEnv)
	if err != nil {
		return "", "", err
	}

	if !validRenderedCredential(password) {
		return "", "", NewProfileError(profileID, reasonPasswordInvalid, nil)
	}

	return username, password, nil
}

func resolvePassword(profileID, environment string) (string, error) {
	if environment == "" {
		return "", nil
	}

	if !validEnvName(environment) {
		return "", NewProfileError(profileID, reasonPasswordEnvInvalid, nil)
	}

	password, exists := os.LookupEnv(environment)
	if !exists {
		return "", NewProfileError(profileID, reasonPasswordEnvUnset, nil)
	}

	return password, nil
}

func resolveUsernameTemplate(profileID, configured string) (*template.Template, error) {
	rawTemplate := configured
	if rawTemplate == "" {
		rawTemplate = defaultUsernameTemplate
	}

	if len(rawTemplate) > maxUsernameTemplate {
		return nil, NewProfileError(profileID, reasonUsernameTemplateInvalid, nil)
	}

	usernameTemplate, err := proxytemplate.Parse(profileID, rawTemplate)
	if err != nil {
		if errors.Is(err, proxytemplate.ErrUnsupportedFunction) {
			return nil, NewProfileError(profileID, reasonUsernameFunctionInvalid, err)
		}

		return nil, NewProfileError(profileID, reasonUsernameTemplateInvalid, err)
	}

	return usernameTemplate, nil
}

func validEnvName(name string) bool {
	if name == "" || len(name) > maxEnvNameBytes || !isASCIIAlpha(name[0]) && name[0] != '_' {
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

func validText(value string) bool {
	if value == "" {
		return true
	}

	if len(value) > maxRegionBytes || !utf8.ValidString(value) || strings.TrimSpace(value) != value {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

func validCountry(value string) bool {
	return len(value) == 2 && value[0] >= 'A' && value[0] <= 'Z' && value[1] >= 'A' && value[1] <= 'Z'
}

func (p Profile) renderUsername(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	data := usernameData{
		Username: p.auth.username,
		Session:  instruction.GetProviderSessionId(),
		Country:  firstNonEmpty(instruction.GetCountry(), p.defaults.country),
		Region:   firstNonEmpty(instruction.GetRegion(), p.defaults.region),
		IPType:   firstNonEmpty(instruction.GetIpType(), p.defaults.ipType),
	}

	var rendered boundedCredentialBuffer

	err := p.auth.usernameTemplate.Execute(&rendered, data)
	if err != nil {
		return "", NewProfileError(p.id, reasonUsernameRenderingFailed, err)
	}

	username := rendered.String()
	if username == "" || strings.Contains(username, ":") || !validRenderedCredential(username) {
		return "", NewProfileError(p.id, reasonRenderedUsernameInvalid, nil)
	}

	return username, nil
}

// ProxyAuthorization renders the basic-auth Proxy-Authorization header value
// for the instruction, applying the profile's credential defaults.
func (p Profile) ProxyAuthorization(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	if !p.auth.basic {
		return "", nil
	}

	username, err := p.renderUsername(instruction)
	if err != nil {
		return "", err
	}

	if !validRenderedCredential(p.auth.password) {
		return "", NewProfileError(p.id, reasonPasswordInvalid, nil)
	}

	value := "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+p.auth.password))
	if len(value) > maxAuthorizationBytes {
		return "", NewProfileError(p.id, reasonAuthorizationTooLarge, nil)
	}

	return value, nil
}

func validRenderedCredential(value string) bool {
	if len(value) > maxRenderedCredential || !utf8.ValidString(value) {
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
	if len(value) > maxRenderedCredential-len(b.value) {
		return 0, NewProfileError("", reasonCredentialTooLarge, nil)
	}

	b.value = append(b.value, value...)

	return len(value), nil
}

func (b *boundedCredentialBuffer) String() string {
	return string(b.value)
}

// ValidID reports whether an upstream proxy identifier uses the server's
// bounded ASCII identifier format.
func ValidID(value string) bool {
	if len(value) == 0 || len(value) > maxIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-", rune(c)) {
			return false
		}
	}

	return true
}

// ValidInstruction reports whether a wire upstream proxy instruction carries
// the bounded identifier, provider session, and routing values the server
// accepts.
func ValidInstruction(instruction *strawpb.UpstreamProxyInstruction) bool {
	if instruction == nil || !ValidID(instruction.GetUpstreamProxyId()) {
		return false
	}

	if sessionID := instruction.GetProviderSessionId(); sessionID != "" && !validProviderSessionID(sessionID) {
		return false
	}

	if country := instruction.GetCountry(); country != "" && !validCountry(country) {
		return false
	}

	return validText(instruction.GetRegion()) && validText(instruction.GetIpType())
}

func validProviderSessionID(value string) bool {
	if len(value) != providerSessionIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("0123456789abcdef", rune(c)) {
			return false
		}
	}

	return true
}
