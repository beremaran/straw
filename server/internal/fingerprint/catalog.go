package fingerprint

import (
	"slices"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

const ContractRevision = "tls-client-v1.15.1-http1-http2"

var names = func() []string {
	names := make([]string, 0, len(profilecatalog.MappedTLSClients))
	for name := range profilecatalog.MappedTLSClients {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}()

func Names() []string {
	return slices.Clone(names)
}

func Contains(name string) bool {
	_, ok := slices.BinarySearch(names, name)

	return ok
}
