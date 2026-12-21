package receipt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func createUploading(t *testing.T, service *Service, body string) Record {
	t.Helper()
	sum := sha256.Sum256([]byte(body))
	record, err := service.Create(context.Background(), "default", CreateInput{Direction: DirectionRequest, SizeBytes: int64(len(body)), SHA256Hex: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func TestCompleteAcceptsOutOfOrderParts(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	record := createUploading(t, service, "hello world")
	for _, part := range []struct {
		number int
		body   string
	}{{2, "world"}, {1, "hello "}} {
		if _, err := service.PutPart(ctx, "default", record.ID, part.number, strings.NewReader(part.body), int64(len(part.body)), ""); err != nil {
			t.Fatalf("PutPart %d: %v", part.number, err)
		}
	}
	verified, err := service.Complete(ctx, "default", record.ID)
	if err != nil || verified.State != StateVerified {
		t.Fatalf("Complete = %#v, %v", verified, err)
	}
	q := assignmentQuery(t, service, record.ID, "req_1")
	r, _, err := service.OpenAssigned(ctx, record.ID, q.Get("deployment_id"), q.Get("request_id"), q.Get("expires"), q.Get("signature"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(r)
	_ = r.Close()
	if string(raw) != "hello world" {
		t.Fatalf("composed body = %q", raw)
	}
}

func TestDuplicatePartNumberReplacesPreviousPart(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	record := createUploading(t, service, "hello world")
	if _, err := service.PutPart(ctx, "default", record.ID, 1, strings.NewReader("corrupt"), 7, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PutPart(ctx, "default", record.ID, 1, strings.NewReader("hello "), 6, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PutPart(ctx, "default", record.ID, 2, strings.NewReader("world"), 5, ""); err != nil {
		t.Fatal(err)
	}
	completed, err := service.Complete(ctx, "default", record.ID)
	if err != nil || completed.State != StateVerified {
		t.Fatalf("Complete after replacing part = %#v, %v", completed, err)
	}
}

func TestPutPartWithBadChecksumDoesNotReplaceGoodPart(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	record := createUploading(t, service, "hello world")
	if _, err := service.PutPart(ctx, "default", record.ID, 1, strings.NewReader("hello "), 6, ""); err != nil {
		t.Fatal(err)
	}
	otherSum := sha256.Sum256([]byte("other"))
	wrong := hex.EncodeToString(otherSum[:])
	_, err := service.PutPart(ctx, "default", record.ID, 1, strings.NewReader("corrupt"), 7, wrong)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("PutPart with bad checksum: err = %v, want ErrInvalid", err)
	}
	if _, err := service.PutPart(ctx, "default", record.ID, 2, strings.NewReader("world"), 5, ""); err != nil {
		t.Fatal(err)
	}
	completed, err := service.Complete(ctx, "default", record.ID)
	if err != nil || completed.State != StateVerified {
		t.Fatalf("Complete after rejected duplicate = %#v, %v", completed, err)
	}
}

func TestCompleteRejectsNonContiguousParts(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		parts []struct {
			number int
			body   string
		}
		want error
	}{
		{"missing first part", []struct {
			number int
			body   string
		}{{2, "world"}}, ErrInvalid},
		{"gap in middle", []struct {
			number int
			body   string
		}{{1, "hello "}, {3, "world"}}, ErrInvalid},
		{"no parts", nil, ErrConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			now := time.Unix(1000, 0)
			service := newTestService(t, &now)
			ctx := context.Background()
			record := createUploading(t, service, "hello world")
			for _, part := range tc.parts {
				if _, err := service.PutPart(ctx, "default", record.ID, part.number, strings.NewReader(part.body), int64(len(part.body)), ""); err != nil {
					t.Fatalf("PutPart %d: %v", part.number, err)
				}
			}
			if _, err := service.Complete(ctx, "default", record.ID); !errors.Is(err, tc.want) {
				t.Fatalf("Complete = %v, want %v", err, tc.want)
			}
			status, err := service.Get(ctx, "default", record.ID)
			if err != nil || status.State != StateUploading {
				t.Fatalf("status after rejected Complete = %#v, %v", status, err)
			}
		})
	}
}

func TestPutPartRejectsVerifiedAndExpiredReceipts(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	verified := verifiedRecord(t, service, "hello ", "world")
	if _, err := service.PutPart(ctx, "default", verified.ID, 1, strings.NewReader("hello "), 6, ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("PutPart on verified: err = %v, want ErrConflict", err)
	}
	uploading := createUploading(t, service, "hello world")
	now = now.Add(2 * time.Hour)
	if _, err := service.PutPart(ctx, "default", uploading.ID, 1, strings.NewReader("hello "), 6, ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("PutPart on expired: err = %v, want ErrConflict", err)
	}
}
