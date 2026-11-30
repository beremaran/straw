package egress

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestHTTPBodyRefResolverDownloadsAndVerifies(t *testing.T) {
	t.Parallel()

	body := []byte("request body")
	sum := sha256.Sum256(body)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)

	got, failure := (HTTPBodyRefResolver{}).DownloadBodyRef(context.Background(), bodyRefFrame(server.URL, uint64(len(body)), hex.EncodeToString(sum[:]), 0))
	if failure != nil {
		t.Fatalf("DownloadBodyRef() failure = %#v", failure)
	}
	if string(got) != string(body) {
		t.Fatalf("body = %q, want %q", got, body)
	}
}

func TestHTTPBodyRefResolverRejectsBodyWhenExpectedSizeIsZero(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("request body"))
	}))
	t.Cleanup(server.Close)

	body, failure := (HTTPBodyRefResolver{}).DownloadBodyRef(context.Background(), bodyRefFrame(server.URL, 0, "", 0))
	if failure == nil {
		t.Fatalf("DownloadBodyRef() body = %q, failure = nil, want size mismatch", body)
	}
	if got := failure.GetFact(); got != bodyRefSizeMismatchFact {
		t.Fatalf("fact = %q, want %q", got, bodyRefSizeMismatchFact)
	}
}

func TestHTTPBodyRefResolverAcceptsEmptyBodyWhenExpectedSizeIsZero(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(server.Close)

	body, failure := (HTTPBodyRefResolver{}).DownloadBodyRef(context.Background(), bodyRefFrame(server.URL, 0, "", 0))
	if failure != nil {
		t.Fatalf("DownloadBodyRef() failure = %#v", failure)
	}
	if len(body) != 0 {
		t.Fatalf("body length = %d, want 0", len(body))
	}
}

func TestHTTPBodyRefResolverDefaultClientHasTimeout(t *testing.T) {
	t.Parallel()

	if timeout := (HTTPBodyRefResolver{}).client().Timeout; timeout <= 0 {
		t.Fatalf("default client timeout = %s, want a positive timeout", timeout)
	}
}

func TestHTTPBodyRefResolverMapsValidationFailures(t *testing.T) {
	t.Parallel()

	body := []byte("request body")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	missingServer := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(missingServer.Close)
	now := time.UnixMilli(2000)

	tests := map[string]struct {
		frame *strawpb.BodyRefFrame
		fact  string
	}{
		"unavailable": {
			frame: bodyRefFrame("", uint64(len(body)), "", 0),
			fact:  bodyRefUnavailableFact,
		},
		"unavailable object": {
			frame: bodyRefFrame(missingServer.URL, uint64(len(body)), "", 0),
			fact:  bodyRefUnavailableFact,
		},
		"expired": {
			frame: bodyRefFrame(server.URL, uint64(len(body)), "", 1000),
			fact:  bodyRefExpiredFact,
		},
		"size mismatch": {
			frame: bodyRefFrame(server.URL, uint64(len(body)+1), "", 0),
			fact:  bodyRefSizeMismatchFact,
		},
		"checksum mismatch": {
			frame: bodyRefFrame(server.URL, uint64(len(body)), "bad", 0),
			fact:  bodyRefChecksumMismatchFact,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, failure := (HTTPBodyRefResolver{Now: func() time.Time { return now }}).DownloadBodyRef(context.Background(), tc.frame)
			if failure == nil {
				t.Fatal("DownloadBodyRef() failure = nil")
			}
			if got := failure.GetFact(); got != tc.fact {
				t.Fatalf("fact = %q, want %q", got, tc.fact)
			}
		})
	}
}

func TestRequestBodyStateRejectsOutOfScopeBodyRef(t *testing.T) {
	t.Parallel()

	state := &requestBodyState{
		start:        &strawpb.RequestStart{},
		deploymentID: "ten_sdk",
		requestID:    "req_sdk",
		refs:         staticBodyRefResolver{},
	}
	ok := state.acceptBodyRef(context.Background(), &strawpb.BodyRefFrame{
		Ref: &strawpb.BodyRefFrame_S3{S3: &strawpb.S3BodyRef{
			ObjectKey: "deployment/other/request/req_sdk/request/body",
			SignedUrl: "https://body.example",
		}},
	})
	if ok {
		t.Fatal("acceptBodyRef() = true, want false")
	}
	if got := state.failure.GetFact(); got != "body_ref_scope_mismatch" {
		t.Fatalf("fact = %q, want body_ref_scope_mismatch", got)
	}
}

