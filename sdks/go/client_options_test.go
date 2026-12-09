package straw

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientWithTimeoutAppliesDeadline(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
