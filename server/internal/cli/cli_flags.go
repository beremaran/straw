package cli

import (
	"encoding/base64"
	"flag"
	"os"
	"strings"

	sdk "git.kwilabs.net/straw/straw-monorepo/sdks/go"
)

type headerFlags []string

func (h *headerFlags) String() string { return strings.Join(*h, ", ") }
func (h *headerFlags) Set(value string) error {
	*h = append(*h, value)

	return nil
}

type stringListFlag []string

func (s *stringListFlag) String() string { return strings.Join(*s, ", ") }
func (s *stringListFlag) Set(value string) error {
	*s = append(*s, value)

	return nil
}

func encodeHeaders(values []string) ([]sdk.Header, error) {
	headers := make([]sdk.Header, 0, len(values))
	for _, value := range values {
		name, raw, ok := strings.Cut(value, ":")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, errHeaderFormat
		}

		headers = append(headers, sdk.Header{
			Name: strings.TrimSpace(name), ValueBase64: base64.StdEncoding.EncodeToString([]byte(strings.TrimSpace(raw))),
		})
	}

	return headers, nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func replayableFlagValue(flags *flag.FlagSet, value *bool) *bool {
	var override *bool

	flags.Visit(func(f *flag.Flag) {
		if f.Name == "replayable" {
			override = value
		}
	})

	return override
}
