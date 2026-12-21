package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/beremaran/straw/server/internal/egress/profilecatalog/catalog"
)

func checkedInDataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "internal", "egress", "profilecatalog", "data")
	if _, err := os.Stat(filepath.Join(dir, "chrome.json")); err != nil {
		t.Skipf("checked-in catalogue not present: %v", err)
	}
	return dir
}

func TestPinnedUpstreamMatchesCheckedInData(t *testing.T) {
	dir := checkedInDataDir(t)
	families, err := readExpandedFamilies(dir)
	if err != nil {
		t.Fatalf("read checked-in data: %v", err)
	}
	checkedIn := make(map[string]catalog.Profile)
	for _, profiles := range families {
		for _, p := range profiles {
			checkedIn[p.Name] = p
		}
	}
	names := make(map[string]bool, len(checkedIn))
	for name := range checkedIn {
		names[name] = true
	}

	upstreamFamilies, _, err := ExtractUpstream(names)
	if err != nil {
		t.Fatalf("extract pinned upstream: %v", err)
	}
	byName := make(map[string]catalog.Profile, len(checkedIn))
	for _, ps := range upstreamFamilies {
		for _, p := range ps {
			byName[p.Name] = p
		}
	}
	if len(byName) != len(checkedIn) {
		t.Fatalf("extracted %d profiles, checked-in catalogue has %d", len(byName), len(checkedIn))
	}
	for name, profile := range checkedIn {
		up, ok := byName[name]
		if !ok {
			t.Errorf("checked-in profile %s has no counterpart in the pinned upstream catalogue", name)
			continue
		}
		if !reflect.DeepEqual(profile, up) {
			t.Errorf("checked-in profile %s drifted from the pinned upstream catalogue", name)
		}
	}
	for name := range byName {
		if _, ok := checkedIn[name]; !ok {
			t.Errorf("pinned upstream profile %s is not in the checked-in catalogue", name)
		}
	}
}
