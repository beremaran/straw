package straw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	requestsPath = "/api/v1/requests"
	receiptsPath = "/api/v1/receipts"
)

// Client submits requests to Straw's public API.
type Client struct {
	baseURL          string
	apiKey           string
	httpClient       *http.Client
	callerHTTPClient bool
}

// NewClient returns a minimal Straw API client.
func NewClient(baseURL, apiKey string, opts ...Option) *Client {
	client := &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: http.DefaultClient,
	}

	for _, opt := range opts {
		opt(client)
	}

	if client.httpClient == nil {
		client.httpClient = http.DefaultClient
	}

	return client
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the HTTP client used for API requests.
//
// A caller-supplied client takes precedence over WithTimeout: when this
// option is provided, the client is used as-is and its own timeout,
// transport, and dial behavior apply. WithTimeout only configures the
// internal *http.Client when no caller client is supplied.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		client.httpClient = httpClient
		client.callerHTTPClient = httpClient != nil
	}
}

// WithTimeout sets the overall deadline applied to every API request by the
// client's internal *http.Client. The deadline is applied to the full request,
// including TLS handshake, response headers, and body read.
//
// This option only takes effect when the caller has not provided an HTTP
// client through WithHTTPClient. When both options are supplied, the
// caller-supplied client is used unchanged and WithTimeout has no effect,
// regardless of the order the options are passed.
func WithTimeout(timeout time.Duration) Option {
	return func(client *Client) {
		if client.callerHTTPClient {
			return
		}

		internal := *http.DefaultClient
		internal.Timeout = timeout
		client.httpClient = &internal
	}
}

// Do submits a REST request and returns the Straw success envelope.
func (c *Client) Do(ctx context.Context, request Request) (*Response, error) {
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var response Response

	err = c.doJSON(ctx, http.MethodPost, requestsPath, bytes.NewReader(raw), "application/json", &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateReceipt creates or idempotently returns a durable upload receipt.
func (c *Client) CreateReceipt(ctx context.Context, input CreateReceiptInput) (*Receipt, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("marshal receipt: %w", err)
	}

	var receipt Receipt

	err = c.doJSON(ctx, http.MethodPost, receiptsPath, bytes.NewReader(raw), "application/json", &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

// UploadReceiptPart uploads or replaces one resumable, one-based part.
func (c *Client) UploadReceiptPart(ctx context.Context, receiptID string, part int, body io.Reader, size int64, checksum string) (*Receipt, error) {
	path := fmt.Sprintf("%s/%s/parts/%d", receiptsPath, url.PathEscape(receiptID), part)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("build receipt part request: %w", err)
	}

	req.ContentLength = size
	req.Header.Set("Content-Type", "application/octet-stream")

	if checksum != "" {
		req.Header.Set("X-Straw-Part-SHA256", checksum)
	}

	c.authorize(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload receipt part: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var receipt Receipt

	err = decodeAPIResponse(resp, &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

// CompleteReceipt verifies all uploaded parts and makes the receipt eligible.
func (c *Client) CompleteReceipt(ctx context.Context, receiptID string) (*Receipt, error) {
	var receipt Receipt

	err := c.doJSON(ctx, http.MethodPost, receiptsPath+"/"+url.PathEscape(receiptID)+"/complete", nil, "application/json", &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

// GetReceipt returns the current durable state.
func (c *Client) GetReceipt(ctx context.Context, receiptID string) (*Receipt, error) {
	var receipt Receipt

	err := c.doJSON(ctx, http.MethodGet, receiptsPath+"/"+url.PathEscape(receiptID), nil, "", &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

// DownloadReceipt opens an authorized stored response body. The caller closes it.
func (c *Client) DownloadReceipt(ctx context.Context, receiptID string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+receiptsPath+"/"+url.PathEscape(receiptID)+"/content", nil)
	if err != nil {
		return nil, fmt.Errorf("build receipt download request: %w", err)
	}

	c.authorize(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download receipt: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()

		return nil, decodeAPIResponse(resp, nil)
	}

	return resp.Body, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body io.Reader, contentType string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("build API request: %w", err)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	c.authorize(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send API request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return decodeAPIResponse(resp, out)
}

func (c *Client) authorize(req *http.Request) {
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
}

func decodeAPIResponse(resp *http.Response, out any) error {
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read API response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var apiErr ErrorResponse

		_ = json.Unmarshal(raw, &apiErr)

		return &APIError{HTTPStatus: resp.StatusCode, Response: apiErr}
	}

	if out == nil || len(raw) == 0 {
		return nil
	}

	err = json.Unmarshal(raw, out)
	if err != nil {
		return fmt.Errorf("decode API response: %w", err)
	}

	return nil
}