func bodyRefFrame(url string, size uint64, sha256Hex string, expiresUnixMs int64) *strawpb.BodyRefFrame {
	return &strawpb.BodyRefFrame{
		Ref: &strawpb.BodyRefFrame_S3{S3: &strawpb.S3BodyRef{
			ObjectKey:     "deployment/ten_sdk/request/req_sdk/request/body",
			SignedUrl:     url,
			ExpiresUnixMs: expiresUnixMs,
		}},
		ExpectedSizeBytes: size,
		Sha256Hex:         sha256Hex,
	}
}

type staticBodyRefResolver struct{}

func (staticBodyRefResolver) DownloadBodyRef(context.Context, *strawpb.BodyRefFrame) ([]byte, *strawpb.ErrorFrame) {
	return []byte("unused"), nil
}

// TestBodyReferenceFixtureVerifiesUploadedBody drives the live body-ref verification with the fixture: the
// receipt must match the bytes the fixture's valid stream uploads, and its expiry pins must bound the
// resolver's validity window.
func TestBodyReferenceFixtureVerifiesUploadedBody(t *testing.T) {
	var fixture struct {
		ValidStream   []json.RawMessage `json:"valid_stream"`
		BodyReference struct {
			ObjectKey         string `json:"object_key"`
			ExpectedSizeBytes uint64 `json:"expected_size_bytes"`
			Sha256Hex         string `json:"sha256_hex"`
			ExpiresUnixMs     int64  `json:"expires_unix_ms"`
			ExpiredAtUnixMs   int64  `json:"expired_at_unix_ms"`
		} `json:"body_reference"`
	}
	readStreamingFixture(t, &fixture)

	var body []byte
	for i, raw := range fixture.ValidStream {
		frame := &strawpb.StreamFrame{}
		if err := protojson.Unmarshal(raw, frame); err != nil {
			t.Fatalf("decode valid_stream frame %d: %v", i, err)
		}
		data := frame.GetData()
		if data == nil {
			continue
		}
		if data.GetOffset() != uint64(len(body)) {
			t.Fatalf("valid_stream data frame %d starts at offset %d after %d bytes", i, data.GetOffset(), len(body))
		}
		body = append(body, data.GetData()...)
	}
	if len(body) == 0 {
		t.Fatal("valid_stream carries no data frames")
	}

	ref := fixture.BodyReference
	if ref.ExpectedSizeBytes != uint64(len(body)) {
		t.Fatalf("body_reference expected_size_bytes = %d, valid stream uploads %d bytes", ref.ExpectedSizeBytes, len(body))
	}

	frame := &strawpb.BodyRefFrame{
		Ref: &strawpb.BodyRefFrame_S3{S3: &strawpb.S3BodyRef{
			ObjectKey:     ref.ObjectKey,
			SignedUrl:     "https://body.example.invalid/" + ref.ObjectKey,
			ExpiresUnixMs: ref.ExpiresUnixMs,
		}},
		ExpectedSizeBytes: ref.ExpectedSizeBytes,
		Sha256Hex:         ref.Sha256Hex,
	}

	if failure := verifyBodyRef(frame, body); failure != nil {
		t.Fatalf("verifyBodyRef() failure = %#v, want the fixture receipt to match the uploaded body", failure)
	}

	if failure := verifyBodyRef(&strawpb.BodyRefFrame{ExpectedSizeBytes: ref.ExpectedSizeBytes + 1, Sha256Hex: ref.Sha256Hex}, body); failure == nil || failure.GetFact() != bodyRefSizeMismatchFact {
		t.Fatalf("size-mismatch fact = %v, want %q", failure, bodyRefSizeMismatchFact)
	}
	if failure := verifyBodyRef(&strawpb.BodyRefFrame{ExpectedSizeBytes: uint64(len(body)), Sha256Hex: "0000000000000000000000000000000000000000000000000000000000000000"}, body); failure == nil || failure.GetFact() != bodyRefChecksumMismatchFact {
		t.Fatalf("checksum-mismatch fact = %v, want %q", failure, bodyRefChecksumMismatchFact)
	}

	resolver := HTTPBodyRefResolver{Now: func() time.Time { return time.UnixMilli(ref.ExpiresUnixMs - 1) }}
	if _, failure := resolver.validate(frame); failure != nil {
		t.Fatalf("receipt just before expires_unix_ms = %#v, want valid", failure)
	}
	resolver.Now = func() time.Time { return time.UnixMilli(ref.ExpiredAtUnixMs) }
	if _, failure := resolver.validate(frame); failure == nil || failure.GetFact() != bodyRefExpiredFact {
		t.Fatalf("receipt at expired_at_unix_ms = %#v, want %q", failure, bodyRefExpiredFact)
	}
}
