package logging

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
)

func NewHandler(w io.Writer) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{ReplaceAttr: renameTimestamp})
}

func New(service string) *slog.Logger {
	return slog.New(NewHandler(os.Stdout)).With("service", service)
}

var errTraceIDRandom = errors.New("generate trace id: read random bytes")

func NewTraceID() (string, error) {
	var value [16]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return "", errTraceIDRandom
	}

	return "trc_" + hex.EncodeToString(value[:]), nil
}

func WithIDs(logger *slog.Logger, requestID, traceID string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	if requestID != "" {
		logger = logger.With("request_id", requestID)
	}

	if traceID != "" {
		logger = logger.With("trace_id", traceID)
	}

	return logger
}

func renameTimestamp(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey {
		attr.Key = "timestamp"
	}

	return attr
}
