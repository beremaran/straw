package straw

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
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
