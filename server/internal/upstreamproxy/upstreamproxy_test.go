package upstreamproxy

import (
	"bytes"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	testUpstreamProxyID       = "proxy-profile"
	testUpstreamProxyUsername = "account"
	testUpstreamProxyEnv      = "TEST_PROXY_USERNAME"
	testUpstreamProxyEndpoint = "http://proxy.test:8080"
	testUpstreamProxyRegion   = "nsw"
	testUpstreamProxyIPType   = "residential"
	testUpstreamProxySession  = "0123456789abcdef0123456789abcdef"
)

func TestResolveRendersProviderStyles(t *testing.T) {
	t.Setenv(testUpstreamProxyEnv, testUpstreamProxyUsername)
	t.Setenv("TEST_PROXY_PASSWORD", "secret")

	instruction := &strawpb.UpstreamProxyInstruction{
		ProviderSessionId: testUpstreamProxySession,
		Country:           "NZ",
	}
	tests := map[string]struct {
		template string
		want     string
	}{
		"bright-data": {
			template: "{{.Username}}{{if .Country}}-country-{{lower .Country}}{{end}}{{if .Session}}-session-{{.Session}}{{end}}",
			want:     "account-country-nz-session-0123456789abcdef0123456789abcdef",
		},
		"oxylabs": {
			template: "{{.Username}}{{if .Country}}-cc-{{upper .Country}}{{end}}{{if .Session}}-sessid-{{.Session}}{{end}}",
			want:     "account-cc-NZ-sessid-0123456789abcdef0123456789abcdef",
		},
		"apify": {
			template: "{{.Username}}{{if .Session}},session-{{.Session}}{{end}}{{if .Country}},country-{{upper .Country}}{{end}}",
			want:     "account,session-0123456789abcdef0123456789abcdef,country-NZ",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			profiles, err := Resolve([]Config{{
				ID:       testUpstreamProxyID,
				Endpoint: testUpstreamProxyEndpoint,
				Auth: AuthConfig{
					Type:             AuthBasic,
					UsernameEnv:      testUpstreamProxyEnv,
					PasswordEnv:      "TEST_PROXY_PASSWORD",
					UsernameTemplate: test.template,
				},
				Defaults: Defaults{Country: "AU", Region: testUpstreamProxyRegion, IPType: testUpstreamProxyIPType},
			}}, Capabilities{})
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}

			got, err := profiles[testUpstreamProxyID].renderUsername(instruction)
			if err != nil {
				t.Fatalf("renderUsername() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("rendered username = %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveOptionalFieldsAndEmptyPassword(t *testing.T) {
	t.Setenv(testUpstreamProxyEnv, testUpstreamProxyUsername)
	t.Setenv("TEST_PROXY_EMPTY_PASSWORD", "")

	profiles, err := Resolve([]Config{{
		ID:       testUpstreamProxyID,
		Endpoint: "https://proxy.test:443",
		Auth: AuthConfig{
			Type:             AuthBasic,
			UsernameEnv:      testUpstreamProxyEnv,
			PasswordEnv:      "TEST_PROXY_EMPTY_PASSWORD",
			UsernameTemplate: "{{.Username}}{{if .Session}}-session-{{.Session}}{{end}}{{if .Region}}-region-{{lower .Region}}{{end}}",
		},
	}}, Capabilities{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	profile := profiles[testUpstreamProxyID]
	username, err := profile.renderUsername(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if username != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want optional segments omitted", username)
	}
	authorization, err := profile.ProxyAuthorization(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		t.Fatalf("ProxyAuthorization() error = %v", err)
	}
	if authorization != "Basic "+base64.StdEncoding.EncodeToString([]byte("account:")) {
		t.Fatalf("authorization = %q, want Basic account with empty password", authorization)
	}
}

func TestResolveDefaultsUsernameTemplate(t *testing.T) {
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	t.Setenv("TEST_PROXY_DEFAULT_USERNAME", testUpstreamProxyUsername)

	profiles, err := Resolve([]Config{{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth: AuthConfig{
			Type:        AuthBasic,
			UsernameEnv: "TEST_PROXY_DEFAULT_USERNAME",
		},
	}}, Capabilities{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if strings.Contains(logs.String(), "discards provider session") {
		t.Fatalf("profile validation logged a provider session warning: %s", logs.String())
	}

	got, err := profiles[testUpstreamProxyID].renderUsername(&strawpb.UpstreamProxyInstruction{ProviderSessionId: "session-one"})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if got != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want %q", got, testUpstreamProxyUsername)
	}

	got, err = profiles[testUpstreamProxyID].renderUsername(&strawpb.UpstreamProxyInstruction{ProviderSessionId: "session-two"})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if got != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want %q when the session changes", got, testUpstreamProxyUsername)
	}
}

func TestResolveValidatesStaticConfig(t *testing.T) {
	valid := Config{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth:     AuthConfig{Type: AuthNone},
	}
	tests := map[string]func(*Config){
		"empty id": func(profile *Config) {
			profile.ID = ""
		},
		"invalid id": func(profile *Config) {
			profile.ID = "bad profile"
		},
		"oversized id": func(profile *Config) {
			profile.ID = strings.Repeat("x", maxIDBytes+1)
		},
		"empty endpoint": func(profile *Config) {
			profile.Endpoint = ""
		},
		"unsupported endpoint scheme": func(profile *Config) {
			profile.Endpoint = "socks5://proxy.test:1080"
		},
		"endpoint without hostname": func(profile *Config) {
			profile.Endpoint = "http://:8080"
		},
		"endpoint without port": func(profile *Config) {
			profile.Endpoint = "http://proxy.test"
		},
		"endpoint with oversized port": func(profile *Config) {
			profile.Endpoint = "http://proxy.test:65536"
		},
		"endpoint with zero port": func(profile *Config) {
			profile.Endpoint = "http://proxy.test:0"
		},
		"endpoint with userinfo": func(profile *Config) {
			profile.Endpoint = "http://user:secret@proxy.test:8080"
		},
		"endpoint with path": func(profile *Config) {
			profile.Endpoint = testUpstreamProxyEndpoint + "/connect"
		},
		"endpoint with query": func(profile *Config) {
			profile.Endpoint = testUpstreamProxyEndpoint + "?x=1"
		},
		"endpoint with fragment": func(profile *Config) {
			profile.Endpoint = testUpstreamProxyEndpoint + "#fragment"
		},
		"oversized endpoint": func(profile *Config) {
			profile.Endpoint = "http://" + strings.Repeat("x", maxEndpointBytes) + ":80"
		},
		"unsupported auth": func(profile *Config) {
			profile.Auth.Type = "bearer"
		},
		"none with credentials": func(profile *Config) {
			profile.Auth.UsernameEnv = testUpstreamProxyEnv
		},
		"invalid default country": func(profile *Config) {
			profile.Defaults.Country = "au"
		},
		"default region whitespace": func(profile *Config) {
			profile.Defaults.Region = " " + testUpstreamProxyRegion
		},
		"default region invalid utf8": func(profile *Config) {
			profile.Defaults.Region = string([]byte{0xff})
		},
		"default region control": func(profile *Config) {
			profile.Defaults.Region = testUpstreamProxyRegion + "\n"
		},
		"oversized default ip type": func(profile *Config) {
			profile.Defaults.IPType = strings.Repeat("x", maxRegionBytes+1)
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			profile := valid
			mutate(&profile)

			_, err := Resolve([]Config{profile}, Capabilities{})
			if err == nil {
				t.Fatal("Resolve() error = nil, want rejection")
			}
		})
	}

	t.Run("duplicate profile", func(t *testing.T) {
		_, err := Resolve([]Config{valid, valid}, Capabilities{})
		if err == nil {
			t.Fatal("Resolve() error = nil, want duplicate rejection")
		}
	})
}

func TestResolvePreservesEndpointParseCause(t *testing.T) {
	const invalidEndpoint = "http://[::1"
	_, err := Resolve([]Config{{
		ID:       testUpstreamProxyID,
		Endpoint: invalidEndpoint,
		Auth:     AuthConfig{Type: AuthNone},
	}}, Capabilities{})
	if err == nil {
		t.Fatal("Resolve() error = nil, want invalid endpoint")
	}

	var parseErr *url.Error
	if !errors.As(err, &parseErr) {
		t.Fatalf("Resolve() error = %v, want wrapped URL parse cause", err)
	}
	if parseErr.URL != invalidEndpoint {
		t.Fatalf("URL parse error URL = %q, want %q", parseErr.URL, invalidEndpoint)
	}

	var proxyErr *ProfileError
	if !errors.As(err, &proxyErr) {
		t.Fatalf("Resolve() error = %v, want upstream proxy error", err)
	}
	if proxyErr.ProfileID != testUpstreamProxyID || proxyErr.Reason != reasonEndpointInvalid {
		t.Fatalf("upstream proxy error = %+v, want profile %q and reason %q", proxyErr, testUpstreamProxyID, reasonEndpointInvalid)
	}
}

func TestResolveRejectsDefaultsOutsideCapabilities(t *testing.T) {
	profile := Config{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth:     AuthConfig{Type: AuthNone},
		Defaults: Defaults{Country: "AU", Region: testUpstreamProxyRegion, IPType: testUpstreamProxyIPType},
	}
	tests := map[string]Capabilities{
		"country": {Countries: []string{"NZ"}, Regions: []string{testUpstreamProxyRegion}, IPTypes: []string{testUpstreamProxyIPType}},
		"region":  {Countries: []string{"AU"}, Regions: []string{"vic"}, IPTypes: []string{testUpstreamProxyIPType}},
		"ip type": {Countries: []string{"AU"}, Regions: []string{testUpstreamProxyRegion}, IPTypes: []string{"datacenter"}},
	}

	for name, capabilities := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Resolve([]Config{profile}, capabilities)
			if err == nil {
				t.Fatal("Resolve() error = nil, want capability contradiction")
			}
		})
	}
}

func TestResolveRejectsInvalidCredentialsAndTemplates(t *testing.T) {
	const missingEnvironment = "TEST_PROXY_ENVIRONMENT_THAT_MUST_NOT_EXIST"
	previous, existed := os.LookupEnv(missingEnvironment)
	err := os.Unsetenv(missingEnvironment)
	if err != nil {
		t.Fatalf("Unsetenv: %v", err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(missingEnvironment, previous)
		}
	})

	tests := map[string]struct {
		usernameEnv string
		username    string
		passwordEnv string
		password    string
		template    string
	}{
		"missing-environment":        {usernameEnv: missingEnvironment, template: defaultUsernameTemplate},
		"invalid-environment-name":   {usernameEnv: "9INVALID", template: defaultUsernameTemplate},
		"empty-username-environment": {template: defaultUsernameTemplate},
		"invalid-password-environment-name": {
			username: testUpstreamProxyUsername, passwordEnv: "BAD-NAME", template: defaultUsernameTemplate,
		},
		"missing-password-environment": {
			username: testUpstreamProxyUsername, passwordEnv: missingEnvironment, template: defaultUsernameTemplate,
		},
		"invalid-template":     {username: testUpstreamProxyUsername, template: "{{"},
		"unsupported-function": {username: testUpstreamProxyUsername, template: "{{printf \"%s\" .Username}}"},
		"oversized-template":   {username: testUpstreamProxyUsername, template: strings.Repeat("x", maxUsernameTemplate+1)},
		"username-control":     {username: "account\r\nleak", template: defaultUsernameTemplate},
		"password-control":     {username: testUpstreamProxyUsername, password: "secret\r\nleak", template: defaultUsernameTemplate},
		"template-nul":         {username: testUpstreamProxyUsername, template: defaultUsernameTemplate + "\x00"},
		"username-colon":       {username: "account:zone", template: defaultUsernameTemplate},
		"rendered-colon":       {username: testUpstreamProxyUsername, template: defaultUsernameTemplate + ":zone"},
		"rendered-oversize":    {username: strings.Repeat("x", maxRenderedCredential+1), template: defaultUsernameTemplate},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			usernameEnv := test.usernameEnv
			if usernameEnv == "" {
				usernameEnv = "TEST_PROXY_INVALID_USERNAME"
				t.Setenv(usernameEnv, test.username)
			}
			passwordEnv := test.passwordEnv
			if test.password != "" {
				passwordEnv = "TEST_PROXY_INVALID_PASSWORD"
				t.Setenv(passwordEnv, test.password)
			}

			_, err := Resolve([]Config{{
				ID:       testUpstreamProxyID,
				Endpoint: testUpstreamProxyEndpoint,
				Auth: AuthConfig{
					Type:             AuthBasic,
					UsernameEnv:      usernameEnv,
					PasswordEnv:      passwordEnv,
					UsernameTemplate: test.template,
				},
			}}, Capabilities{})
			if err == nil {
				t.Fatal("Resolve() error = nil, want rejection")
			}
			if strings.Contains(err.Error(), test.username) && test.username != "" {
				t.Fatalf("error leaked username value: %v", err)
			}
			if strings.Contains(err.Error(), test.password) && test.password != "" {
				t.Fatalf("error leaked password value: %v", err)
			}
		})
	}
}
