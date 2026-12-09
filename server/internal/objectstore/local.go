package objectstore

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	privateDirectoryMode = 0o700
	privateFileMode      = 0o600
	copyBufferBytes      = 64 << 10
)

type Local struct{ Root string }

func (s Local) Put(ctx context.Context, key string, body io.Reader, size int64, metadata map[string]string) error {
	clean, err := s.cleanKey(key)
	if err != nil {
		return err
	}

	path := filepath.Join(s.Root, filepath.FromSlash(clean))

	err = os.MkdirAll(filepath.Dir(path), privateDirectoryMode)
	if err != nil {
		return fmt.Errorf("create object directory: %w", err)
	}

	tmpName, err := writeTemporaryObject(ctx, filepath.Dir(path), body, size)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmpName) }()

	err = os.Rename(tmpName, path)
	if err != nil {
		return fmt.Errorf("commit object: %w", err)
	}

	return writeObjectMetadata(path, metadata)
}

func writeTemporaryObject(ctx context.Context, directory string, body io.Reader, size int64) (string, error) {
	tmp, err := os.CreateTemp(directory, ".straw-object-*")
	if err != nil {
		return "", fmt.Errorf("create temporary object: %w", err)
	}

	tmpName := tmp.Name()

	err = tmp.Chmod(privateFileMode)
	if err == nil {
		var written int64

		written, err = copyContext(ctx, tmp, body)
		if err == nil && size >= 0 && written != size {
			err = fmt.Errorf("%w: got %d, want %d", errObjectSize, written, size)
		}
	}

	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(tmpName)

		return "", fmt.Errorf("write object: %w", err)
	}

	return tmpName, nil
}

func writeObjectMetadata(path string, metadata map[string]string) error {
	metaRaw, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("encode object metadata: %w", err)
	}

	err = os.WriteFile(path+".metadata.json", metaRaw, privateFileMode)
	if err != nil {
		return fmt.Errorf("write object metadata: %w", err)
	}

	return nil
}
