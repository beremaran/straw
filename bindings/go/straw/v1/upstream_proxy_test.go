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

	err := directRequestStart().Validate()
	if err != nil {
		t.Fatalf("direct request without instruction: %v", err)
	}
	err = remoteRequestStart(validInstruction()).Validate()
	if err != nil {
		t.Fatalf("remote request with valid instruction: %v", err)
	}
	err = remoteRequestStart(nil).Validate()
	if err == nil {
		t.Fatal("remote request without instruction validated")
	}
	withInstruction := directRequestStart()
	withInstruction.UpstreamProxy = validInstruction()
	err = withInstruction.Validate()
	if err == nil {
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
			err := inst.Validate()
			if err == nil {
				t.Fatal("invalid instruction validated")
			}
			err = remoteRequestStart(inst).Validate()
			if err == nil {
				t.Fatal("request with invalid instruction validated")
			}
		})
	}

	optional := validInstruction()
	optional.ProviderSessionId, optional.Country, optional.Region, optional.IpType = "", "", "", ""
	err := optional.Validate()
	if err != nil {
		t.Fatalf("instruction with empty optional fields: %v", err)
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
	err := proto.Unmarshal(directWire, &direct)
	if err != nil {
		t.Fatalf("decode direct fixture: %v", err)
	}
	if direct.UpstreamProxy != nil {
		t.Fatal("direct fixture carries an instruction")
	}
	err = direct.Validate()
	if err != nil {
		t.Fatalf("direct fixture validation: %v", err)
	}

	proxyWire := decodeHex(t, fixture.RequestStart.UpstreamProxy.WireHex)
	var proxied strawpb.RequestStart
	err = proto.Unmarshal(proxyWire, &proxied)
	if err != nil {
		t.Fatalf("decode upstream proxy fixture: %v", err)
	}
	err = proxied.Validate()
	if err != nil {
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
