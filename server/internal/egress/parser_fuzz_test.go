package egress

import (
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/netpolicy"
)

func FuzzDestinationParsers(f *testing.F) {
	f.Add("https://example.com", []byte("127.0.0.0/8"))
	f.Add("http://[::1]:8080/path", []byte("::1/128"))
	f.Add("http://.", []byte{})
	f.Fuzz(func(t *testing.T, rawURL string, rawPrefix []byte) {
		if len(rawURL)+len(rawPrefix) > 1<<20 {
			t.Skip()
		}
		_, _ = parseRequestURL(rawURL)
		_, _ = netpolicy.ParsePrefixes([]string{string(rawPrefix)})

		destination, destinationErr := parseTarget(&strawpb.RequestStart{Url: rawURL})
		if destinationErr == nil && (destination.host == "" || destination.port == 0 || destination.port > 65535) {
			t.Fatalf("accepted destination is invalid: %q, got %#v", rawURL, destination)
		}
	})
}
