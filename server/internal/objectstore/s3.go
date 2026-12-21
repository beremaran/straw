package objectstore

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultS3Region     = "us-east-1"
	maxS3ErrorBodyBytes = 4 << 10
)

type S3 struct {
	Endpoint, Bucket, Region, AccessKey, SecretKey, SessionToken string
	ServerSideEncryption, KMSKeyID                               string
	Transport                                                    http.RoundTripper
	Now                                                          func() time.Time
}

func (s S3) Put(ctx context.Context, key string, body io.Reader, size int64, metadata map[string]string) error {
	req, now, err := s.buildRequest(ctx, http.MethodPut, key, nil, body)
	if err != nil {
		return err
	}

	if size >= 0 {
		req.ContentLength = size
	}

	for name, value := range metadata {
		req.Header.Set("x-amz-meta-"+strings.ToLower(name), value)
	}

	if s.ServerSideEncryption != "" {
		req.Header.Set("x-amz-server-side-encryption", s.ServerSideEncryption)
	}

	if s.KMSKeyID != "" {
		req.Header.Set("x-amz-server-side-encryption-aws-kms-key-id", s.KMSKeyID)
	}

	s.sign(req, now)

	return s.doNoBody(req)
}

func (s S3) Open(ctx context.Context, key string) (io.ReadCloser, Object, error) {
	req, err := s.request(ctx, http.MethodGet, key, nil, nil)
	if err != nil {
		return nil, Object{}, err
	}

	resp, err := s.do(req)
	if err != nil {
		return nil, Object{}, err
	}

	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()

		return nil, Object{}, ErrNotFound
	}

	if !successStatus(resp.StatusCode) {
		defer func() { _ = resp.Body.Close() }()

		return nil, Object{}, s.statusError(req.Method, resp)
	}

	object := Object{Key: key, Size: resp.ContentLength, Metadata: map[string]string{}}

	modified, parseErr := http.ParseTime(resp.Header.Get("Last-Modified"))
	if parseErr == nil {
		object.LastModified = modified
	}

	for name, values := range resp.Header {
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-amz-meta-") && len(values) > 0 {
			object.Metadata[strings.TrimPrefix(lower, "x-amz-meta-")] = values[0]
		}
	}

	return resp.Body, object, nil
}

func (s S3) Delete(ctx context.Context, key string) error {
	req, err := s.request(ctx, http.MethodDelete, key, nil, nil)
	if err != nil {
		return err
	}

	return s.doNoBody(req)
}

func (s S3) List(ctx context.Context, prefix string) ([]Object, error) {
	var out []Object

	continuation := ""
	for {
		page, err := s.listPage(ctx, prefix, continuation)
		if err != nil {
			return nil, err
		}

		for _, item := range page.Contents {
			modified, _ := time.Parse(time.RFC3339, item.LastModified)
			out = append(out, Object{Key: item.Key, Size: item.Size, LastModified: modified})
		}

		if !page.IsTruncated || page.NextContinuationToken == "" {
			return out, nil
		}

		continuation = page.NextContinuationToken
	}
}

type s3ListResult struct {
	IsTruncated           bool   `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
	Contents              []struct {
		Key          string `xml:"Key"`
		Size         int64  `xml:"Size"`
		LastModified string `xml:"LastModified"`
	} `xml:"Contents"`
}

const maxS3ListResponseBytes = 4 << 20

func (s S3) listPage(ctx context.Context, prefix, continuation string) (s3ListResult, error) {
	query := url.Values{"list-type": {"2"}, "prefix": {prefix}}
	if continuation != "" {
		query.Set("continuation-token", continuation)
	}

	req, err := s.request(ctx, http.MethodGet, "", query, nil)
	if err != nil {
		return s3ListResult{}, err
	}

	resp, err := s.do(req)
	if err != nil {
		return s3ListResult{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if !successStatus(resp.StatusCode) {
		return s3ListResult{}, s.statusError("LIST", resp)
	}

	page, err := decodeS3List(resp.Body)
	if err != nil {
		return s3ListResult{}, fmt.Errorf("decode S3 object list: %w", err)
	}

	return page, nil
}

func decodeS3List(reader io.Reader) (s3ListResult, error) {
	var page s3ListResult

	err := xml.NewDecoder(io.LimitReader(reader, maxS3ListResponseBytes)).Decode(&page)
	if err != nil {
		return s3ListResult{}, fmt.Errorf("decode bounded S3 list: %w", err)
	}

	return page, nil
}
