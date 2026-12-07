package objectstore

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrNotFound   = errors.New("object not found")
	errObjectSize = errors.New("stored object size does not match declaration")
	errS3Status   = errors.New("S3 returned an unsuccessful status")
)

type Object struct {
	Key          string
	Size         int64
	LastModified time.Time
	Metadata     map[string]string
}

type Store interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, metadata map[string]string) error
	Open(ctx context.Context, key string) (io.ReadCloser, Object, error)
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, prefix string) ([]Object, error)
}
