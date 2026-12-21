package objectstore

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func FuzzS3Sign(f *testing.F) {
	f.Add("secret", "photos/puppy.jpg", "us-east-1", "GET", int64(1381257600), "")
	f.Add("wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", "a b/c?d", "eu-west-1", "PUT", int64(1381257600), "hello world")
	f.Add("s", "receipts/x", "", "DELETE", int64(0), "prefix/value")
	f.Add("ünïcode-secret", "clé/日本語", "ap-southeast-2", "PUT", int64(4102444800), "ünïcode")
	f.Fuzz(func(t *testing.T, secret, key, region, method string, unixSeconds int64, metaValue string) {
		if secret == "" || key == "" || unixSeconds < 0 || unixSeconds > 4102444800 || strings.ContainsAny(region, "/ \t\n") {
			return
		}
		now := time.Unix(unixSeconds, 0).UTC()
		store := S3{Endpoint: "https://s3.example.com", Bucket: "bucket", Region: region, AccessKey: "access", SecretKey: secret, Now: func() time.Time { return now }}
		query := url.Values{}
		if metaValue != "" {
			query.Set("prefix", metaValue)
		}
		req, err := store.request(context.Background(), method, key, query, nil)
		if err != nil {
			return
		}
		if metaValue != "" {
			req.Header.Set("x-amz-meta-tag", metaValue)
			store.sign(req, now)
		}
		if !strings.Contains(req.Header.Get("Authorization"), "Signature=") {
			t.Fatalf("no signature for %s %s", method, key)
		}
		if err := verifySigV4Signature(req, secret); err != nil {
			t.Fatalf("verify %s %q: %v", method, key, err)
		}
		if err := verifySigV4Signature(req, secret+"x"); err == nil {
			t.Fatalf("verifier accepted the wrong secret for %s %q", method, key)
		}
	})
}

func TestS3SignRejectsUnusableConfiguration(t *testing.T) {
	t.Parallel()
	store := S3{Endpoint: "https://s3.example.com", Bucket: "bucket", AccessKey: "access"}
	if _, err := store.request(context.Background(), http.MethodGet, "k", nil, nil); err == nil {
		t.Fatal("request without a secret key was built")
	}
	if _, err := (S3{}).request(context.Background(), http.MethodGet, "k", nil, nil); err == nil {
		t.Fatal("empty request was built")
	}
}
