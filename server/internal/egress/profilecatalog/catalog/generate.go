package catalog

import (
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func Generate(dataDir, outDir string) error {
	files, err := filepath.Glob(filepath.Join(dataDir, "*.json"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no data files found in %s", dataDir)
	}

	byFamily := make(map[string][]Profile)
	for _, file := range files {
		raw, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			return err
		}
		var profiles []Profile
		if err := json.Unmarshal(raw, &profiles); err != nil {
			return fmt.Errorf("parse %s: %w", file, err)
		}
		profiles, err = ExpandProfiles(profiles)
		if err != nil {
			return fmt.Errorf("expand %s: %w", file, err)
		}
		for _, p := range profiles {
			byFamily[p.Client] = append(byFamily[p.Client], p)
		}
	}

	clients := make([]string, 0, len(byFamily))
	for client := range byFamily {
		clients = append(clients, client)
	}
	sort.Strings(clients)

	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}

	var all []Profile
	for _, client := range clients {
		src, err := renderFamily(client, byFamily[client])
		if err != nil {
			return fmt.Errorf("render %s: %w", client, err)
		}
		formatted, err := format.Source(src)
		if err != nil {
			return fmt.Errorf("format %s: %w", client, err)
		}
		out := filepath.Join(outDir, FamilyFileName(client)+"_profiles_generated.go")
		if err := os.WriteFile(out, formatted, 0o600); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "generated %s (%d profiles)\n", out, len(byFamily[client]))
		all = append(all, byFamily[client]...)
	}

	registry, err := renderRegistry(all)
	if err != nil {
		return fmt.Errorf("render registry: %w", err)
	}
	formatted, err := format.Source(registry)
	if err != nil {
		return fmt.Errorf("format registry: %w", err)
	}
	out := filepath.Join(outDir, "registry_generated.go")
	if err := os.WriteFile(out, formatted, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "generated %s\n", out)
	return nil
}

func varName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r - 'A' + 'a')
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	v := b.String()
	if v == "" {
		v = "profile"
	}
	return v
}

func renderFamily(client string, profiles []Profile) ([]byte, error) {
	varNames := make(map[string]struct{}, len(profiles))
	for _, p := range profiles {
		vn := varName(p.Name)
		if _, dup := varNames[vn]; dup {
			return nil, fmt.Errorf("duplicate variable name %q in family %q", vn, client)
		}
		varNames[vn] = struct{}{}
	}

	needsHTTP2 := false
	needsDicttls := false
	for _, p := range profiles {
		if len(p.HTTP2.Settings) > 0 || p.HTTP2.HeaderPriority != nil || len(p.HTTP2.Priorities) > 0 {
			needsHTTP2 = true
		}
		for _, e := range p.TLS.Extensions {
			if e.Type == "encrypted_client_hello" && !isBoringGREASEECH(e) {
				needsDicttls = true
			}
		}
	}

	var b strings.Builder
	b.WriteString(headerComment)
	b.WriteString("package profilecatalog\n\nimport (\n")
	b.WriteString("\ttls \"github.com/bogdanfinn/utls\"\n")
	if needsDicttls {
		b.WriteString("\t\"github.com/bogdanfinn/utls/dicttls\"\n")
	}
	if needsHTTP2 {
		b.WriteString("\t\"golang.org/x/net/http2\"\n")
	}
	b.WriteString(")\n")

	for _, p := range profiles {
		b.WriteString("\n")
		b.WriteString(renderProfile(p))
	}
	return []byte(b.String()), nil
}
