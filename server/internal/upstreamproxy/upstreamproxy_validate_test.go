package upstreamproxy

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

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
