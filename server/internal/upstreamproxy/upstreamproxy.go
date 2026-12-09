package upstreamproxy

import (
	"fmt"
	"text/template"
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

const (
	AuthNone  = "none"
	AuthBasic = "basic"
)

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

func NewProfileError(profileID, reason string, cause error) *ProfileError {
	return &ProfileError{ProfileID: profileID, Reason: reason, Cause: cause}
}

type Config struct {
	ID       string     `json:"id"`
	Endpoint string     `json:"endpoint"`
	Auth     AuthConfig `json:"auth"`
	Defaults Defaults   `json:"defaults,omitzero"`
}
type AuthConfig struct {
	Type             string `json:"type"`
	UsernameEnv      string `json:"username_env,omitempty"`
	PasswordEnv      string `json:"password_env,omitempty"`
	UsernameTemplate string `json:"username_template,omitempty"`
}
type Defaults struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	IPType  string `json:"ip_type,omitempty"`
}
type Capabilities struct {
	Countries []string
	Regions   []string
	IPTypes   []string
}
type Profile struct {
	id              string
	endpointScheme  string
	endpointHost    string
	endpointPort    string
	endpointAddress string
	auth            auth
	defaults        defaults
}

func (p Profile) ID() string {
	return p.id
}

func (p Profile) EndpointAddress() string {
	return p.endpointAddress
}

func (p Profile) IsTLS() bool {
	return p.endpointScheme == "https"
}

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
