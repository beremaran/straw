package netpolicy

import (
	"strings"

	"golang.org/x/net/http/httpguts"
)

type HeaderPolicy uint8

const (
	HeaderProxyRequest HeaderPolicy = 1 << iota
	HeaderRawResponse
	HeaderInjection
)

const (
	hostHeader               = "host"
	strawControlHeaderPrefix = "x-straw-"
)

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

func ConnectionHeaderNames(values []string) map[string]struct{} {
	connectionHeaders := make(map[string]struct{})

	for _, value := range values {
		for name := range strings.SplitSeq(value, ",") {
			connectionHeaders[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
		}
	}

	return connectionHeaders
}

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
