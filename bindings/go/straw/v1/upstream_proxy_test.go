package strawpb_test

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func directRequestStart() *strawpb.RequestStart {
	return &strawpb.RequestStart{
		Mode:   strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
		Method: "GET",
		Url:    "https://www.example.com/",
		DestinationPolicy: &strawpb.DestinationPolicy{
			ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_DIRECT_LOCAL,
		},
	}
}

func remoteRequestStart(instruction *strawpb.UpstreamProxyInstruction) *strawpb.RequestStart {
	start := directRequestStart()
	start.DestinationPolicy.ResolutionMode = strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_UPSTREAM_PROXY_REMOTE
	start.UpstreamProxy = instruction
	return start
}

func validInstruction() *strawpb.UpstreamProxyInstruction {
	return &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId:   "brightdata-resi",
		ProviderSessionId: "0123456789abcdef0123456789abcdef",
		Country:           "AU",
		Region:            "nsw",
		IpType:            "residential",
	}
}

func TestRequestStartUpstreamProxyInvariants(t *testing.T) {
	t.Parallel()

	if err := directRequestStart().Validate(); err != nil {
		t.Fatalf("direct request without instruction: %v", err)
	}
	if err := remoteRequestStart(validInstruction()).Validate(); err != nil {
		t.Fatalf("remote request with valid instruction: %v", err)
	}
	if err := remoteRequestStart(nil).Validate(); err == nil {
		t.Fatal("remote request without instruction validated")
	}
	withInstruction := directRequestStart()
	withInstruction.UpstreamProxy = validInstruction()
	if err := withInstruction.Validate(); err == nil {
		t.Fatal("direct request with instruction validated")
	}
}

func TestUpstreamProxyInstructionBounds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		mutate func(*strawpb.UpstreamProxyInstruction)
	}{
		{"empty id", func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = "" }},
		{"oversized id", func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = strings.Repeat("a", 129) }},
		{"bad id charset", func(m *strawpb.UpstreamProxyInstruction) { m.UpstreamProxyId = "bad id!" }},
		{"session uppercase", func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = strings.ToUpper(m.ProviderSessionId) }},
		{"session short", func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = "abc123" }},
		{"session non-hex", func(m *strawpb.UpstreamProxyInstruction) { m.ProviderSessionId = strings.Repeat("g", 32) }},
		{"country lowercase", func(m *strawpb.UpstreamProxyInstruction) { m.Country = "au" }},
		{"country long", func(m *strawpb.UpstreamProxyInstruction) { m.Country = "AUS" }},
		{"region control", func(m *strawpb.UpstreamProxyInstruction) { m.Region = "nsw\n" }},
		{"region whitespace", func(m *strawpb.UpstreamProxyInstruction) { m.Region = " nsw" }},
		{"region invalid utf8", func(m *strawpb.UpstreamProxyInstruction) { m.Region = "\xff" }},
		{"region oversized", func(m *strawpb.UpstreamProxyInstruction) { m.Region = strings.Repeat("r", 129) }},
		{"ip type control", func(m *strawpb.UpstreamProxyInstruction) { m.IpType = "resi\x00dential" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inst := validInstruction()
			tc.mutate(inst)
			if err := inst.Validate(); err == nil {
				t.Fatal("invalid instruction validated")
			}
			if err := remoteRequestStart(inst).Validate(); err == nil {
				t.Fatal("request with invalid instruction validated")
			}
		})
	}

	optional := validInstruction()
	optional.ProviderSessionId, optional.Country, optional.Region, optional.IpType = "", "", "", ""
	if err := optional.Validate(); err != nil {
		t.Fatalf("instruction with empty optional fields: %v", err)
	}
}

func TestUpstreamProxyBoundConstants(t *testing.T) {
	t.Parallel()

	if strawpb.MaxUpstreamProxyIDBytes != 128 ||
		strawpb.ProviderSessionIDBytes != 32 ||
		strawpb.MaxUpstreamProxyRegionBytes != 128 ||
		strawpb.MaxUpstreamProxyEndpointBytes != 1024 ||
		strawpb.MaxUpstreamProxyUsernameTemplateBytes != 4096 ||
		strawpb.MaxUpstreamProxyRenderedCredentialBytes != 4096 ||
		strawpb.MaxProxyAuthorizationBytes != 16*1024 ||
		strawpb.MaxEnvVarNameBytes != 128 {
		t.Fatal("canonical upstream proxy bounds changed")
	}
}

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
	readFixture(t, "streaming.json", &fixture)

	directWire := decodeHex(t, fixture.RequestStart.Direct.WireHex)
	var direct strawpb.RequestStart
	if err := proto.Unmarshal(directWire, &direct); err != nil {
		t.Fatalf("decode direct fixture: %v", err)
	}
	if direct.UpstreamProxy != nil {
		t.Fatal("direct fixture carries an instruction")
	}
	if err := direct.Validate(); err != nil {
		t.Fatalf("direct fixture validation: %v", err)
	}

	proxyWire := decodeHex(t, fixture.RequestStart.UpstreamProxy.WireHex)
	var proxied strawpb.RequestStart
	if err := proto.Unmarshal(proxyWire, &proxied); err != nil {
		t.Fatalf("decode upstream proxy fixture: %v", err)
	}
	if err := proxied.Validate(); err != nil {
		t.Fatalf("upstream proxy fixture validation: %v", err)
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

// TestOldDecoderIgnoresUpstreamProxyInstruction emulates the previous tagged
// decoder by stripping field 16 from the wire form: every known field must be
// retained. The new decoder accepting the stripped (old) wire form is asserted
// by TestRequestStartStreamingFixtures' direct case.
func TestOldDecoderIgnoresUpstreamProxyInstruction(t *testing.T) {
	proxied := remoteRequestStart(validInstruction())
	wire, err := proto.MarshalOptions{Deterministic: true}.Marshal(proxied)
	if err != nil {
		t.Fatal(err)
	}

	// Field 16 is the final top-level field in the deterministic encoding.
	// Locate it as tag 0x82 0x01 (field 16, wire type 2) with a one-byte
	// length prefix.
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
	if err := proto.Unmarshal(oldForm, &decoded); err != nil {
		t.Fatalf("old wire form rejected: %v", err)
	}
	if decoded.UpstreamProxy != nil {
		t.Fatal("old wire form unexpectedly carries an instruction")
	}
	if decoded.GetUrl() != proxied.GetUrl() ||
		decoded.GetDestinationPolicy().GetResolutionMode() != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_UPSTREAM_PROXY_REMOTE {
		t.Fatal("known fields were not retained without field 16")
	}
}
