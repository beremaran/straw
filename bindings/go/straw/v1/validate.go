// Package strawpb contains the Straw protobuf API.
package strawpb

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Canonical upstream-proxy field bounds. These constants are duplicated in
// worker configuration packages; binding repositories cannot import runtime
// internals, so conformance tests pin the values.
const (
	// MaxUpstreamProxyIDBytes bounds the upstream proxy ID. IDs are 1-128
	// ASCII bytes from [A-Za-z0-9._:-].
	MaxUpstreamProxyIDBytes = 128
	// ProviderSessionIDBytes is the exact length of a non-empty provider
	// session ID: 32 lowercase ASCII hexadecimal characters.
	ProviderSessionIDBytes = 32
	// MaxUpstreamProxyRegionBytes bounds region and IP-type values.
	MaxUpstreamProxyRegionBytes = 128
	// MaxUpstreamProxyEndpointBytes bounds a configured endpoint URL before
	// parsing.
	MaxUpstreamProxyEndpointBytes = 1024
	// MaxUpstreamProxyUsernameTemplateBytes bounds the username template.
	MaxUpstreamProxyUsernameTemplateBytes = 4096
	// MaxUpstreamProxyRenderedCredentialBytes bounds each rendered
	// username/password.
	MaxUpstreamProxyRenderedCredentialBytes = 4096
	// MaxProxyAuthorizationBytes bounds the serialized Proxy-Authorization
	// value.
	MaxProxyAuthorizationBytes = 16 * 1024
	// MaxEnvVarNameBytes bounds environment-variable names matching
	// [A-Za-z_][A-Za-z0-9_]*.
	MaxEnvVarNameBytes = 128
)

var (
	errAssignRequestNil             = errors.New("assign request is nil")
	errAssignRequestModeInvalid     = errors.New("invalid assign request mode")
	errDestinationPolicyNil         = errors.New("destination policy is nil")
	errSNIHostMismatchPolicyInvalid = errors.New("invalid sni host mismatch policy")
	errRedirectPolicyInvalid        = errors.New("invalid redirect policy")
	errDestinationResolutionInvalid = errors.New("invalid destination resolution mode")
	errRequestStartNil              = errors.New("request start is nil")
	errHeartbeatRequestNil          = errors.New("heartbeat request is nil")
	errWorkerHealthInvalid          = errors.New("invalid worker health")
	errAssignAckNil                 = errors.New("assign ack is nil")
	errAssignAckCodeInvalid         = errors.New("invalid assign ack code")
	errUpstreamProxyModeMismatch    = errors.New("upstream proxy instruction does not match destination resolution mode")
	errUpstreamProxyIDInvalid       = errors.New("invalid upstream proxy id")
	errProviderSessionIDInvalid     = errors.New("invalid provider session id")
	errUpstreamProxyCountryInvalid  = errors.New("invalid upstream proxy country")
	errUpstreamProxyRegionInvalid   = errors.New("invalid upstream proxy region")
	errUpstreamProxyIPTypeInvalid   = errors.New("invalid upstream proxy ip type")
)

// Validate checks AssignRequest fields for P0 constraints.
func (m *AssignRequest) Validate() error {
	if m == nil {
		return errAssignRequestNil
	}

	if !m.Mode.Valid() {
		return errAssignRequestModeInvalid
	}

	return nil
}

// Validate checks DestinationPolicy fields for P0 constraints.
func (m *DestinationPolicy) Validate() error {
	if m == nil {
		return errDestinationPolicyNil
	}

	if !m.SniHostMismatchPolicy.Valid() {
		return errSNIHostMismatchPolicyInvalid
	}

	if !m.RedirectPolicy.Valid() {
		return errRedirectPolicyInvalid
	}

	if !m.ResolutionMode.Valid() {
		return errDestinationResolutionInvalid
	}

	return nil
}

// Validate checks RequestStart fields for P0 constraints.
func (m *RequestStart) Validate() error {
	if m == nil {
		return errRequestStartNil
	}

	err := m.DestinationPolicy.Validate()
	if err != nil {
		return err
	}

	remote := m.DestinationPolicy.GetResolutionMode() == DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
	switch {
	case remote && m.UpstreamProxy == nil:
		return errUpstreamProxyModeMismatch
	case !remote && m.UpstreamProxy != nil:
		return errUpstreamProxyModeMismatch
	case remote:
		return m.UpstreamProxy.Validate()
	}

	return nil
}

