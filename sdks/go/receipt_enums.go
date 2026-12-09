package straw

import (
	"encoding/json"
	"fmt"
)

type ReceiptDirection string

const (
	ReceiptDirectionRequest  ReceiptDirection = "request"
	ReceiptDirectionResponse ReceiptDirection = "response"
)

func ParseReceiptDirection(value string) (ReceiptDirection, error) {
	direction := ReceiptDirection(value)
	switch direction {
	case ReceiptDirectionRequest, ReceiptDirectionResponse:
		return direction, nil
	default:
		return "", fmt.Errorf("%w: receipt direction %q", errInvalidEnum, value)
	}
}

func (d *ReceiptDirection) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode receipt direction: %w", err)
	}

	parsed, err := ParseReceiptDirection(value)
	if err != nil {
		return err
	}

	*d = parsed

	return nil
}

func (d ReceiptDirection) MarshalJSON() ([]byte, error) {
	_, err := ParseReceiptDirection(string(d))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(d))
	if err != nil {
		return nil, fmt.Errorf("encode receipt direction: %w", err)
	}

	return raw, nil
}

type ReceiptState string

const (
	ReceiptStateUploading ReceiptState = "uploading"
	ReceiptStateVerifying ReceiptState = "verifying"
	ReceiptStateVerified  ReceiptState = "verified"
	ReceiptStateAssigned  ReceiptState = "assigned"
	ReceiptStateConsumed  ReceiptState = "consumed"
	ReceiptStateRejected  ReceiptState = "rejected"
	ReceiptStateCancelled ReceiptState = "cancelled"
	ReceiptStateExpired   ReceiptState = "expired"
)

func ParseReceiptState(value string) (ReceiptState, error) {
	state := ReceiptState(value)
	switch state {
	case ReceiptStateUploading, ReceiptStateVerifying, ReceiptStateVerified, ReceiptStateAssigned, ReceiptStateConsumed, ReceiptStateRejected, ReceiptStateCancelled, ReceiptStateExpired:
		return state, nil
	default:
		return "", fmt.Errorf("%w: receipt state %q", errInvalidEnum, value)
	}
}

func (s *ReceiptState) UnmarshalJSON(data []byte) error {
	var value string

	err := json.Unmarshal(data, &value)
	if err != nil {
		return fmt.Errorf("decode receipt state: %w", err)
	}

	parsed, err := ParseReceiptState(value)
	if err != nil {
		return err
	}

	*s = parsed

	return nil
}

func (s ReceiptState) MarshalJSON() ([]byte, error) {
	_, err := ParseReceiptState(string(s))
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(string(s))
	if err != nil {
		return nil, fmt.Errorf("encode receipt state: %w", err)
	}

	return raw, nil
}
