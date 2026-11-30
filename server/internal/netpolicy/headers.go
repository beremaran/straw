package netpolicy

import (
	"strings"

	"golang.org/x/net/http/httpguts"
)

// HeaderPolicy names the path that classifies a header. Each path denies a different set of headers.
type HeaderPolicy uint8

// Header policies. Each one is a bit so a header can be denied on several paths at once.
const (
	HeaderProxyRequest HeaderPolicy = 1 << iota
	HeaderRawResponse
	HeaderInjection
)

const (
	hostHeader               = "host"
	strawControlHeaderPrefix = "x-straw-"
)

// deniedHeaders uses lowercase names. Host passes through proxy requests and raw responses; only injection denies it.
var deniedHeaders = map[string]HeaderPolicy{
	"content-length":      HeaderProxyRequest | HeaderRawResponse | HeaderInjection,
	"transfer-encoding":   HeaderProxyRequest | HeaderRawResponse | HeaderInjection,
	"connection":          HeaderProxyRequest | HeaderRawResponse | HeaderInjection,
	"proxy-authorization": HeaderProxyRequest | HeaderRawResponse | HeaderInjection,
	"keep-alive":          HeaderProxyRequest | HeaderRawResponse,
	"proxy-authenticate":  HeaderProxyRequest | HeaderRawResponse,
	"proxy-connection":    HeaderProxyRequest | HeaderRawResponse,
	"te":                  HeaderProxyRequest | HeaderRawResponse,
	"trailer":             HeaderProxyRequest | HeaderRawResponse,
	"upgrade":             HeaderProxyRequest | HeaderRawResponse,
	hostHeader:            HeaderInjection,
}

// HeaderAllowed reports whether a header may pass the policy. connectionHeaders holds the names nominated by a
// Connection header. Only proxy requests and raw responses honor them. Pass nil for injection.
func HeaderAllowed(name string, policy HeaderPolicy, connectionHeaders map[string]struct{}) bool {
	if !httpguts.ValidHeaderFieldName(name) {
		return false
	}

	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, strawControlHeaderPrefix) || deniedHeaders[lower]&policy != 0 {
		return false
	}

	if policy == HeaderProxyRequest || policy == HeaderRawResponse {
		if _, ok := connectionHeaders[lower]; ok {
			return false
		}
	}

	return true
}

// ConnectionHeaderNames collects the lowercase header names nominated by Connection header values.
func ConnectionHeaderNames(values []string) map[string]struct{} {
	connectionHeaders := make(map[string]struct{})

	for _, value := range values {
		for name := range strings.SplitSeq(value, ",") {
			connectionHeaders[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
		}
	}

	return connectionHeaders
}

// InboundHeaderAllowed reports whether a header may pass the inbound/wire boundary for a request.
// It is the single canonical deny-set consulted by the REST path and the proxy ingress, so both enforce the
// same policy: no transport-level, hop-by-hop, or straw-control headers may flow to the upstream.
//
// The denied set is the union of the proxy ingress and the injection contract: content-length, transfer-encoding,
// connection, proxy-authorization, keep-alive, proxy-authenticate, proxy-connection, te, trailer, upgrade,
// host (case-insensitive), and any x-straw-* prefix.
func InboundHeaderAllowed(name string) bool {
	if !httpguts.ValidHeaderFieldName(name) {
		return false
	}

	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, strawControlHeaderPrefix) {
		return false
	}

	switch lower {
	case hostHeader, "content-length", "transfer-encoding", "connection", "proxy-authorization",
		"keep-alive", "proxy-authenticate", "proxy-connection", "te", "trailer", "upgrade":
		return false
	}

	return true
}
