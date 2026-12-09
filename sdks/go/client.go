package straw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	requestsPath = "/api/v1/requests"
	receiptsPath = "/api/v1/receipts"
)

type Client struct {
	baseURL          string
	apiKey           string
	httpClient       *http.Client
	callerHTTPClient bool
}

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

type Option func(*Client)

func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		client.httpClient = httpClient
		client.callerHTTPClient = httpClient != nil
	}
}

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
