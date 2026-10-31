package control

import (
	"strings"

	"golang.org/x/net/http/httpguts"
)

type headerPolicy uint8

const (
	headerPolicyProxyRequest headerPolicy = 1 << iota
	headerPolicyRawResponse
	headerPolicyInjection
)

var deniedHeaderPolicies = map[string]headerPolicy{
	headerNameContentLength:              headerPolicyProxyRequest | headerPolicyRawResponse | headerPolicyInjection,
	headerNameTransferEncoding:           headerPolicyProxyRequest | headerPolicyRawResponse | headerPolicyInjection,
	headerNameConnection:                 headerPolicyProxyRequest | headerPolicyRawResponse | headerPolicyInjection,
	headerNameProxyAuthorization:         headerPolicyProxyRequest | headerPolicyRawResponse | headerPolicyInjection,
	"keep-alive":                         headerPolicyProxyRequest | headerPolicyRawResponse,
	"proxy-authenticate":                 headerPolicyProxyRequest | headerPolicyRawResponse,
	"proxy-connection":                   headerPolicyProxyRequest | headerPolicyRawResponse,
	"te":                                 headerPolicyProxyRequest | headerPolicyRawResponse,
	"trailer":                            headerPolicyProxyRequest | headerPolicyRawResponse,
	"upgrade":                            headerPolicyProxyRequest | headerPolicyRawResponse,
	strings.ToLower(headerCanonicalHost): headerPolicyInjection,
}

func headerAllowed(name string, policy headerPolicy, connectionHeaders map[string]struct{}) bool {
	if !httpguts.ValidHeaderFieldName(name) {
		return false
	}

	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, strawControlHeaderPrefix) || deniedHeaderPolicies[lower]&policy != 0 {
		return false
	}

	if policy == headerPolicyProxyRequest || policy == headerPolicyRawResponse {
		if _, ok := connectionHeaders[lower]; ok {
			return false
		}
	}

	return true
}

func connectionHeaderNames(values []string) map[string]struct{} {
	connectionHeaders := make(map[string]struct{})

	for _, value := range values {
		for name := range strings.SplitSeq(value, ",") {
			connectionHeaders[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
		}
	}

	return connectionHeaders
}
