package straw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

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

func (c *Client) CompleteReceipt(ctx context.Context, receiptID string) (*Receipt, error) {
	var receipt Receipt

	err := c.doJSON(ctx, http.MethodPost, receiptsPath+"/"+url.PathEscape(receiptID)+"/complete", nil, "application/json", &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

func (c *Client) GetReceipt(ctx context.Context, receiptID string) (*Receipt, error) {
	var receipt Receipt

	err := c.doJSON(ctx, http.MethodGet, receiptsPath+"/"+url.PathEscape(receiptID), nil, "", &receipt)
	if err != nil {
		return nil, err
	}

	return &receipt, nil
}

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
