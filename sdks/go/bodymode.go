package straw

import (
	"encoding/json"
	"fmt"
)

type BodyMode string

const (
	BodyModeInlineBase64 BodyMode = "inline_base64"
	BodyModeReceipt      BodyMode = "receipt"
)

func ParseBodyMode(value string) (BodyMode, error) {
	mode := BodyMode(value)
	switch mode {
	case BodyModeInlineBase64, BodyModeReceipt:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: body mode %q", errInvalidEnum, value)
	}
}

func (m *BodyMode) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode body mode: %w", err)
	}

	if value == "" {
		*m = ""

		return nil
	}

	parsed, err := ParseBodyMode(value)
	if err != nil {
		return err
	}

	*m = parsed

	return nil
}

func (m BodyMode) MarshalJSON() ([]byte, error) {
	if m == "" {
		return []byte(`""`), nil
	}

	_, err := ParseBodyMode(string(m))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(m))
	if err != nil {
		return nil, fmt.Errorf("encode body mode: %w", err)
	}

	return raw, nil
}
