package straw

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	testTargetURL = "https://example.com"
	testPool      = "premium"
)

func TestRequestMarshalsRoutingHints(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(Request{Method: http.MethodGet, URL: testTargetURL, Routing: &RoutingHints{
		Tags: []string{testPool}, Country: "AU", Region: "ap-southeast-2", IPType: "residential", StickySessionID: "cart-123",
	}})
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]any
	err = json.Unmarshal(raw, &envelope)
	if err != nil {
		t.Fatal(err)
	}
	routing, ok := envelope["routing"].(map[string]any)
	if !ok || len(routing) != 5 || routing["country"] != "AU" || routing["region"] != "ap-southeast-2" || routing["ip_type"] != "residential" || routing["sticky_session_id"] != "cart-123" {
		t.Fatalf("routing = %#v", envelope["routing"])
	}
	if tags, ok := routing["tags"].([]any); !ok || len(tags) != 1 || tags[0] != testPool {
		t.Fatalf("routing.tags = %#v", routing["tags"])
	}
}

func TestRESTEnumsKeepWireValuesAndRejectUnknownResponses(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(Request{
		Method: http.MethodPost, URL: testTargetURL,
		Body: &RequestBody{Mode: BodyModeReceipt, ReceiptID: "rcpt_1"}, ResponseBodyMode: BodyModeReceipt,
	})
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]any
	err = json.Unmarshal(raw, &envelope)
	if err != nil {
		t.Fatal(err)
	}
	if envelope["response_body_mode"] != "receipt" || envelope["body"].(map[string]any)["mode"] != "receipt" {
		t.Fatalf("request JSON = %s", raw)
	}

	for _, raw := range []string{
		`{"mode":"archive"}`,
		`{"receipt_id":"rcpt_1","direction":"stream","state":"verified"}`,
		`{"receipt_id":"rcpt_1","direction":"request","state":"uploaded"}`,
	} {
		var body ResponseBody
		var receipt Receipt
		var target any = &body
		if strings.Contains(raw, "receipt_id") {
			target = &receipt
		}
		err = json.Unmarshal([]byte(raw), target)
		if err == nil {
			t.Fatalf("unknown REST enum decoded: %s", raw)
		}
	}

	_, err = json.Marshal(Request{Body: &RequestBody{Mode: BodyMode("archive")}})
	if err == nil {
		t.Fatal("unknown request body mode encoded")
	}
}

func TestRequestReplayableDefaultsAndExplicitFalse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		request     Request
		expected    bool
		shouldExist bool
	}{
		{name: "GET default", request: Request{Method: http.MethodGet}, expected: true, shouldExist: true},
		{name: "HEAD default", request: Request{Method: http.MethodHead}, expected: true, shouldExist: true},
		{name: "OPTIONS default", request: Request{Method: http.MethodOptions}, expected: true, shouldExist: true},
		{name: "POST default", request: Request{Method: http.MethodPost}},
		{name: "GET explicit false", request: Request{Method: http.MethodGet, Replayable: BoolPtr(false)}, expected: false, shouldExist: true},
		{name: "POST explicit true", request: Request{Method: http.MethodPost, Replayable: BoolPtr(true)}, expected: true, shouldExist: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			raw, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatal(err)
			}

			var envelope map[string]any
			err = json.Unmarshal(raw, &envelope)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := envelope["replayable"].(bool)
			if ok != tt.shouldExist || (ok && got != tt.expected) {
				t.Fatalf("replayable = %#v, want %v", envelope["replayable"], tt.expected)
			}
		})
	}
}

