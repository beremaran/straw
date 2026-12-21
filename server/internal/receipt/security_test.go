package receipt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func uploadParts(t *testing.T, service *Service, record Record, parts ...string) {
	t.Helper()
	ctx := context.Background()
	for i, part := range parts {
		_, err := service.PutPart(ctx, "default", record.ID, i+1, strings.NewReader(part), int64(len(part)), "")
		if err != nil {
			t.Fatalf("PutPart %d: %v", i+1, err)
		}
	}
}

func verifiedRecord(t *testing.T, service *Service, parts ...string) Record {
	t.Helper()
	ctx := context.Background()
	sum := sha256.Sum256([]byte(strings.Join(parts, "")))
	record, err := service.Create(ctx, "default", CreateInput{Direction: DirectionRequest, SizeBytes: int64(len(strings.Join(parts, ""))), SHA256Hex: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	uploadParts(t, service, record, parts...)
	verified, err := service.Complete(ctx, "default", record.ID)
	if err != nil || verified.State != StateVerified {
		t.Fatalf("Complete = %#v, %v", verified, err)
	}
	return verified
}

func assignmentQuery(t *testing.T, service *Service, id, requestID string) url.Values {
	t.Helper()
	ref, err := service.PrepareRequest(context.Background(), "default", id, requestID)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := url.Parse(ref.GetS3().GetSignedUrl())
	if err != nil {
		t.Fatal(err)
	}
	return signed.Query()
}

func TestOpenAssignedRejectsTamperedAndExpiredAssignments(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	record := verifiedRecord(t, service, "hello ", "world")
	q := assignmentQuery(t, service, record.ID, "req_1")

	flipped := "0" + q.Get("signature")[1:]
	if q.Get("signature")[0] == '0' {
		flipped = "1" + q.Get("signature")[1:]
	}
	extended, _ := strconv.ParseInt(q.Get("expires"), 10, 64)
	tamper := []struct {
		name string
		id   string
		dep  string
		req  string
		exp  string
		sig  string
	}{
		{"flipped signature", record.ID, "default", "req_1", q.Get("expires"), flipped},
		{"truncated signature", record.ID, "default", "req_1", q.Get("expires"), q.Get("signature")[:len(q.Get("signature"))-2]},
		{"empty signature", record.ID, "default", "req_1", q.Get("expires"), ""},
		{"garbage signature", record.ID, "default", "req_1", q.Get("expires"), strings.Repeat("a", 64)},
		{"wrong deployment", record.ID, "other", "req_1", q.Get("expires"), q.Get("signature")},
		{"wrong request", record.ID, "default", "req_other", q.Get("expires"), q.Get("signature")},
		{"extended expiry", record.ID, "default", "req_1", strconv.FormatInt(extended+60000, 10), q.Get("signature")},
		{"unknown receipt", "rcpt_" + strings.Repeat("0", 32), "default", "req_1", q.Get("expires"), q.Get("signature")},
	}
	for _, tc := range tamper {
		_, _, err := service.OpenAssigned(ctx, tc.id, tc.dep, tc.req, tc.exp, tc.sig)
		if !errors.Is(err, ErrUnauthorized) {
			t.Errorf("tampered %s: err = %v, want ErrUnauthorized", tc.name, err)
		}
	}

	futureExpires := strconv.FormatInt(now.Add(10*time.Minute).UnixMilli(), 10)
	values := url.Values{"deployment_id": {"default"}, "request_id": {"req_1"}, "expires": {futureExpires}}
	_, _, err := service.OpenAssigned(ctx, record.ID, "default", "req_1", futureExpires, service.signature(record.ID, values))
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("valid HMAC for unassigned expiry: err = %v, want ErrUnauthorized", err)
	}

	for _, expires := range []string{
		strconv.FormatInt(now.Add(-time.Minute).UnixMilli(), 10),
		strconv.FormatInt(now.UnixMilli(), 10),
	} {
		values := url.Values{"deployment_id": {"default"}, "request_id": {"req_1"}, "expires": {expires}}
		if _, err := validateAssignmentSignature(service, record.ID, "default", "req_1", expires, service.signature(record.ID, values)); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("valid HMAC with expires %s: err = %v, want ErrUnauthorized", expires, err)
		}
	}

	now = now.Add(2 * time.Minute)
	_, _, err = service.OpenAssigned(ctx, record.ID, "default", "req_1", q.Get("expires"), q.Get("signature"))
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expired assignment: err = %v, want ErrUnauthorized", err)
	}
}
