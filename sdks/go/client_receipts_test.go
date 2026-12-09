package straw

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientReceiptLifecycleMethods(t *testing.T) {
	t.Parallel()
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("auth=%q", r.Header.Get("Authorization"))
		}
		if calls == 1 && (r.Method != http.MethodPost || r.URL.Path != receiptsPath) {
			t.Errorf("create request=%s %s", r.Method, r.URL.Path)
		}
		if calls == 2 && (r.Method != http.MethodPut || r.ContentLength != 4) {
			t.Errorf("part request=%s size=%d", r.Method, r.ContentLength)
		}
		_, _ = w.Write([]byte(`{"receipt_id":"rcpt_1","direction":"request","state":"uploading","size_bytes":4,"sha256_hex":"sum"}`))
	}))
	defer server.Close()
	client := NewClient(server.URL, "secret")
	receipt, err := client.CreateReceipt(context.Background(), CreateReceiptInput{Direction: "request", SizeBytes: 4, SHA256Hex: "sum"})
	if err != nil || receipt.ReceiptID != "rcpt_1" {
		t.Fatalf("CreateReceipt=%#v %v", receipt, err)
	}
	_, err = client.UploadReceiptPart(context.Background(), receipt.ReceiptID, 1, bytes.NewReader([]byte("body")), 4, "")
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientReceiptMethodsEscapeReceiptID(t *testing.T) {
	t.Parallel()

	receiptID := "rcpt/a?b#c%2F"
	escapedID := "rcpt%2Fa%3Fb%23c%252F"
	tests := []struct {
		name string
		path string
		call func(*Client) error
	}{
		{name: "upload", path: receiptsPath + "/" + escapedID + "/parts/1", call: func(client *Client) error {
			_, err := client.UploadReceiptPart(context.Background(), receiptID, 1, bytes.NewReader([]byte("body")), 4, "")

			return err
		}},
		{name: "complete", path: receiptsPath + "/" + escapedID + "/complete", call: func(client *Client) error {
			_, err := client.CompleteReceipt(context.Background(), receiptID)

			return err
		}},
		{name: "get", path: receiptsPath + "/" + escapedID, call: func(client *Client) error {
			_, err := client.GetReceipt(context.Background(), receiptID)

			return err
		}},
		{name: "download", path: receiptsPath + "/" + escapedID + "/content", call: func(client *Client) error {
			body, err := client.DownloadReceipt(context.Background(), receiptID)
			if err == nil {
				_ = body.Close()
			}

			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.EscapedPath() != tt.path {
					t.Errorf("request path = %q, want %q", r.URL.EscapedPath(), tt.path)
				}
				if r.Method == http.MethodGet && strings.HasSuffix(tt.path, "/content") {
					_, _ = w.Write([]byte("body"))

					return
				}
				_, _ = w.Write([]byte(`{"receipt_id":"rcpt_1","direction":"request","state":"uploading","size_bytes":4,"sha256_hex":"sum"}`))
			}))
			defer server.Close()

			err := tt.call(NewClient(server.URL, ""))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
