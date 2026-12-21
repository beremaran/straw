package objectstore

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestS3ServerVerifiesEverySignedRequest(t *testing.T) {
	t.Parallel()
	var stored string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := verifySigV4Signature(r, "secret"); err != nil {
			t.Errorf("verify %s %s: %v", r.Method, r.URL.Path, err)
		}
		switch r.Method {
		case http.MethodPut:
			raw, _ := io.ReadAll(r.Body)
			stored = string(raw)
			if r.Header.Get("x-amz-meta-tag") != "hello world" || r.Header.Get("x-amz-server-side-encryption") != "AES256" || r.Header.Get("x-amz-server-side-encryption-aws-kms-key-id") != "kms-1" {
				t.Errorf("Put headers = %v", r.Header)
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			if r.URL.Query().Get("list-type") == "2" {
				_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>receipts/x</Key><Size>5</Size><LastModified>2026-01-01T00:00:00Z</LastModified></Contents></ListBucketResult>`)
				return
			}
			_, _ = io.WriteString(w, stored)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()
	store := S3{Endpoint: server.URL, Bucket: "bucket", Region: "eu-west-1", AccessKey: "access", SecretKey: "secret", ServerSideEncryption: "AES256", KMSKeyID: "kms-1", Now: func() time.Time { return time.Unix(1700000000, 0).UTC() }}
	ctx := context.Background()
	if err := store.Put(ctx, "receipts/x", strings.NewReader("hello"), 5, map[string]string{"tag": "hello world"}); err != nil {
		t.Fatal(err)
	}
	r, _, err := store.Open(ctx, "receipts/x")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(r)
	_ = r.Close()
	if string(raw) != "hello" {
		t.Fatalf("body=%q", raw)
	}
	objects, err := store.List(ctx, "receipts/")
	if err != nil || len(objects) != 1 || objects[0].Key != "receipts/x" {
		t.Fatalf("List = %#v, %v", objects, err)
	}
	if err := store.Delete(ctx, "receipts/x"); err != nil {
		t.Fatal(err)
	}
}

func TestS3PutSignsWithTheDateHeaderItSends(t *testing.T) {
	t.Parallel()
	base := time.Unix(1700000000, 0).UTC()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := verifySigV4Signature(r, "secret"); err != nil {
			t.Errorf("verify %s %s: %v", r.Method, r.URL.Path, err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	calls := 0
	store := S3{Endpoint: server.URL, Bucket: "bucket", Region: "us-east-1", AccessKey: "access", SecretKey: "secret", Now: func() time.Time {
		calls++
		return base.Add(time.Duration(calls) * time.Hour)
	}}
	if err := store.Put(context.Background(), "receipts/x", strings.NewReader("hello"), 5, map[string]string{"tag": "v"}); err != nil {
		t.Fatal(err)
	}
	if calls < 1 {
		t.Fatal("Now was never called")
	}
}
