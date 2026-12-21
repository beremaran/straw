package objectstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

func (s S3) request(ctx context.Context, method, key string, query url.Values, body io.Reader) (*http.Request, error) {
	req, now, err := s.buildRequest(ctx, method, key, query, body)
	if err != nil {
		return nil, err
	}

	s.sign(req, now)

	return req, nil
}

func (s S3) buildRequest(ctx context.Context, method, key string, query url.Values, body io.Reader) (*http.Request, time.Time, error) {
	objectURL, err := s.objectURL(key, query)
	if err != nil {
		return nil, time.Time{}, err
	}

	req, err := http.NewRequestWithContext(ctx, method, objectURL.String(), body)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("build S3 request: %w", err)
	}

	now := s.now()

	req.Header.Set("x-amz-content-sha256", "UNSIGNED-PAYLOAD")
	req.Header.Set("x-amz-date", now.Format("20060102T150405Z"))

	if s.SessionToken != "" {
		req.Header.Set("x-amz-security-token", s.SessionToken)
	}

	return req, now, nil
}

func (s S3) objectURL(key string, query url.Values) (*url.URL, error) {
	if s.Endpoint == "" || s.Bucket == "" || s.AccessKey == "" || s.SecretKey == "" {
		return nil, errors.New("incomplete S3 configuration")
	}

	base, err := url.Parse(strings.TrimRight(s.Endpoint, "/"))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, errors.New("invalid S3 endpoint")
	}

	prefix := strings.TrimRight(base.Path, "/")
	base.Path = prefix + "/" + s.Bucket
	base.RawPath = prefix + "/" + pathEscape(s.Bucket)
	if key != "" {
		base.Path += "/" + key
		base.RawPath += "/" + pathEscape(key)
	}

	base.RawQuery = query.Encode()

	return base, nil
}

func (s S3) sign(req *http.Request, now time.Time) {
	headers := s.signingHeaders(req)

	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}

	sort.Strings(names)

	var canonicalHeaders strings.Builder
	for _, name := range names {
		canonicalHeaders.WriteString(name)
		canonicalHeaders.WriteByte(':')
		canonicalHeaders.WriteString(strings.TrimSpace(headers[name]))
		canonicalHeaders.WriteByte('\n')
	}

	signedHeaders := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), req.URL.Query().Encode(), canonicalHeaders.String(), signedHeaders, "UNSIGNED-PAYLOAD"}, "\n")
	date := now.Format("20060102")

	region := s.Region
	if region == "" {
		region = defaultS3Region
	}

	scope := date + "/" + region + "/s3/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" + now.Format("20060102T150405Z") + "\n" + scope + "\n" + sha256Hex([]byte(canonical))
	dateKey := hmacSHA256([]byte("AWS4"+s.SecretKey), date)
	regionKey := hmacSHA256(dateKey, region)
	serviceKey := hmacSHA256(regionKey, "s3")
	signingKey := hmacSHA256(serviceKey, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.AccessKey+"/"+scope+", SignedHeaders="+signedHeaders+", Signature="+signature)
}

func (s S3) signingHeaders(req *http.Request) map[string]string {
	headers := map[string]string{"host": req.URL.Host, "x-amz-content-sha256": req.Header.Get("x-amz-content-sha256"), "x-amz-date": req.Header.Get("x-amz-date")}
	if token := req.Header.Get("x-amz-security-token"); token != "" {
		headers["x-amz-security-token"] = token
	}

	for name, values := range req.Header {
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-amz-meta-") || lower == "x-amz-server-side-encryption" || lower == "x-amz-server-side-encryption-aws-kms-key-id" {
			headers[lower] = strings.Join(values, ",")
		}
	}

	return headers
}

func (s S3) doNoBody(req *http.Request) error {
	resp, err := s.do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound && req.Method == http.MethodDelete {
		return nil
	}

	if !successStatus(resp.StatusCode) {
		return s.statusError(req.Method, resp)
	}

	return nil
}

func (s S3) do(req *http.Request) (*http.Response, error) {
	transport := s.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}

	resp, err := transport.RoundTrip(req)
	if err != nil {
		return nil, fmt.Errorf("perform S3 request: %w", err)
	}

	return resp, nil
}

func (s S3) statusError(method string, resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxS3ErrorBodyBytes))

	return fmt.Errorf("%w: %s status %d: %s", errS3Status, method, resp.StatusCode, strings.TrimSpace(string(raw)))
}

func (s S3) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}

	return time.Now().UTC()
}

func successStatus(status int) bool {
	return status >= http.StatusOK && status < http.StatusMultipleChoices
}

func hmacSHA256(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(value))

	return h.Sum(nil)
}

func sha256Hex(value []byte) string {
	sum := sha256.Sum256(value)

	return hex.EncodeToString(sum[:])
}

func pathEscape(value string) string {
	parts := strings.Split(value, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}

	return strings.Join(parts, "/")
}
