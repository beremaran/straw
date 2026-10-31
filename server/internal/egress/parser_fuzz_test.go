package egress

import (
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func FuzzDNSAndDestinationParsers(f *testing.F) {
	f.Add([]byte{}, "https://example.com")
	f.Add([]byte{0, 1, 2, 3}, "http://[::1]:8080/path")
	dnsResponse := dnsmessage.Message{
		Header: dnsmessage.Header{Response: true},
		Answers: []dnsmessage.Resource{{
			Header: dnsmessage.ResourceHeader{
				Name:  dnsmessage.MustNewName("alias.example."),
				Type:  dnsmessage.TypeCNAME,
				Class: dnsmessage.ClassINET,
			},
			Body: &dnsmessage.CNAMEResource{CNAME: dnsmessage.MustNewName("Target.Example.")},
		}},
	}
	dnsSeed, err := dnsResponse.Pack()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(dnsSeed, "https://example.com")
	f.Fuzz(func(t *testing.T, dns []byte, rawURL string) {
		if len(dns)+len(rawURL) > 1<<20 {
			t.Skip()
		}
		cnames, dnsErr := parseCNAMEAnswers(dns)
		if dnsErr == nil {
			for _, cname := range cnames {
				if cname != strings.ToLower(cname) || strings.HasSuffix(cname, ".") {
					t.Fatalf("accepted CNAME is not normalized: %q", cname)
				}
			}
		}
		destination, destinationErr := parseTarget(&strawpb.RequestStart{Url: rawURL})
		if destinationErr == nil && (destination.host == "" || destination.port == 0 || destination.port > 65535) {
			t.Fatalf("accepted destination is invalid: %q, got %#v", rawURL, destination)
		}
	})
}
