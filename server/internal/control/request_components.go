package control

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type requestComponents struct {
	URL           *url.URL
	Headers       []HeaderPair
	BodyData      []byte
	BodyReceiptID string
	TimeoutMs     uint64
}

func validateRequestComponents(env RequestEnvelope, maxRequestBodyBytes, maxTimeoutMs uint64) (requestComponents, error) {
	err := validateMethod(env.Method)
	if err != nil {
		return requestComponents{}, err
	}

	parsedURL, err := validateURL(env.URL)
	if err != nil {
		return requestComponents{}, err
	}

	headers, err := validateHeaders(env.Headers)
	if err != nil {
		return requestComponents{}, err
	}

	bodyData, bodyReceiptID, err := validateBody(env.Body, maxRequestBodyBytes)
	if err != nil {
		return requestComponents{}, err
	}

	if env.ResponseBodyMode != "" && env.ResponseBodyMode != BodyModeInlineBase64 && env.ResponseBodyMode != BodyModeReceipt {
		return requestComponents{}, &ValidationError{Code: InvalidRequest, Message: "response_body_mode must be inline_base64, receipt, or omitted"}
	}

	timeoutMs, err := validateTimeout(env.TimeoutMs, maxTimeoutMs)
	if err != nil {
		return requestComponents{}, err
	}

	return requestComponents{URL: parsedURL, Headers: headers, BodyData: bodyData, BodyReceiptID: bodyReceiptID, TimeoutMs: timeoutMs}, nil
}

func validateMethod(method string) error {
	if method == "" {
		return &ValidationError{Code: InvalidRequest, Message: "method is required"}
	}

	if method != strings.ToUpper(method) {
		return &ValidationError{Code: InvalidRequest, Message: "method must be uppercase"}
	}

	if method == "CONNECT" {
		return &ValidationError{Code: UnsupportedIngressMode, Message: "CONNECT method is not supported for REST requests"}
	}

	if !isKnownHTTPMethod(method) {
		return &ValidationError{Code: InvalidRequest, Message: "method is not a supported HTTP method"}
	}

	return nil
}

func isKnownHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

func validateURL(rawURL string) (*url.URL, error) {
	if rawURL == "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url is required"}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url is not a valid URL"}
	}

	if parsed.Scheme != urlSchemeHTTP && parsed.Scheme != urlSchemeHTTPS {
		return nil, &ValidationError{Code: InvalidRequest, Message: fmt.Sprintf("url scheme must be %s or %s", urlSchemeHTTP, urlSchemeHTTPS)}
	}

	if parsed.Fragment != "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url fragments are rejected"}
	}

	if parsed.User != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url userinfo is rejected"}
	}

	if parsed.Host == "" {
		return nil, &ValidationError{Code: InvalidRequest, Message: "url host is empty"}
	}

	if strings.Contains(parsed.Host, "%") {
		return nil, &ValidationError{Code: InvalidRequest, Message: "IPv6 zone identifiers are rejected"}
	}

	err = normalizeParsedURLHost(parsed)
	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func normalizeParsedURLHost(parsed *url.URL) error {
	host, err := normalizeHostname(parsed.Hostname())
	if err != nil {
		return &ValidationError{Code: InvalidRequest, Message: "url host is not a valid hostname"}
	}

	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else {
		parsed.Host = host
	}

	return nil
}

func normalizeHostname(host string) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", &ValidationError{Code: InvalidRequest, Message: "url host is empty"}
	}

	return config.NormalizeHostPattern(host)
}
