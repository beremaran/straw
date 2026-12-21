package control

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/beremaran/straw/server/internal/natsx"
	"github.com/beremaran/straw/server/internal/objectstore"
	"github.com/beremaran/straw/server/internal/receipt"
	"github.com/beremaran/straw/server/internal/testutil"
)

func TestStackE2EReceiptRequestThroughRealEgressWorker(t *testing.T) {
	t.Parallel()

	var receivedBody []byte
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedBody, _ = io.ReadAll(r.Body)
		_, _ = fmt.Fprint(w, "echo:"+string(receivedBody))
	}))
	defer destination.Close()
	destinationURL, err := url.Parse(destination.URL)
	if err != nil {
		t.Fatal(err)
	}
	target := "http://e2e.test:" + destinationURL.Port() + "/submit"

	natsServer := testutil.NewFakeNATSServer(t, 1<<20)
	conn, err := natsx.Connect(natsx.ConnectOptions{
		Servers:           []string{natsServer.URL()},
		ReconnectAttempts: 10,
		ReconnectWait:     25 * time.Millisecond,
		PingInterval:      100 * time.Millisecond,
		MaxPingFailures:   1,
	})
	if err != nil {
		t.Fatalf("connect fake NATS: %v", err)
	}
	defer conn.Close()

	var inner http.Handler
	controlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if inner == nil {
			http.Error(w, "control not ready", http.StatusServiceUnavailable)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	defer controlServer.Close()

	service, err := receipt.New(objectstore.Local{Root: t.TempDir()}, receipt.Config{
		DownloadBaseURL: controlServer.URL, SigningKey: []byte("01234567890123456789012345678901"),
		MaxObjectBytes: 1024, MaxPartBytes: 1024, Retention: time.Hour, AssignmentTTL: time.Minute,
	})
	if err != nil {
		t.Fatalf("new receipt service: %v", err)
	}
	auth := mustDeploymentAuthenticator(t, "secret")
	dispatcher := testDispatcher(t, RequestDispatcherOptions{
		ConfigCache:                NewConfigCache(e2ESnapshot("e2e-pool")),
		Workers:                    testRoutingCandidates{"e2e-pool": {e2ECandidate(t, "e2e-pool", "e2e-worker", IngressTypeREST)}},
		NATS:                       conn,
		MaxInlineResponseBodyBytes: 1024,
		MaxTimeoutMs:               5000,
		Receipts:                   service,
	})
	mux := http.NewServeMux()
	receiptHandler, err := NewReceiptHandler(service, auth)
	if err != nil {
		t.Fatal(err)
	}
	receiptHandler.Register(mux)
	requestHandler, err := NewRequestHandler(1024, 5000, auth, dispatcher, dispatcher.opts.ConfigCache, service)
	if err != nil {
		t.Fatal(err)
	}
	mux.Handle("/api/v1/requests", requestHandler)
	inner = mux

	startE2EWorker(t, conn, "e2e-worker")

	client := &http.Client{Timeout: 10 * time.Second}
	doJSON := func(method, path string, body []byte) (int, []byte) {
		req, err := http.NewRequestWithContext(context.Background(), method, controlServer.URL+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer secret")
		if len(body) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, data
	}

	payload := []byte("receipt-e2e-body")
	sum := sha256.Sum256(payload)
	createBody, err := json.Marshal(struct {
		Direction string `json:"direction"`
		SizeBytes int    `json:"size_bytes"`
		SHA256Hex string `json:"sha256_hex"`
	}{Direction: "request", SizeBytes: len(payload), SHA256Hex: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	code, data := doJSON(http.MethodPost, "/api/v1/receipts", createBody)
	if code != http.StatusCreated {
		t.Fatalf("create receipt status = %d, want 201 (body %s)", code, data)
	}
	var created struct {
		ReceiptID string `json:"receipt_id"`
	}
	if err := json.Unmarshal(data, &created); err != nil || created.ReceiptID == "" {
		t.Fatalf("create receipt response = %s (err %v)", data, err)
	}
	code, data = doJSON(http.MethodPut, "/api/v1/receipts/"+created.ReceiptID+"/parts/1", payload)
	if code != http.StatusOK {
		t.Fatalf("upload receipt part status = %d, want 200 (body %s)", code, data)
	}
	code, data = doJSON(http.MethodPost, "/api/v1/receipts/"+created.ReceiptID+"/complete", nil)
	if code != http.StatusOK {
		t.Fatalf("complete receipt status = %d, want 200 (body %s)", code, data)
	}

	requestBody, err := json.Marshal(struct {
		Method string `json:"method"`
		URL    string `json:"url"`
		Body   struct {
			Mode      string `json:"mode"`
			ReceiptID string `json:"receipt_id"`
		} `json:"body"`
	}{Method: http.MethodPost, URL: target, Body: struct {
		Mode      string `json:"mode"`
		ReceiptID string `json:"receipt_id"`
	}{Mode: "receipt", ReceiptID: created.ReceiptID}})
	if err != nil {
		t.Fatal(err)
	}
	code, data = doJSON(http.MethodPost, "/api/v1/requests", requestBody)
	if code != http.StatusOK {
		t.Fatalf("request status = %d, want 200 (body %s)", code, data)
	}
	var response struct {
		Status int `json:"status"`
		Body   struct {
			DataBase64 string `json:"data_base64"`
		} `json:"body"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatalf("decode request response: %v", err)
	}
	decoded, _ := base64.StdEncoding.DecodeString(response.Body.DataBase64)
	if response.Status != http.StatusOK || string(decoded) != "echo:"+string(payload) {
		t.Fatalf("response = %+v decoded = %q, want 200 echo:%s", response, decoded, payload)
	}
	if string(receivedBody) != string(payload) {
		t.Fatalf("destination received body = %q, want %q", receivedBody, payload)
	}
	code, data = doJSON(http.MethodGet, "/api/v1/receipts/"+created.ReceiptID, nil)
	var state struct {
		State string `json:"state"`
	}
	if code != http.StatusOK || json.Unmarshal(data, &state) != nil || state.State != "consumed" {
		t.Fatalf("receipt state after request = %d %s, want 200 consumed", code, data)
	}
}
