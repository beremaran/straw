package egress

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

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
