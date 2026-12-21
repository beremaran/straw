package netpolicy_test

import (
	"net/netip"
	"reflect"
	"testing"

	"github.com/beremaran/straw/server/internal/netpolicy"
)

func TestParsePrefixesAllValid(t *testing.T) {
	got, err := netpolicy.ParsePrefixes([]string{"10.0.0.0/8", "::1/128", "192.168.0.0/16"})
	if err != nil {
		t.Fatalf("ParsePrefixes() error = %v, want nil", err)
	}

	want := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("::1/128"),
		netip.MustParsePrefix("192.168.0.0/16"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParsePrefixes() = %v, want %v", got, want)
	}
}

func TestParsePrefixesEmpty(t *testing.T) {
	got, err := netpolicy.ParsePrefixes(nil)
	if err != nil {
		t.Fatalf("ParsePrefixes(nil) error = %v, want nil", err)
	}
	if got == nil {
		t.Fatal("ParsePrefixes(nil) = nil, want empty non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("ParsePrefixes(nil) = %v, want empty slice", got)
	}
}

func TestParsePrefixesInvalidFirst(t *testing.T) {
	got, err := netpolicy.ParsePrefixes([]string{"not-a-prefix", "10.0.0.0/8", "192.168.0.0/16"})
	if err == nil {
		t.Fatal("ParsePrefixes() error = nil, want non-nil")
	}

	want := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.0.0/16"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParsePrefixes() = %v, want %v", got, want)
	}
}

func TestParsePrefixesInvalidLast(t *testing.T) {
	got, err := netpolicy.ParsePrefixes([]string{"10.0.0.0/8", "not-a-prefix"})
	if err == nil {
		t.Fatal("ParsePrefixes() error = nil, want non-nil")
	}

	want := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParsePrefixes() = %v, want %v", got, want)
	}
}

func TestContainsPrefix(t *testing.T) {
	prefixes := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.0.0/16"),
	}

	if !netpolicy.ContainsPrefix(prefixes, netip.MustParseAddr("10.1.2.3")) {
		t.Error("ContainsPrefix(hit) = false, want true")
	}
	if netpolicy.ContainsPrefix(prefixes, netip.MustParseAddr("172.16.0.1")) {
		t.Error("ContainsPrefix(miss) = true, want false")
	}
	if netpolicy.ContainsPrefix(nil, netip.MustParseAddr("10.1.2.3")) {
		t.Error("ContainsPrefix(empty) = true, want false")
	}
	if netpolicy.ContainsPrefix([]netip.Prefix{}, netip.MustParseAddr("10.1.2.3")) {
		t.Error("ContainsPrefix(empty slice) = true, want false")
	}
}

func TestMatchesAnySuffix(t *testing.T) {
	tests := []struct {
		host     string
		suffixes []string
		want     bool
	}{
		{host: "api.blocked.example", suffixes: []string{"other.example", "blocked.example"}, want: true},
		{host: "blocked.example", suffixes: []string{"blocked.example"}, want: true},
		{host: "notblocked.example", suffixes: []string{"blocked.example"}, want: false},
		{host: "example.com", suffixes: []string{}, want: false},
		{host: "example.com", suffixes: nil, want: false},
	}

	for _, test := range tests {
		if got := netpolicy.MatchesAnySuffix(test.host, test.suffixes); got != test.want {
			t.Errorf("MatchesAnySuffix(%q, %q) = %t, want %t", test.host, test.suffixes, got, test.want)
		}
	}
}
