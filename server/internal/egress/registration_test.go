package egress

import (
	"slices"
	"testing"
)

func TestFingerprintProfileRegistrationAdvertisesCapabilities(t *testing.T) {
	t.Parallel()

	caps := Capabilities{SupportedFingerprintProfiles: SupportedFingerprintProfiles()}
	req, err := BuildRegisterRequest(Identity{
		WorkerID:     "worker-1",
		ExecutorType: "egress",
	}, caps)
	if err != nil {
		t.Fatalf("BuildRegisterRequest: %v", err)
	}

	want := SupportedFingerprintProfiles()
	caps.SupportedFingerprintProfiles[0] = "mutated_after_build"
	if got := req.GetSupportedFingerprintProfiles(); !slices.Equal(got, want) {
		t.Fatalf("advertised fingerprint profiles = %v, want complete catalogue", got)
	}
}
