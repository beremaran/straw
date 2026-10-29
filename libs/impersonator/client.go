package straw_impersonator

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// Client wraps http.Client to provide a high-level requests-like interface.
type Client struct {
	HTTPClient *http.Client
	Transport  *Transport
}

// ClientOption defines configuration options for Client.
type ClientOption func(*Client)

// WithImpersonate sets the browser/client signature to impersonate.
func WithImpersonate(target string) ClientOption {
	return func(c *Client) {
		c.Transport.impersonate = target
	}
}

// WithProxy configures the proxy (e.g., "socks5://127.0.0.1:1080").
func WithProxy(proxy string) ClientOption {
	return func(c *Client) {
		c.Transport.proxy = proxy
	}
}

// WithTimeout sets the request timeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.HTTPClient.Timeout = timeout
	}
}

// WithSkipVerify disables SSL verification.
func WithSkipVerify() ClientOption {
	return func(c *Client) {
		c.Transport.sslVerifyPeer = false
		c.Transport.sslVerifyHost = false
	}
}

// NewClient creates a new Client with options.
func NewClient(opts ...ClientOption) *Client {
	transport := NewTransport("chrome120") // default impersonation
	jar, _ := cookiejar.New(nil)

	c := &Client{
		Transport: transport,
		HTTPClient: &http.Client{
			Transport: transport,
			Jar:       jar,
		},
	}

	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Get performs a GET request.
func (c *Client) Get(urlStr string, headers ...http.Header) (*Response, error) {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return nil, err
	}
	if len(headers) > 0 {
		req.Header = headers[0]
	}
	return c.Do(req)
}

// Post performs a POST request.
func (c *Client) Post(urlStr string, contentType string, body io.Reader, headers ...http.Header) (*Response, error) {
	req, err := http.NewRequest("POST", urlStr, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if len(headers) > 0 {
		for k, vv := range headers[0] {
			for _, v := range vv {
				req.Header.Add(k, v)
			}
		}
	}
	return c.Do(req)
}

// Do executes a custom http.Request and returns a response.
func (c *Client) Do(req *http.Request) (*Response, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var cookies []*http.Cookie
	if c.HTTPClient.Jar != nil && req.URL != nil {
		cookies = c.HTTPClient.Jar.Cookies(req.URL)
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
		Cookies:    cookies,
	}, nil
}

// Package-level helpers matching Python's curl_cffi.requests functions

// Get performs a GET request using a one-off client.
func Get(urlStr string, opts ...ClientOption) (*Response, error) {
	c := NewClient(opts...)
	return c.Get(urlStr)
}

// Post performs a POST request using a one-off client.
func Post(urlStr string, contentType string, body io.Reader, opts ...ClientOption) (*Response, error) {
	c := NewClient(opts...)
	return c.Post(urlStr, contentType, body)
}
