package egress

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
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

func TestRequestStartRejectsUnknownDestinationPolicyEnums(t *testing.T) {
	tests := []struct {
		name   string
		policy func(*strawpb.DestinationPolicy)
	}{
		{name: "SNI host mismatch", policy: func(p *strawpb.DestinationPolicy) { p.SniHostMismatchPolicy = strawpb.SniHostMismatchPolicy(1) }},
		{name: "redirect", policy: func(p *strawpb.DestinationPolicy) { p.RedirectPolicy = strawpb.RedirectPolicy(99) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			start := &strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
				ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
			}}
			test.policy(start.DestinationPolicy)
			if validateRequestStart(start) == nil {
				t.Fatal("unknown destination policy enum passed validation")
			}
		})
	}
}

func TestRequestStartRejectsInvalidUpstreamProxyInstruction(t *testing.T) {
	tests := []struct {
		name   string
		change func(*strawpb.UpstreamProxyInstruction)
	}{
		{name: "empty id", change: func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = "" }},
		{name: "oversized id", change: func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = strings.Repeat("x", 129) }},
		{name: "invalid id character", change: func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = "bad id" }},
		{name: "invalid session", change: func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = "ABC" }},
		{name: "uppercase session", change: func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = strings.Repeat("A", 32) }},
		{name: "nonhex session", change: func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = strings.Repeat("g", 32) }},
		{name: "invalid country", change: func(m *strawpb.UpstreamProxyInstruction) { m.Country = "au" }},
		{name: "long country", change: func(m *strawpb.UpstreamProxyInstruction) { m.Country = "AUS" }},
		{name: "oversized region", change: func(m *strawpb.UpstreamProxyInstruction) { m.Region = strings.Repeat("r", 129) }},
		{name: "region whitespace", change: func(m *strawpb.UpstreamProxyInstruction) { m.Region = " nsw" }},
		{name: "region invalid utf8", change: func(m *strawpb.UpstreamProxyInstruction) { m.Region = "\xff" }},
		{name: "region control", change: func(m *strawpb.UpstreamProxyInstruction) { m.Region = "nsw\n" }},
		{name: "ip type control", change: func(m *strawpb.UpstreamProxyInstruction) { m.IpType = "resi\x00dential" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			start := &strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
				ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
			}, UpstreamProxy: &strawpb.UpstreamProxyInstruction{
				UpstreamProxyId:   "profile-1",
				ProviderSessionId: "0123456789abcdef0123456789abcdef",
				Country:           "AU",
				Region:            testUpstreamProxyRegion,
				IpType:            testUpstreamProxyIPType,
			}}
			test.change(start.UpstreamProxy)
			if validateRequestStart(start) == nil {
				t.Fatal("invalid instruction passed validation")
			}
		})
	}

	start := &strawpb.RequestStart{DestinationPolicy: &strawpb.DestinationPolicy{
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
	}, UpstreamProxy: &strawpb.UpstreamProxyInstruction{UpstreamProxyId: "profile-1"}}
	err := validateRequestStart(start)
	if err != nil {
		t.Fatalf("empty optional proxy fields: %v", err)
	}
}

func TestOldDecoderIgnoresUpstreamProxyInstruction(t *testing.T) {
	proxied := &strawpb.RequestStart{
		Url: "https://www.example.com/",
		DestinationPolicy: &strawpb.DestinationPolicy{
			ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
		},
		UpstreamProxy: &strawpb.UpstreamProxyInstruction{
			UpstreamProxyId: "brightdata-resi",
			Country:         "AU",
		},
	}
	wire, err := proto.MarshalOptions{Deterministic: true}.Marshal(proxied)
	if err != nil {
		t.Fatal(err)
	}

	idx := bytes.LastIndex(wire, []byte{0x82, 0x01})
	if idx < 0 {
		t.Fatalf("field 16 tag not found in %x", wire)
	}
	length := int(wire[idx+2])
	oldForm := wire[:idx]
	if len(wire) != idx+3+length {
		t.Fatalf("field 16 is not the trailing field: %x", wire)
	}

	var decoded strawpb.RequestStart
	err = proto.Unmarshal(oldForm, &decoded)
	if err != nil {
		t.Fatalf("old wire form rejected: %v", err)
	}
	if decoded.GetUpstreamProxy() != nil {
		t.Fatal("old wire form unexpectedly carries an instruction")
	}
	if decoded.GetUrl() != proxied.GetUrl() || decoded.GetDestinationPolicy().GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		t.Fatal("known fields were not retained without field 16")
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
