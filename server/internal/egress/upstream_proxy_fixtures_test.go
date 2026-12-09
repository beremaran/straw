package egress

import (
	"net"
	"strconv"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func resolveTestProfiles(t *testing.T, endpoint string, basic bool) map[string]upstreamproxy.Profile {
	t.Helper()
	auth := upstreamproxy.AuthConfig{Type: upstreamproxy.AuthNone}
	if basic {
		t.Setenv("TEST_CONNECT_PROXY_USERNAME", testUpstreamProxyUsername)
		t.Setenv("TEST_CONNECT_PROXY_PASSWORD", "secret")
		auth = upstreamproxy.AuthConfig{
			Type:             upstreamproxy.AuthBasic,
			UsernameEnv:      "TEST_CONNECT_PROXY_USERNAME",
			PasswordEnv:      "TEST_CONNECT_PROXY_PASSWORD",
			UsernameTemplate: "{{.Username}}-country-{{lower .Country}}-session-{{.Session}}",
		}
	}
	profiles, err := upstreamproxy.Resolve([]upstreamproxy.Config{{ID: testUpstreamProxyID, Endpoint: endpoint, Auth: auth}}, upstreamproxy.Capabilities{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	return profiles
}

func newProxyExecutor(t *testing.T, endpoint string, resolver Resolver, additional ExecutorOptions) *Executor {
	t.Helper()
	additional.Resolver = resolver
	additional.UpstreamProxyProfiles = resolveTestProfiles(t, endpoint, true)
	additional.UpstreamProxyPools = map[string]string{testUpstreamProxyPool: testUpstreamProxyID}

	return NewExecutor(additional)
}

func remoteRequestStart(rawURL string) *strawpb.RequestStart {
	start := requestStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remoteTunnelStart(rawURL string) *strawpb.RequestStart {
	start := tunnelStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remotePolicy() *strawpb.DestinationPolicy {
	return &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
	}
}

func testProxyInstruction() *strawpb.UpstreamProxyInstruction {
	return &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId:   testUpstreamProxyID,
		ProviderSessionId: testUpstreamProxySession,
		Country:           "AU",
		Region:            testUpstreamProxyRegion,
		IpType:            testUpstreamProxyIPType,
	}
}

func authorityFromURL(t *testing.T, rawURL string) string {
	t.Helper()
	target, failure := parseTarget(&strawpb.RequestStart{Url: rawURL})
	if failure != nil {
		t.Fatalf("parseTarget() failure = %v", failure)
	}

	return net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10))
}

func responseHeaderValue(response *strawpb.ResponseStart, name string) string {
	for _, header := range response.GetHeaders() {
		if header.GetName() == name {
			return string(header.GetValue())
		}
	}

	return ""
}

func portFromAddress(t *testing.T, address string) string {
	t.Helper()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("SplitHostPort(%q): %v", address, err)
	}

	return port
}
