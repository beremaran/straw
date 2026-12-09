package upstreamproxy

import (
	"bytes"
	"encoding/base64"
	"log/slog"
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
