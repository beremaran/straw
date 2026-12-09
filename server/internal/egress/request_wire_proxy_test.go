package egress

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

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