func TestClientDoSerializesExplicitReplayableFalse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var envelope map[string]any
		err := json.NewDecoder(r.Body).Decode(&envelope)
		if err != nil {
			t.Errorf("decode request: %v", err)

			return
		}
		if got, ok := envelope["replayable"].(bool); !ok || got {
			t.Errorf("replayable = %#v, want false", envelope["replayable"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"request_id":"req_explicit_false","status":200,"body":{"mode":"inline_base64","truncated":false},"timing":{}}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "").Do(context.Background(), Request{
		Method:     http.MethodGet,
		URL:        testTargetURL,
		Replayable: BoolPtr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientDoCanSerializeRequestConcurrently(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var envelope map[string]any
		err := json.NewDecoder(r.Body).Decode(&envelope)
		if err != nil {
			t.Errorf("decode request: %v", err)

			return
		}
		if got, ok := envelope["replayable"].(bool); !ok || !got {
			t.Errorf("replayable = %#v, want true", envelope["replayable"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"request_id":"req_concurrent","status":200,"body":{"mode":"inline_base64","truncated":false},"timing":{}}`))
	}))
	defer server.Close()

	request := Request{
		Method:  http.MethodGet,
		URL:     testTargetURL,
		Routing: &RoutingHints{Tags: []string{testPool}, Country: "AU"},
	}
	client := NewClient(server.URL, "")
	const calls = 32
	var wg sync.WaitGroup
	errs := make(chan error, calls)
	for range calls {
		wg.Go(func() {
			_, err := client.Do(context.Background(), request)
			if err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if request.Replayable != nil {
		t.Fatal("Do mutated the caller's request")
	}
}

func TestClientDo(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != requestsPath || r.Header.Get("Authorization") != "Bearer secret" {
			t.Fatalf("request = %s auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"request_id":"req_1","status":200,"body":{"mode":"inline_base64","truncated":false},"timing":{}}`))
	}))
	defer server.Close()

	response, err := NewClient(server.URL, "secret").Do(context.Background(), Request{Method: http.MethodGet, URL: testTargetURL})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if response.Status != http.StatusOK || response.RequestID != "req_1" {
		t.Fatalf("response = %+v", response)
	}
}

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

func TestClientDoParsesAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"category":"egress","code":"upstream_proxy_failure","message":"Upstream proxy rejected CONNECT","retryable":true,"request_id":"req_error","upstream_status":407,"details":{"fact":"upstream_proxy_authentication_failed"}}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "wrong").Do(context.Background(), Request{Method: http.MethodGet, URL: testTargetURL})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != http.StatusUnauthorized || apiErr.Response.Code != "upstream_proxy_failure" || apiErr.Response.RequestID != "req_error" || apiErr.Response.UpstreamStatus == nil || *apiErr.Response.UpstreamStatus != 407 || apiErr.Response.Details["fact"] != "upstream_proxy_authentication_failed" || apiErr.Error() != "Upstream proxy rejected CONNECT" {
		t.Fatalf("error = %#v", err)
	}
}

func TestClientWithTimeoutAppliesDeadline(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Sleep well past the client's 200ms deadline so no response can arrive
		// in time, then finish so server.Close() can return. A handler that
		// blocks on r.Context().Done() would hang server.Close(), because the
		// server does not cancel that context while idle.
		time.Sleep(time.Second)
		_, _ = w.Write([]byte("late"))
	}))
	defer server.Close()

	client := NewClient(server.URL, "", WithTimeout(200*time.Millisecond))

	start := time.Now()

	_, err := client.Do(context.Background(), Request{Method: http.MethodGet, URL: testTargetURL})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Do() error = nil, want timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Do() error = %v, want context deadline exceeded", err)
	}
	if elapsed > time.Second {
		t.Fatalf("Do() took %s, want to return near the 200ms deadline", elapsed)
	}
}

func TestClientWithHTTPClientTakesPrecedenceOverWithTimeout(t *testing.T) {
	t.Parallel()

	staticBody := []byte(`{"request_id":"req_static","status":200,"body":{"mode":"inline_base64","truncated":false},"timing":{}}`)

	tests := []struct {
		name string
		opts []Option
	}{
		{name: "timeout before client", opts: []Option{WithTimeout(time.Nanosecond), WithHTTPClient(&http.Client{Transport: staticRoundTripper{body: staticBody}})}},
		{name: "client before timeout", opts: []Option{WithHTTPClient(&http.Client{Transport: staticRoundTripper{body: staticBody}}), WithTimeout(time.Nanosecond)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			response, err := NewClient("http://127.0.0.1:1", "", tt.opts...).Do(context.Background(), Request{Method: http.MethodGet, URL: testTargetURL})
			if err != nil {
				t.Fatalf("Do() error = %v, want success from caller transport", err)
			}
			if response.RequestID != "req_static" {
				t.Fatalf("request_id = %q, want req_static", response.RequestID)
			}
		})
	}
}

type staticRoundTripper struct {
	body []byte
}

func (r staticRoundTripper) RoundTrip(_ *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode:    http.StatusOK,
		Status:        "200 OK",
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        http.Header{"Content-Type": []string{"application/json"}},
		Body:          io.NopCloser(bytes.NewReader(r.body)),
		ContentLength: int64(len(r.body)),
	}, nil
}
