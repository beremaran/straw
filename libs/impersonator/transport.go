package straw_impersonator

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"straw-impersonator/curl"
	"strings"
	"unsafe"
)

// Transport implements http.RoundTripper using libcurl-impersonate.
type Transport struct {
	impersonate    string
	defaultHeaders bool
	sslVerifyPeer  bool
	sslVerifyHost  bool
	proxy          string
}

// NewTransport creates a new Transport instance with default configuration.
func NewTransport(impersonate string) *Transport {
	return &Transport{
		impersonate:    impersonate,
		defaultHeaders: true,
		sslVerifyPeer:  true,
		sslVerifyHost:  true,
	}
}

// SetProxy sets the proxy for the transport (e.g. "http://user:pass@host:port").
func (t *Transport) SetProxy(proxy string) {
	t.proxy = proxy
}

// RoundTrip executes a single HTTP transaction, returning a Response for the given Request.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	easy := curl.NewEasy()
	if easy == nil {
		return nil, fmt.Errorf("failed to create curl easy handle")
	}
	defer easy.Cleanup()

	// Apply impersonation
	if t.impersonate != "" {
		if err := easy.Impersonate(t.impersonate, t.defaultHeaders); err != nil {
			return nil, err
		}
	}

	// Set URL
	if err := easy.SetoptString(curl.CurlOpt_URL, req.URL.String()); err != nil {
		return nil, err
	}

	// Method
	method := req.Method
	if method == "" {
		method = "GET"
	}
	if err := easy.SetoptString(curl.CurlOpt_CUSTOMREQUEST, method); err != nil {
		return nil, err
	}

	// SSL verification
	verifyPeer := 1
	if !t.sslVerifyPeer {
		verifyPeer = 0
	}
	easy.SetoptLong(curl.CurlOpt_SSL_VERIFYPEER, verifyPeer)

	verifyHost := 2
	if !t.sslVerifyHost {
		verifyHost = 0
	}
	easy.SetoptLong(curl.CurlOpt_SSL_VERIFYHOST, verifyHost)

	// Proxy
	if t.proxy != "" {
		easy.SetoptString(curl.CurlOpt_PROXY, t.proxy)
	}

	// Request Headers
	slist := curl.NewSlist()
	defer slist.Free()

	hasHostHeader := false
	for key, values := range req.Header {
		if strings.EqualFold(key, "Host") {
			hasHostHeader = true
		}
		for _, val := range values {
			slist.Append(fmt.Sprintf("%s: %s", key, val))
		}
	}

	if req.Host != "" && !hasHostHeader {
		slist.Append(fmt.Sprintf("Host: %s", req.Host))
	}

	if err := easy.SetoptPointer(curl.CurlOpt_HTTPHEADER, slist.Ptr()); err != nil {
		return nil, err
	}

	// Request Body
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body.Close()
		if len(bodyBytes) > 0 {
			if err := easy.SetoptPointer(curl.CurlOpt_POSTFIELDS, unsafe.Pointer(&bodyBytes[0])); err != nil {
				return nil, err
			}
			if err := easy.SetoptLong(curl.CurlOpt_POSTFIELDSIZE, len(bodyBytes)); err != nil {
				return nil, err
			}
		}
	}

	// Perform
	if err := easy.Perform(); err != nil {
		return nil, err
	}

	// Get response code
	statusCode, err := easy.GetinfoLong(curl.CurlInfo_RESPONSE_CODE)
	if err != nil {
		return nil, err
	}

	// Read response headers
	respHeaders, err := parseResponseHeaders(easy.HeaderBuf.Bytes())
	if err != nil {
		return nil, err
	}

	// Build http.Response
	resp := &http.Response{
		Status:        fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		StatusCode:    statusCode,
		Proto:         "HTTP/2.0",
		ProtoMajor:    2,
		ProtoMinor:    0,
		Header:        respHeaders,
		Body:          io.NopCloser(bytes.NewReader(easy.Buf.Bytes())),
		ContentLength: int64(easy.Buf.Len()),
		Request:       req,
	}

	return resp, nil
}

func parseResponseHeaders(headerBytes []byte) (http.Header, error) {
	header := make(http.Header)
	lines := strings.Split(string(headerBytes), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "HTTP/") {
			header = make(http.Header)
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		header.Add(key, val)
	}
	return header, nil
}
