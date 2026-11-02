package strawpb_test

import (
	"bytes"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const chrome120Profile = "chrome_120"

func TestValidateRejectsUnknownEnums(t *testing.T) {
	t.Run("request start", func(t *testing.T) {
		msg := &strawpb.RequestStart{
			Mode:              strawpb.RequestMode(99),
			RedirectPolicy:    strawpb.RedirectPolicy(99),
			PolicyVersion:     "v1",
			Method:            "GET",
			Url:               "https://example.invalid/",
			DeadlineUnixMs:    1,
			DestinationPolicy: &strawpb.DestinationPolicy{},
		}

		err := msg.Validate()
		if err == nil {
			t.Fatal("expected unknown request enums to be rejected")
		}
	})

	t.Run("removed worker health values", func(t *testing.T) {
		if (strawpb.WorkerHealth(2)).Valid() || (strawpb.WorkerHealth(3)).Valid() {
			t.Fatal("removed worker health values must be rejected")
		}
	})

	t.Run("removed SNI mismatch policies", func(t *testing.T) {
		if (strawpb.SniHostMismatchPolicy(1)).Valid() || (strawpb.SniHostMismatchPolicy(2)).Valid() {
			t.Fatal("removed SNI mismatch policies must be rejected")
		}
	})
}

func TestFingerprintProfileFieldsAreAdditiveAndRoundTrip(t *testing.T) {
	t.Parallel()

	legacy := &strawpb.RegisterRequest{
		WorkerId:      "worker-1",
		ProtocolMajor: 1,
	}
	legacyWire, err := proto.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy registration: %v", err)
	}
	if want := []byte{0x0a, 0x08, 'w', 'o', 'r', 'k', 'e', 'r', '-', '1', 0x28, 0x01}; !bytes.Equal(legacyWire, want) {
		t.Fatalf("legacy registration bytes changed: got %x, want %x", legacyWire, want)
	}

	legacy.SupportedFingerprintProfiles = []string{chrome120Profile}
	profileWire, err := proto.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal registration with profile capability: %v", err)
	}
	var decoded strawpb.RegisterRequest
	err = proto.Unmarshal(profileWire, &decoded)
	if err != nil {
		t.Fatalf("unmarshal registration with profile capability: %v", err)
	}
	if got := decoded.SupportedFingerprintProfiles; !slices.Equal(got, []string{chrome120Profile}) {
		t.Fatalf("supported fingerprint profiles = %v, want [chrome_120]", got)
	}

	outbound := &strawpb.OutboundStartFrame{
		TargetHost:                 "example.test",
		Attempt:                    1,
		ExecutedFingerprintProfile: chrome120Profile,
	}
	outboundWire, err := proto.Marshal(outbound)
	if err != nil {
		t.Fatalf("marshal outbound start frame: %v", err)
	}
	var decodedOutbound strawpb.OutboundStartFrame
	err = proto.Unmarshal(outboundWire, &decodedOutbound)
	if err != nil {
		t.Fatalf("unmarshal outbound start frame: %v", err)
	}
	if got := decodedOutbound.ExecutedFingerprintProfile; got != chrome120Profile {
		t.Fatalf("executed fingerprint profile = %q, want chrome_120", got)
	}
}
