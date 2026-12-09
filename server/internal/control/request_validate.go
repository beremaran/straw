package control

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

func ValidateRequest(raw []byte, maxRequestBodyBytes, maxTimeoutMs uint64) (*ValidatedRequest, error) {
	if !utf8.Valid(raw) {
		return nil, invalidUTF8RequestError()
	}

	var env RequestEnvelope

	err := decodeStrict(bytes.NewReader(raw), &env)
	if err != nil {
		return nil, fmt.Errorf("invalid request JSON: %w", err)
	}

	if env.Fingerprint.err != nil {
		return nil, env.Fingerprint.err
	}

	components, err := validateRequestComponents(env, maxRequestBodyBytes, maxTimeoutMs)
	if err != nil {
		return nil, err
	}

	profileValueErr := validateFingerprintProfileValue(env.Fingerprint.value)
	if profileValueErr != nil {
		return nil, profileValueErr
	}

	routing := RoutingHints{}

	if env.Routing != nil {
		err := validateRoutingHints(env.Routing)
		if err != nil {
			return nil, err
		}

		routing = *env.Routing
	}

	return &ValidatedRequest{
		Method:           env.Method,
		URL:              components.URL,
		Headers:          components.Headers,
		BodyData:         components.BodyData,
		BodyReceiptID:    components.BodyReceiptID,
		Routing:          normalizedRoutingHints(routing),
		IngressType:      IngressTypeREST,
		Fingerprint:      env.Fingerprint.value,
		TimeoutMs:        components.TimeoutMs,
		Replayable:       env.Replayable,
		CaptureDecision:  "none",
		ResponseBodyMode: env.ResponseBodyMode,
	}, nil
}

const (
	maxRoutingTags       = 32
	maxRoutingTagBytes   = 64
	maxRoutingValueBytes = 128
)

func validateRoutingHints(hints *RoutingHints) *ValidationError {
	if hints == nil {
		return nil
	}

	err := validateRoutingTags(hints.Tags)
	if err != nil {
		return err
	}

	err = validateRoutingCountry(hints.Country)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.region", hints.Region, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.ip_type", hints.IPType, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	err = validateRoutingValue("routing.sticky_session_id", hints.StickySessionID, maxRoutingValueBytes)
	if err != nil {
		return err
	}

	return nil
}

func validateRoutingTags(tags []string) *ValidationError {
	if len(tags) > maxRoutingTags {
		return invalidRoutingError("routing.tags cannot contain more than 32 values")
	}

	seen := make(map[string]struct{}, len(tags))

	for _, tag := range tags {
		if tag == "" {
			return invalidRoutingError("routing.tags values must not be empty")
		}

		err := validateRoutingValue("routing.tags", tag, maxRoutingTagBytes)
		if err != nil {
			return err
		}

		if _, exists := seen[tag]; exists {
			return invalidRoutingError("routing.tags must not contain duplicates")
		}

		seen[tag] = struct{}{}
	}

	return nil
}

func validateRoutingCountry(country string) *ValidationError {
	if country == "" {
		return nil
	}

	if len(country) != 2 || !isASCIIAlpha(country[0]) || !isASCIIAlpha(country[1]) {
		return invalidRoutingError("routing.country must be a two-letter ISO country code")
	}

	return nil
}

func normalizedRoutingHints(hints RoutingHints) RoutingHints {
	hints.Country = strings.ToUpper(hints.Country)

	return hints
}

func validateRoutingValue(field, value string, maxBytes int) *ValidationError {
	if value == "" {
		return nil
	}

	if len(value) > maxBytes || strings.TrimSpace(value) != value {
		return invalidRoutingError(fmt.Sprintf("%s must be between 1 and %d bytes without surrounding whitespace", field, maxBytes))
	}

	for _, r := range value {
		if r < 0x21 || r == 0x7f {
			return invalidRoutingError(field + " contains invalid characters")
		}
	}

	return nil
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func invalidRoutingError(message string) *ValidationError {
	return &ValidationError{Code: InvalidRequest, Message: message}
}

func invalidUTF8RequestError() *ValidationError {
	return &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must contain valid UTF-8"}
}
