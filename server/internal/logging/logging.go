package logging

import (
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

func renameTimestamp(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey {
		attr.Key = "timestamp"
	}

	return attr
}
