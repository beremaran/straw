package straw

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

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
