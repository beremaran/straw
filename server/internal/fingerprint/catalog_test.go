package fingerprint

import (
	"slices"
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

func TestNamesMatchSortedProfileCatalogKeys(t *testing.T) {
	want := make([]string, 0, len(profilecatalog.MappedTLSClients))
	for name := range profilecatalog.MappedTLSClients {
		want = append(want, name)
	}
	slices.Sort(want)

	got := Names()
	if !slices.Equal(got, want) {
		t.Fatalf("Names() = %v, want sorted profile catalogue keys %v", got, want)
	}

	for _, name := range got {
		if !Contains(name) {
			t.Errorf("Contains(%q) = false, want true", name)
		}
	}
	if Contains("not_a_profile") {
		t.Errorf("Contains(%q) = true, want false", "not_a_profile")
	}

	got[0] = "mutated"
	if names := Names(); !slices.Equal(names, want) {
		t.Fatalf("Names() after caller mutation = %v, want %v", names, want)
	}
}
