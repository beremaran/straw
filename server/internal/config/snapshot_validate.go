package config

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/http/httpguts"

	"github.com/beremaran/straw/server/internal/upstreamproxy"
)

var ErrInvalidSnapshot = errors.New("invalid runtime configuration")

const (
	injectionOpSet         = "set"
	injectionOpAppend      = "append"
	injectionOpRemove      = "remove"
	maxSnapshotStringBytes = 1024
	maxSnapshotListBytes   = 128
	maxSnapshotTagBytes    = 64
)

var errSnapshotFieldInvalid = errors.New("invalid runtime snapshot field")

func snapshotError(message string) error {
	return fmt.Errorf("%w: %s", errSnapshotFieldInvalid, message)
}

func wrapSnapshotError(err error) error {
	return fmt.Errorf("%w: %w", errSnapshotFieldInvalid, err)
}

func PrepareSnapshot(s Snapshot) (Snapshot, error) {
	out := s.Clone()

	err := normalizeDestinationRules(out.DestinationRules)
	if err != nil {
		return Snapshot{}, err
	}

	err = normalizeSnapshotCountries(out)
	if err != nil {
		return Snapshot{}, err
	}

	err = validateSnapshot(out)
	if err != nil {
		return Snapshot{}, err
	}

	return out, nil
}

func normalizeSnapshotCountries(s Snapshot) error {
	for i := range s.RoutingRules {
		country := s.RoutingRules[i].Match.Country
		if country == "" {
			continue
		}

		normalized, ok := NormalizeCountryCode(country)
		if !ok {
			return fmt.Errorf("%w: route %q match country %q is not a two-letter code", ErrInvalidSnapshot, s.RoutingRules[i].ID, country)
		}

		s.RoutingRules[i].Match.Country = normalized
	}

	for i := range s.ExecutorPools {
		for j, country := range s.ExecutorPools[i].AllowedCountries {
			normalized, ok := NormalizeCountryCode(country)
			if !ok {
				return fmt.Errorf("%w: pool %q allowed_countries entry %q is not a two-letter code", ErrInvalidSnapshot, s.ExecutorPools[i].ID, country)
			}

			s.ExecutorPools[i].AllowedCountries[j] = normalized
		}
	}

	return nil
}

func validateSnapshot(s Snapshot) error {
	if s.ConfigVersion == 0 {
		return fmt.Errorf("%w: config_version must be positive", ErrInvalidSnapshot)
	}

	if s.DefaultTimeoutMs == 0 || s.MaxTimeoutMs == 0 || s.DefaultTimeoutMs > s.MaxTimeoutMs {
		return fmt.Errorf("%w: timeouts must be positive and default_timeout_ms must not exceed max_timeout_ms", ErrInvalidSnapshot)
	}

	poolIDs, err := validatePools(s.ExecutorPools)
	if err != nil {
		return err
	}

	err = validateRoutes(s.RoutingRules, poolIDs)
	if err != nil {
		return err
	}

	err = validateDestinationRules(s.DestinationRules)
	if err != nil {
		return err
	}

	err = validateInjectionPolicies(s.InjectionPolicies)
	if err != nil {
		return err
	}

	err = validateFingerprintProfiles(s.FingerprintProfiles)
	if err != nil {
		return err
	}

	return validateWorkerSettings(s.WorkerSettings)
}

func validateStringList(name string, values []string, maxBytes int) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if !validSnapshotString(value, maxBytes) || strings.TrimSpace(value) != value || value == "" {
			return fmt.Errorf("%w: %s contains an invalid value", ErrInvalidSnapshot, name)
		}

		if _, exists := seen[value]; exists {
			return fmt.Errorf("%w: %s contains a duplicate value", ErrInvalidSnapshot, name)
		}

		seen[value] = struct{}{}
	}

	return nil
}

func validSnapshotString(value string, maxBytes int) bool {
	return len(value) <= maxBytes && utf8.ValidString(value)
}

func validSnapshotID(value string) bool {
	return upstreamproxy.ValidID(value)
}

func validHTTPHeaderName(value string) bool {
	return len(value) <= 256 && httpguts.ValidHeaderFieldName(value)
}

func asciiLetters(value string) bool {
	for _, c := range []byte(value) {
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return false
		}
	}

	return true
}
