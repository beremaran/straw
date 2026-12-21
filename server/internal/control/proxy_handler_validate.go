package control

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
)

func (h *ProxyHandler) authenticate(r *http.Request) (Identity, error) {
	return h.authenticator.AuthenticateScoped(r.Header.Get("Proxy-Authorization"), ScopeDeployment)
}

func (h *ProxyHandler) validateHTTPProxyRequest(r *http.Request) (*ValidatedRequest, *ValidationError) {
	err := validateMethod(r.Method)
	if err != nil {
		return nil, asValidationError(err)
	}

	parsedURL, err := validateURL(r.URL.String())
	if err != nil {
		return nil, asValidationError(err)
	}

	headers, routing, err := proxyRequestHeadersAndRouting(r.Header)
	if err != nil {
		return nil, asValidationError(err)
	}

	body, bodyErr := readBoundedProxyBody(r.Body, h.maxRequestBodyBytes)
	if bodyErr != nil {
		return nil, bodyErr
	}

	return &ValidatedRequest{
		Method:          r.Method,
		URL:             parsedURL,
		Headers:         headers,
		BodyData:        body,
		BodySizeBytes:   int64(len(body)),
		Routing:         normalizedRoutingHints(routing),
		IngressType:     IngressTypeHTTPProxy,
		TimeoutMs:       0,
		Replayable:      false,
		CaptureDecision: defaultPayloadCaptureDecision,
	}, nil
}

func (h *ProxyHandler) validateConnectRequest(r *http.Request) (*ValidatedRequest, *ValidationError) {
	_, routing, err := proxyRequestHeadersAndRouting(r.Header)
	if err != nil {
		return nil, asValidationError(err)
	}

	authority := r.Host
	if authority == "" && r.URL != nil && r.URL.Host != "" {
		authority = r.URL.Host
	}

	host, portText, err := net.SplitHostPort(authority)
	if err != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "CONNECT target must be host:port"}
	}

	host, err = normalizeHostname(host)
	if err != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "CONNECT target host is not valid"}
	}

	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil || port == 0 {
		return nil, &ValidationError{Code: InvalidRequest, Message: "CONNECT target port must be between 1 and 65535"}
	}

	target := &url.URL{Scheme: IngressTypeConnect, Host: net.JoinHostPort(host, strconv.FormatUint(port, 10))}

	return &ValidatedRequest{
		Method:          http.MethodConnect,
		URL:             target,
		BodySizeBytes:   -1,
		Routing:         normalizedRoutingHints(routing),
		IngressType:     IngressTypeConnect,
		TimeoutMs:       0,
		Replayable:      false,
		CaptureDecision: defaultPayloadCaptureDecision,
	}, nil
}
