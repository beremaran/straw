package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func WriteFamilies(dir string, families map[string][]Profile) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}

	clients := make([]string, 0, len(families))
	for client := range families {
		clients = append(clients, client)
	}
	sort.Strings(clients)

	for _, client := range clients {
		path := filepath.Join(dir, FamilyFileName(client)+".json")
		if err := writeJSON(path, families[client]); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "wrote %s (%d profiles)\n", path, len(families[client]))
	}
	return nil
}

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o600)
}
