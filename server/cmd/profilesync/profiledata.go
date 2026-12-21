package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/beremaran/straw/server/internal/egress/profilecatalog/catalog"
)

func readCheckedInProfiles(dataDir string) (map[string]catalog.Profile, error) {
	files, err := readJSONDir(dataDir)
	if err != nil {
		return nil, err
	}
	profiles := make(map[string]catalog.Profile)
	for _, name := range sortedKeys(files) {
		var list []catalog.Profile
		if err := json.Unmarshal(files[name], &list); err != nil {
			return nil, err
		}
		for _, p := range list {
			profiles[p.Name] = p
		}
	}
	return profiles, nil
}

func readExpandedFamilies(dataDir string) (map[string][]catalog.Profile, error) {
	files, err := readJSONDir(dataDir)
	if err != nil {
		return nil, err
	}
	families := make(map[string][]catalog.Profile)
	for _, name := range sortedKeys(files) {
		var profiles []catalog.Profile
		if err := json.Unmarshal(files[name], &profiles); err != nil {
			return nil, err
		}
		profiles, err = catalog.ExpandProfiles(profiles)
		if err != nil {
			return nil, fmt.Errorf("expand %s: %w", name, err)
		}
		for _, p := range profiles {
			families[p.Client] = append(families[p.Client], p)
		}
	}
	for client := range families {
		slices.SortFunc(families[client], func(a, b catalog.Profile) int { return strings.Compare(a.Name, b.Name) })
	}
	return families, nil
}

func checkedInNames(dataDir string) (map[string]bool, error) {
	profiles, err := readCheckedInProfiles(dataDir)
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool, len(profiles))
	for name := range profiles {
		names[name] = true
	}
	return names, nil
}

func Compare(a, b string) (added, removed, changed []string, err error) {
	aFiles, err := readJSONDir(a)
	if err != nil {
		return nil, nil, nil, err
	}
	bFiles, err := readJSONDir(b)
	if err != nil {
		return nil, nil, nil, err
	}

	for _, name := range sortedKeys(aFiles) {
		if _, ok := bFiles[name]; !ok {
			added = append(added, name)
		}
	}
	for _, name := range sortedKeys(bFiles) {
		if _, ok := aFiles[name]; !ok {
			removed = append(removed, name)
		}
	}
	for name, aRaw := range aFiles {
		if bRaw, ok := bFiles[name]; ok && !bytes.Equal(aRaw, bRaw) {
			changed = append(changed, name)
		}
	}
	slices.Sort(changed)
	return added, removed, changed, nil
}

func readJSONDir(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Clean(filepath.Join(dir, e.Name())))
		if err != nil {
			return nil, err
		}
		files[e.Name()] = raw
	}
	return files, nil
}

func sortedKeys(files map[string][]byte) []string {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
