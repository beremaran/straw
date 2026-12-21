package profilecatalog_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/beremaran/straw/server/internal/egress/profilecatalog/catalog"
)

func TestExtractedCatalogueMatchesCommittedData(t *testing.T) {
	t.Parallel()

	families, err := catalog.ExtractCatalogue()
	if err != nil {
		t.Fatalf("extract live catalogue: %v", err)
	}

	regenerated := t.TempDir()
	if err := catalog.WriteFamilies(regenerated, families); err != nil {
		t.Fatalf("write regenerated families: %v", err)
	}

	committed, err := filepath.Glob(filepath.Join("data", "*.json"))
	if err != nil {
		t.Fatalf("glob committed data: %v", err)
	}
	if len(committed) == 0 {
		t.Fatal("no committed data files found under data/")
	}

	expandedFamilies := map[string][]catalog.Profile{}
	for _, path := range committed {
		raw, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatalf("read committed %s: %v", filepath.Base(path), err)
		}
		var profiles []catalog.Profile
		if err := json.Unmarshal(raw, &profiles); err != nil {
			t.Fatalf("parse committed %s: %v", filepath.Base(path), err)
		}
		profiles, err = catalog.ExpandProfiles(profiles)
		if err != nil {
			t.Fatalf("expand committed %s: %v", filepath.Base(path), err)
		}
		for _, p := range profiles {
			expandedFamilies[p.Client] = append(expandedFamilies[p.Client], p)
		}
	}
	expanded := t.TempDir()
	if err := catalog.WriteFamilies(expanded, expandedFamilies); err != nil {
		t.Fatalf("write expanded families: %v", err)
	}

	for _, path := range committed {
		name := filepath.Base(path)
		want, err := os.ReadFile(filepath.Clean(filepath.Join(expanded, name)))
		if err != nil {
			t.Fatalf("read expanded %s: %v", name, err)
		}
		got, err := os.ReadFile(filepath.Clean(filepath.Join(regenerated, name)))
		if err != nil {
			t.Errorf("family %s absent from regenerated catalogue", name)
			continue
		}
		if !bytes.Equal(want, got) {
			t.Errorf("family %s does not match committed data", name)
		}
	}

	regeneratedFiles, err := filepath.Glob(filepath.Join(regenerated, "*.json"))
	if err != nil {
		t.Fatalf("glob regenerated data: %v", err)
	}
	if len(regeneratedFiles) != len(committed) {
		t.Errorf("family count mismatch: committed=%d regenerated=%d", len(committed), len(regeneratedFiles))
	}
}
