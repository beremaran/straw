package egress

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestRequestStartStreamingFixtures(t *testing.T) {
	var fixture struct {
		RequestStart struct {
			Direct struct {
				WireHex string `json:"wire_hex"`
			} `json:"direct"`
			UpstreamProxy struct {
				WireHex     string `json:"wire_hex"`
				Instruction struct {
					UpstreamProxyID   string `json:"upstream_proxy_id"`
					ProviderSessionID string `json:"provider_session_id"`
					Country           string `json:"country"`
					Region            string `json:"region"`
					IPType            string `json:"ip_type"`
				} `json:"upstream_proxy_instruction"`
			} `json:"upstream_proxy"`
		} `json:"request_start"`
	}
	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/streaming.json")
	if err != nil {
		t.Fatalf("read streaming fixture: %v", err)
	}
	err = json.Unmarshal(data, &fixture)
	if err != nil {
		t.Fatalf("decode streaming fixture: %v", err)
	}

	directWire := decodeFixtureHex(t, fixture.RequestStart.Direct.WireHex)
	var direct strawpb.RequestStart
	err = proto.Unmarshal(directWire, &direct)
	if err != nil {
		t.Fatalf("decode direct fixture: %v", err)
	}
	if direct.GetUpstreamProxy() != nil {
		t.Fatal("direct fixture carries an instruction")
	}
	err = validateRequestStart(&direct)
	if err != nil {
		t.Fatalf("validate direct fixture: %v", err)
	}

	proxyWire := decodeFixtureHex(t, fixture.RequestStart.UpstreamProxy.WireHex)
	var proxied strawpb.RequestStart
	err = proto.Unmarshal(proxyWire, &proxied)
	if err != nil {
		t.Fatalf("decode upstream proxy fixture: %v", err)
	}
	err = validateRequestStart(&proxied)
	if err != nil {
		t.Fatalf("validate upstream proxy fixture: %v", err)
	}
	inst := proxied.GetUpstreamProxy()
	want := fixture.RequestStart.UpstreamProxy.Instruction
	if inst.GetUpstreamProxyId() != want.UpstreamProxyID ||
		inst.GetProviderSessionId() != want.ProviderSessionID ||
		inst.GetCountry() != want.Country ||
		inst.GetRegion() != want.Region ||
		inst.GetIpType() != want.IPType {
		t.Fatalf("instruction = %v, want fixture values", inst)
	}

	roundTrip, err := proto.MarshalOptions{Deterministic: true}.Marshal(&proxied)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(roundTrip, proxyWire) {
		t.Fatalf("round trip = %x, want %x", roundTrip, proxyWire)
	}
}

func TestRequestStartUpstreamProxyInvariants(t *testing.T) {
	direct := &strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
	}}
	err := validateRequestStart(direct)
	if err != nil {
		t.Fatalf("direct request without instruction: %v", err)
	}

	remote := &strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
	}, UpstreamProxy: &strawpb.UpstreamProxyInstruction{UpstreamProxyId: testUpstreamProxyID}}
	err = validateRequestStart(remote)
	if err != nil {
		t.Fatalf("remote request with valid instruction: %v", err)
	}

	remote.UpstreamProxy = nil
	if validateRequestStart(remote) == nil {
		t.Fatal("remote request without instruction passed validation")
	}
	direct.UpstreamProxy = &strawpb.UpstreamProxyInstruction{UpstreamProxyId: testUpstreamProxyID}
	if validateRequestStart(direct) == nil {
		t.Fatal("direct request with instruction passed validation")
	}
	if validateRequestStart(&strawpb.RequestStart{}) == nil {
		t.Fatal("request without destination policy passed validation")
	}
	if validateRequestStart(&strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode(99),
	}}) == nil {
		t.Fatal("unknown resolution mode passed validation")
	}
}

func decodeFixtureHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatalf("decode fixture hex: %v", err)
	}

	return decoded
}
