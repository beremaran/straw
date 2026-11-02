package config

import (
	"encoding/json"
	"strings"
	"testing"

	internalegress "git.kwilabs.net/straw/straw-monorepo/server/internal/egress"
)

const upstreamProxyTestProfileID = "provider-profile"

func TestLoadEgressUpstreamProxyDecodesSharedConfig(t *testing.T) {
	want := validEgressUpstreamProxyConfig().UpstreamProxies[0]
	got, err := loadEgressValue(t, validEgressUpstreamProxyConfig())
	if err != nil {
		t.Fatalf("LoadEgress() error = %v", err)
	}

	if got.UpstreamProxies[0] != want {
		t.Fatalf("upstream proxy = %+v, want decoded config %+v", got.UpstreamProxies[0], want)
	}
	if got.UpstreamProxies[0].Auth.UsernameTemplate != "" {
		t.Fatalf("username template = %q, want config decoding to leave the default unset", got.UpstreamProxies[0].Auth.UsernameTemplate)
	}
}

func TestLoadEgressUpstreamProxyNoneAuth(t *testing.T) {
	cfg := validEgressUpstreamProxyConfig()
	cfg.UpstreamProxies[0].Auth = internalegress.UpstreamProxyAuthConfig{Type: "none"}

	_, err := loadEgressValue(t, cfg)
	if err != nil {
		t.Fatalf("LoadEgress() error = %v", err)
	}
}

func TestLoadEgressDefersUpstreamProxyFieldValidation(t *testing.T) {
	cfg := validEgressUpstreamProxyConfig()
	cfg.UpstreamProxies[0].Endpoint = "socks5://proxy.example:1080"

	got, err := loadEgressValue(t, cfg)
	if err != nil {
		t.Fatalf("LoadEgress() error = %v, want config decoding to defer profile validation", err)
	}
	if got.UpstreamProxies[0].Endpoint != cfg.UpstreamProxies[0].Endpoint {
		t.Fatalf("endpoint = %q, want decoded value %q", got.UpstreamProxies[0].Endpoint, cfg.UpstreamProxies[0].Endpoint)
	}
}

func TestLoadEgressRejectsInvalidUpstreamProxyPoolReferences(t *testing.T) {
	tests := map[string]func(*EgressConfig){
		"unknown profile": func(c *EgressConfig) {
			c.Capabilities.AllowedPools[0].UpstreamProxyID = "unknown"
		},
		"unused profile": func(c *EgressConfig) {
			c.Capabilities.AllowedPools[0].UpstreamProxyID = ""
		},
		"duplicate pool": func(c *EgressConfig) {
			c.Capabilities.AllowedPools = append(c.Capabilities.AllowedPools, c.Capabilities.AllowedPools[0])
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validEgressUpstreamProxyConfig()
			mutate(&cfg)

			_, err := loadEgressValue(t, cfg)
			if err == nil {
				t.Fatal("LoadEgress() unexpectedly succeeded")
			}
		})
	}
}

func TestLoadEgressUpstreamProxyStrictJSON(t *testing.T) {
	raw := `{"config_version":"v1","egress":{"capabilities":{"allowed_pools":[{"pool_id":"proxy","upstream_proxy_id":"profile"}]},"upstream_proxies":[{"id":"profile","endpoint":"http://proxy.example:8080","auth":{"type":"none","token_env":"TOKEN"}}]}}`
	_, err := LoadEgress(writeConfig(t, raw))
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("LoadEgress() error = %v, want unknown field", err)
	}
}

func TestLoadEgressRejectsInvalidUTF8(t *testing.T) {
	raw := []byte(`{"config_version":"v1","egress":{"worker_id":"`)
	raw = append(raw, 0xff)
	raw = append(raw, []byte(`"}}`)...)

	_, err := LoadEgress(writeConfig(t, string(raw)))
	if err == nil || !strings.Contains(err.Error(), "invalid UTF-8") {
		t.Fatalf("LoadEgress() error = %v, want invalid UTF-8", err)
	}
}

func validEgressUpstreamProxyConfig() EgressConfig {
	return EgressConfig{
		Capabilities: EgressCapabilities{
			AllowedPools: []EgressPoolRef{{PoolID: "proxy-pool", UpstreamProxyID: upstreamProxyTestProfileID}},
			Countries:    []string{"AU"},
			Regions:      []string{"nsw"},
			IPTypes:      []string{"residential"},
		},
		UpstreamProxies: []internalegress.UpstreamProxyConfig{{
			ID:       upstreamProxyTestProfileID,
			Endpoint: "https://proxy.example:8443/",
			Auth: internalegress.UpstreamProxyAuthConfig{
				Type:        "basic",
				UsernameEnv: "STRAW_TEST_PROXY_USERNAME",
				PasswordEnv: "STRAW_TEST_PROXY_PASSWORD",
			},
			Defaults: internalegress.UpstreamProxyDefaults{Country: "AU", Region: "nsw", IPType: "residential"},
		}},
	}
}

func loadEgressValue(t *testing.T, cfg EgressConfig) (EgressConfig, error) {
	t.Helper()

	raw, err := json.Marshal(File{ConfigVersion: Version, Egress: &cfg})
	if err != nil {
		t.Fatal(err)
	}

	return LoadEgress(writeConfig(t, string(raw)))
}
