package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
)

const (
	defaultBaseURL = "http://localhost:8080"
	commandRequest = "request"
	usage          = `Straw CLI

Usage:
  straw request --url URL [--method METHOD] [routing flags] [--header "Name: value"] [--body-file PATH | --receipt-id ID]

Environment:
  STRAW_BASE_URL    Control base URL (default http://localhost:8080)
  STRAW_AUTH_TOKEN deployment bearer token (optional for local development)
`
)

var (
	errHeaderFormat = errors.New("header must be Name: value")
	errMethodURL    = errors.New("request requires --url")
	errUnknownCmd   = errors.New("unknown command")
	errBodyConflict = errors.New("--body-file and --receipt-id are mutually exclusive")
)

func Run(ctx context.Context, args []string, _ io.Reader, stdout, stderr io.Writer) int {
	err := run(ctx, args, stdout)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		return 1
	}

	return 0
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, err := io.WriteString(stdout, usage)
		if err != nil {
			return fmt.Errorf("write usage: %w", err)
		}

		return nil
	}

	if args[0] != commandRequest {
		return fmt.Errorf("%w %q", errUnknownCmd, args[0])
	}

	return runRequest(ctx, args[1:], stdout)
}
