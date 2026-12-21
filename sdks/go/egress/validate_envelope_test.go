package egress

import "testing"

func TestValidateMaxPayload(t *testing.T) {
	t.Parallel()

	maxPayload := uint64(1_120_000)
	err := ValidateMaxPayload(&maxPayload, 1_048_576, 1_000_000, 1_000_000)
	if err != nil {
		t.Fatalf("ValidateMaxPayload() error = %v", err)
	}
	tooSmall := uint64(1_100_000)
	err = ValidateMaxPayload(&tooSmall, 1_048_576, 1_000_000, 1_000_000)
	if err == nil {
		t.Fatal("ValidateMaxPayload() = nil, want error")
	}
}

func TestValidateServersRejectsWhitespaceOnly(t *testing.T) {
	t.Parallel()

	for _, server := range []string{"", " \t\n"} {
		err := ValidateServers([]string{server})
		if err == nil {
			t.Fatalf("ValidateServers(%q) = nil, want error", server)
		}
	}
}

func TestValidateServersAcceptsConfiguredListAndRejectsEmptyList(t *testing.T) {
	t.Parallel()

	err := ValidateServers([]string{"nats://nats:4222"})
	if err != nil {
		t.Fatalf("ValidateServers() error = %v", err)
	}

	err = ValidateServers(nil)
	if err == nil {
		t.Fatal("ValidateServers(nil) = nil, want error")
	}
}
