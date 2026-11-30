package netpolicy

import "testing"

func TestHeaderAllowedAppliesPerPathPolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		policy HeaderPolicy
		want   bool
	}{
		{"host is allowed on proxy requests", "Host", HeaderProxyRequest, true},
		{"host is allowed on raw responses", "Host", HeaderRawResponse, true},
		{"host is denied for injection regardless of case", "hOsT", HeaderInjection, false},
		{"hop-by-hop is denied on proxy requests", "Keep-Alive", HeaderProxyRequest, false},
		{"hop-by-hop is allowed for injection", "Keep-Alive", HeaderInjection, true},
		{"content-length is denied on every path", "CONTENT-LENGTH", HeaderProxyRequest, false},
		{"transfer-encoding is denied on raw responses", "Transfer-Encoding", HeaderRawResponse, false},
		{"connection is denied for injection", "connection", HeaderInjection, false},
		{"proxy-authorization is denied for injection", "Proxy-Authorization", HeaderInjection, false},
		{"straw control prefix is denied on every path", "X-Straw-Route-Tags", HeaderProxyRequest, false},
		{"straw control prefix is denied for injection", "x-straw-internal", HeaderInjection, false},
		{"ordinary header is allowed", "X-Keep", HeaderProxyRequest, true},
		{"invalid header name is denied", "X Bad", HeaderRawResponse, false},
		{"header name with CRLF is denied", "X-Injected\r\nX-Evil", HeaderInjection, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := HeaderAllowed(tt.header, tt.policy, nil); got != tt.want {
				t.Fatalf("HeaderAllowed(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}

func TestHeaderAllowedHonorsConnectionNominationsOnlyForTransportPaths(t *testing.T) {
	t.Parallel()

	nominated := ConnectionHeaderNames([]string{"x-HoP, Keep-Alive"})

	for _, policy := range []HeaderPolicy{HeaderProxyRequest, HeaderRawResponse} {
		if HeaderAllowed("X-Hop", policy, nominated) {
			t.Fatalf("policy %d allowed a header nominated by Connection", policy)
		}
	}

	if !HeaderAllowed("X-Keep", HeaderProxyRequest, nominated) {
		t.Fatal("HeaderAllowed(X-Keep) = false, want true for an unnominated header")
	}
}

func TestConnectionHeaderNamesNormalizesAcrossValues(t *testing.T) {
	t.Parallel()

	got := ConnectionHeaderNames([]string{"X-A, x-b", "  X-C  "})

	want := map[string]struct{}{"x-a": {}, "x-b": {}, "x-c": {}}
	if len(got) != len(want) {
		t.Fatalf("ConnectionHeaderNames() = %v, want %v", got, want)
	}

	for name := range want {
		if _, ok := got[name]; !ok {
			t.Fatalf("ConnectionHeaderNames() missing %q in %v", name, got)
		}
	}
}

func TestInboundHeaderAllowedRejectsCanonicalDenySet(t *testing.T) {
	t.Parallel()

	denied := []string{
		"Host",
		"Content-Length",
		"Transfer-Encoding",
		"Connection",
		"Proxy-Authorization",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Connection",
		"Te",
		"Trailer",
		"Upgrade",
		"x-straw-route",
		"X Bad",
	}

	allowed := []string{"X-Ordinary", "X-Other"}

	for _, name := range denied {
		if InboundHeaderAllowed(name) {
			t.Errorf("InboundHeaderAllowed(%q) = true, want false for a denied header", name)
		}
	}

	for _, name := range allowed {
		if !InboundHeaderAllowed(name) {
			t.Errorf("InboundHeaderAllowed(%q) = false, want true for an unnominated header", name)
		}
	}
}
