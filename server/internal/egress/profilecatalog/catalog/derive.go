package catalog

import (
	"fmt"
	"slices"
)

func ExpandProfiles(profiles []Profile) ([]Profile, error) {
	byName := make(map[string]Profile, len(profiles))
	for _, p := range profiles {
		if p.DeriveFrom != "" {
			continue
		}
		if _, dup := byName[p.Name]; dup {
			return nil, fmt.Errorf("duplicate profile %q", p.Name)
		}
		byName[p.Name] = p
	}

	expanded := make([]Profile, 0, len(profiles))
	for _, p := range profiles {
		if p.DeriveFrom == "" {
			expanded = append(expanded, p)
			continue
		}
		base, ok := byName[p.DeriveFrom]
		if !ok {
			return nil, fmt.Errorf("profile %q derives from unknown or derived profile %q", p.Name, p.DeriveFrom)
		}
		if p.Client != "" && p.Client != base.Client {
			return nil, fmt.Errorf("profile %q derives from %q but declares client %q", p.Name, p.DeriveFrom, p.Client)
		}
		if len(p.TLS.CipherSuites) > 0 || len(p.TLS.CompressionMethods) > 0 || len(p.TLS.Extensions) > 0 {
			return nil, fmt.Errorf("derived profile %q must not define tls", p.Name)
		}
		if len(p.HTTP2.Settings) > 0 || len(p.HTTP2.PseudoHeaderOrder) > 0 || p.HTTP2.HeaderPriority != nil || len(p.HTTP2.Priorities) > 0 {
			return nil, fmt.Errorf("derived profile %q must not define http2", p.Name)
		}

		out := base
		out.Name = p.Name
		out.Version = p.Version
		out.Client = base.Client

		exts := slices.Clone(base.TLS.Extensions)
		for _, drop := range p.DropExtensionTypes {
			before := len(exts)
			exts = slices.DeleteFunc(exts, func(e Extension) bool { return e.Type == drop })
			if len(exts) == before {
				return nil, fmt.Errorf("derived profile %q drops absent extension type %q", p.Name, drop)
			}
		}
		for _, repl := range p.ReplaceExtensions {
			replaced := false
			for i := range exts {
				if exts[i].Type == repl.Type {
					exts[i] = repl
					replaced = true
					break
				}
			}
			if !replaced {
				return nil, fmt.Errorf("derived profile %q replaces absent extension type %q", p.Name, repl.Type)
			}
		}
		exts = append(exts, p.AppendExtensions...)
		if len(p.ExtensionOrder) > 0 {
			reordered, err := reorderExtensions(exts, p.ExtensionOrder)
			if err != nil {
				return nil, fmt.Errorf("derived profile %q: %w", p.Name, err)
			}
			exts = reordered
		}
		out.TLS.Extensions = exts
		expanded = append(expanded, out)
	}
	return expanded, nil
}

func reorderExtensions(exts []Extension, order []string) ([]Extension, error) {
	if len(order) != len(exts) {
		return nil, fmt.Errorf("extension_order has %d entries, derived profile has %d extensions", len(order), len(exts))
	}
	used := make([]bool, len(exts))
	out := make([]Extension, 0, len(exts))
	for _, want := range order {
		found := false
		for i, e := range exts {
			if !used[i] && e.Type == want {
				out = append(out, e)
				used[i] = true
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("extension_order lists %q with no unused extension of that type", want)
		}
	}
	return out, nil
}
