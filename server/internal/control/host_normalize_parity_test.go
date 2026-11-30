package control

import (
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestRequestNormalizationMatchesCanonicalHostNormalizer(t *testing.T) {
	for _, raw := range []string{
		"example.com",
		"EXAMPLE.com",
		"example.com.",
		"  example.com  ",
		"1.2.3.4",
		"::1",
		"bücher.de",
		"xn--bcher-kva.de",
		"example.com..",
		"a.b.c.d.example.com",
		"CNAME.example.com.",
	} {
		normalized, _ := config.NormalizeHostPattern(raw)
		got, err := normalizeHostname(raw)
		if err != nil && normalized == "" {
			t.Fatalf("request path re-reported a rejection for %q instead of the canonical identity", raw)
		}
		if normalized != got {
			t.Fatalf("request path normalized %q to %q but canonical normalizer uses %q", raw, got, normalized)
		}
	}
}