// Validate checks UpstreamProxyInstruction fields against the canonical
// bounds. The upstream proxy ID must be non-empty.
func (m *UpstreamProxyInstruction) Validate() error {
	if m == nil {
		return errUpstreamProxyModeMismatch
	}

	if !ValidUpstreamProxyID(m.UpstreamProxyId) {
		return errUpstreamProxyIDInvalid
	}

	if s := m.ProviderSessionId; s != "" && !validProviderSessionID(s) {
		return errProviderSessionIDInvalid
	}

	if s := m.Country; s != "" && !validCountry(s) {
		return errUpstreamProxyCountryInvalid
	}

	if !validOptionalText(m.Region, MaxUpstreamProxyRegionBytes) {
		return errUpstreamProxyRegionInvalid
	}

	if !validOptionalText(m.IpType, MaxUpstreamProxyRegionBytes) {
		return errUpstreamProxyIPTypeInvalid
	}

	return nil
}

const (
	upstreamProxyIDBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-"
	lowerHexBytes        = "0123456789abcdef"
)

// ValidUpstreamProxyID reports whether s is 1-128 ASCII bytes from
// [A-Za-z0-9._:-].
func ValidUpstreamProxyID(s string) bool {
	if len(s) == 0 || len(s) > MaxUpstreamProxyIDBytes {
		return false
	}

	for i := 0; i < len(s); i++ {
		if strings.IndexByte(upstreamProxyIDBytes, s[i]) < 0 {
			return false
		}
	}

	return true
}

func validProviderSessionID(s string) bool {
	if len(s) != ProviderSessionIDBytes {
		return false
	}

	for i := 0; i < len(s); i++ {
		if strings.IndexByte(lowerHexBytes, s[i]) < 0 {
			return false
		}
	}

	return true
}

func validCountry(s string) bool {
	return len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z'
}

// validOptionalText accepts empty, or 1-maxBytes of valid UTF-8 without
// control characters or surrounding whitespace.
func validOptionalText(s string, maxBytes int) bool {
	if s == "" {
		return true
	}

	if len(s) > maxBytes || !utf8.ValidString(s) {
		return false
	}

	if s != strings.TrimSpace(s) {
		return false
	}

	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

// Validate checks HeartbeatRequest fields for P0 constraints.
func (m *HeartbeatRequest) Validate() error {
	if m == nil {
		return errHeartbeatRequestNil
	}

	if !m.Health.Valid() {
		return errWorkerHealthInvalid
	}

	return nil
}

// Validate checks AssignAck fields for P0 constraints.
func (m *AssignAck) Validate() error {
	if m == nil {
		return errAssignAckNil
	}

	if !m.Code.Valid() {
		return errAssignAckCodeInvalid
	}

	return nil
}

// Valid reports whether the error code is known.
func (e ErrorCode) Valid() bool {
	_, ok := ErrorCode_name[int32(e)]

	return ok
}

// Valid reports whether the timeout type is known.
func (e TimeoutType) Valid() bool {
	_, ok := TimeoutType_name[int32(e)]

	return ok
}

// Valid reports whether the assign ack code is known.
func (e AssignAckCode) Valid() bool {
	_, ok := AssignAckCode_name[int32(e)]

	return ok
}

// Valid reports whether the request mode is known.
func (e RequestMode) Valid() bool {
	_, ok := RequestMode_name[int32(e)]

	return ok
}

// Valid reports whether the worker health value is known.
func (e WorkerHealth) Valid() bool {
	_, ok := WorkerHealth_name[int32(e)]

	return ok
}

// Valid reports whether the SNI host mismatch policy is known.
func (e SniHostMismatchPolicy) Valid() bool {
	_, ok := SniHostMismatchPolicy_name[int32(e)]

	return ok
}

// Valid reports whether the redirect policy is known.
func (e RedirectPolicy) Valid() bool {
	_, ok := RedirectPolicy_name[int32(e)]

	return ok
}

// Valid reports whether the destination resolution mode is known.
func (e DestinationResolutionMode) Valid() bool {
	_, ok := DestinationResolutionMode_name[int32(e)]

	return ok
}
