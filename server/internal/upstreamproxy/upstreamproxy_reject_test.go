package upstreamproxy

import (
	"os"
	"strings"
	"testing"
)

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
