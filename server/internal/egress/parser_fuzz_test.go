package egress

import (
	"testing"
)

func FuzzDestinationParsers(f *testing.F) {
	f.Add("https://example.com", []byte("127.0.0.0/8"))
	f.Add("http://[::1]:8080/path", []byte("::1/128"))
	f.Fuzz(func(t *testing.T, rawURL string, rawPrefix []byte) {
		if len(rawURL)+len(rawPrefix) > 1<<20 {
			t.Skip()
		}
		_, _ = parseRequestURL(rawURL)
		_, _ = parsePrefixes([]string{string(rawPrefix)})
	})
}
