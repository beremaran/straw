// Package fingerprint defines the public names and revision of Straw's
// built-in outbound fingerprint catalogue.
package fingerprint

import (
	"slices"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

// ContractRevision pins the upstream catalogue whose wire data Straw adapts.
const ContractRevision = "tls-client-v1.15.1-http1-http2"

var names = func() []string {
	names := make([]string, 0, len(profilecatalog.MappedTLSClients))
	for name := range profilecatalog.MappedTLSClients {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}()

// Names returns the exact, sorted public catalogue without exposing mutable
// package state.
func Names() []string {
	return slices.Clone(names)
}

// Contains reports whether name is an exact public catalogue entry.
func Contains(name string) bool {
	_, ok := slices.BinarySearch(names, name)

	return ok
}
