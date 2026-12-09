package control

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

func projectFingerprintEvidence(value string) string {
	if len(value) > maxFingerprintEvidenceBytes {
		return ""
	}

	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}

		return ""
	}

	return value
}

type fingerprintProfileInput struct {
	value string
	seen  bool
	err   *ValidationError
}

func (profile *fingerprintProfileInput) UnmarshalJSON(data []byte) error {
	if profile.seen {
		if profile.err == nil {
			profile.err = &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must not be repeated"}
		}

		return nil
	}

	profile.seen = true
	if len(data) == 0 || data[0] != '"' {
		profile.err = &ValidationError{Code: InvalidRequest, Message: "fingerprint_profile must be a string"}

		return nil
	}

	err := json.Unmarshal(data, &profile.value)
	if err != nil {
		return fmt.Errorf("decode fingerprint_profile: %w", err)
	}

	return nil
}

func (profile fingerprintProfileInput) IsZero() bool {
	return profile.value == ""
}

func (profile fingerprintProfileInput) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(profile.value)
	if err != nil {
		return nil, fmt.Errorf("encode fingerprint_profile: %w", err)
	}

	return data, nil
}

func validateFingerprintProfileValue(value string) *ValidationError {
	if !utf8.ValidString(value) {
		return unsupportedFingerprintValidationError(projectFingerprintEvidence(value))
	}

	if value == baselineFingerprintEvidence {
		return unsupportedFingerprintValidationError(projectFingerprintEvidence(value))
	}

	return nil
}

func unsupportedFingerprintValidationError(evidence string) *ValidationError {
	return &ValidationError{
		Code:                        UnsupportedFingerprint,
		Message:                     ErrorRegistry[UnsupportedFingerprint].Message,
		RequestedFingerprintProfile: evidence,
	}
}
