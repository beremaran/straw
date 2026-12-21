package objectstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

func verifySigV4Signature(req *http.Request, secret string) error {
	auth := req.Header.Get("Authorization")
	const prefix = "AWS4-HMAC-SHA256 Credential="
	if !strings.HasPrefix(auth, prefix) {
		return fmt.Errorf("Authorization %q missing SigV4 prefix", auth)
	}
	fields := strings.Split(auth[len(prefix):], ", ")
	if len(fields) != 3 {
		return fmt.Errorf("Authorization %q has %d fields, want 3", auth, len(fields))
	}
	credential := strings.Split(fields[0], "/")
	if len(credential) != 5 || credential[3] != "s3" || credential[4] != "aws4_request" {
		return fmt.Errorf("credential %q is not an S3 aws4_request scope", fields[0])
	}
	if !strings.HasPrefix(fields[1], "SignedHeaders=") || !strings.HasPrefix(fields[2], "Signature=") {
		return fmt.Errorf("Authorization fields %q malformed", fields)
	}
	names := strings.Split(strings.TrimPrefix(fields[1], "SignedHeaders="), ";")
	if !slices.IsSorted(names) {
		return fmt.Errorf("SignedHeaders %v are not sorted", names)
	}
	if req.Header.Get("x-amz-content-sha256") != "UNSIGNED-PAYLOAD" {
		return fmt.Errorf("x-amz-content-sha256 = %q, want UNSIGNED-PAYLOAD", req.Header.Get("x-amz-content-sha256"))
	}
	if !strings.HasPrefix(req.Header.Get("x-amz-date"), credential[1]) {
		return fmt.Errorf("x-amz-date %q does not match credential date %s", req.Header.Get("x-amz-date"), credential[1])
	}
	var canonicalHeaders strings.Builder
	for _, name := range names {
		value := ""
		if name == "host" {
			value = req.URL.Host
			if value == "" {
				value = req.Host
			}
		} else {
			value = strings.Join(req.Header.Values(name), ",")
		}
		canonicalHeaders.WriteString(name + ":" + strings.TrimSpace(value) + "\n")
	}
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), req.URL.Query().Encode(), canonicalHeaders.String(), strings.Join(names, ";"), req.Header.Get("x-amz-content-sha256")}, "\n")
	sum := sha256.Sum256([]byte(canonical))
	stringToSign := "AWS4-HMAC-SHA256\n" + req.Header.Get("x-amz-date") + "\n" + strings.Join(credential[1:], "/") + "\n" + hex.EncodeToString(sum[:])
	derive := func(key []byte, value string) []byte {
		h := hmac.New(sha256.New, key)
		_, _ = h.Write([]byte(value))
		return h.Sum(nil)
	}
	signingKey := derive(derive(derive(derive([]byte("AWS4"+secret), credential[1]), credential[2]), "s3"), "aws4_request")
	expected := hex.EncodeToString(derive(signingKey, stringToSign))
	if !hmac.Equal([]byte(expected), []byte(strings.TrimPrefix(fields[2], "Signature="))) {
		return fmt.Errorf("signature mismatch for canonical request:\n%s\nstring to sign:\n%s", canonical, stringToSign)
	}
	return nil
}

func TestS3SigV4GoldenVectors(t *testing.T) {
	t.Parallel()
	now := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	store := S3{Endpoint: "https://s3.us-east-1.amazonaws.com", Bucket: "examplebucket", Region: "us-east-1", AccessKey: "AKIAIOSFODNN7EXAMPLE", SecretKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", Now: func() time.Time { return now }}
	req, err := store.request(context.Background(), http.MethodGet, "photos/puppy.jpg", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.String() != "https://s3.us-east-1.amazonaws.com/examplebucket/photos/puppy.jpg" {
		t.Fatalf("URL = %s", req.URL.String())
	}
	if got, want := req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=88b2949bec9020917ddd2d8127c441f8d59c81696c14ac916a01623078e8d0a6"; got != want {
		t.Fatalf("GET Authorization =\n%s\nwant\n%s", got, want)
	}
	if err := verifySigV4Signature(req, store.SecretKey); err != nil {
		t.Fatal(err)
	}

	query := url.Values{"list-type": {"2"}, "prefix": {"photos/"}}
	req, err = store.request(context.Background(), http.MethodPut, "a b/c?d", query, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("x-amz-meta-tag", "hello world")
	req.Header.Set("x-amz-server-side-encryption", "AES256")
	store.sign(req, now)
	if req.URL.String() != "https://s3.us-east-1.amazonaws.com/examplebucket/a%20b/c%3Fd?list-type=2&prefix=photos%2F" {
		t.Fatalf("URL = %s", req.URL.String())
	}
	if got, want := req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-content-sha256;x-amz-date;x-amz-meta-tag;x-amz-server-side-encryption, Signature=5fe25dbdb944cd03892ad5f9f60c524526da5f9bd1602c6179960ee8e3161980"; got != want {
		t.Fatalf("PUT Authorization =\n%s\nwant\n%s", got, want)
	}
	if err := verifySigV4Signature(req, store.SecretKey); err != nil {
		t.Fatal(err)
	}
}

func TestS3SigV4DefaultsRegionAndRejectsTampering(t *testing.T) {
	t.Parallel()
	store := S3{Endpoint: "https://s3.example.com", Bucket: "bucket", AccessKey: "access", SecretKey: "secret", Now: func() time.Time { return time.Unix(0, 0).UTC() }}
	req, err := store.request(context.Background(), http.MethodDelete, "k", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(req.Header.Get("Authorization"), "Credential=access/19700101/us-east-1/s3/aws4_request") {
		t.Fatalf("default region not applied: %s", req.Header.Get("Authorization"))
	}
	req.Header.Set("x-amz-date", "19700101T000001Z")
	if err := verifySigV4Signature(req, "secret"); err == nil {
		t.Fatal("verifier accepted a tampered signed header")
	}
	req.Header.Set("x-amz-date", "19700101T000000Z")
	auth := req.Header.Get("Authorization")
	replacement := "1"
	if auth[len(auth)-1] == '1' {
		replacement = "0"
	}
	req.Header.Set("Authorization", auth[:len(auth)-1]+replacement)
	if err := verifySigV4Signature(req, "secret"); err == nil {
		t.Fatal("verifier accepted a tampered signature")
	}
	if err := verifySigV4Signature(req, "wrong"); err == nil {
		t.Fatal("verifier accepted the wrong secret")
	}
}
