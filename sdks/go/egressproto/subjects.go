package egressproto

import (
	"errors"
	"fmt"
	"unicode"
)

var (
	errSubjectTokenRequired       = errors.New("subject token is required")
	errSubjectTokenUnsafe         = errors.New("subject token contains unsafe character")
	errUnsupportedStreamDirection = errors.New("unsupported stream direction")
)

type StreamDirection string

const (
	DirectionControlToExecutor StreamDirection = "c2e"

	DirectionExecutorToControl StreamDirection = "e2c"
)

func RegistrationSubject() string { return "straw.v1.control.register" }
func HeartbeatSubject() string    { return "straw.v1.control.heartbeat" }
func ControlInboxPrefix() string  { return "_INBOX.ctl" }
func WorkerInboxPrefix(workerID string) (string, error) {
	err := ValidateSubjectToken(workerID)
	if err != nil {
		return "", fmt.Errorf("worker_id: %w", err)
	}

	return "_INBOX.wrk." + workerID, nil
}

func ValidateSubjectToken(token string) error {
	if token == "" {
		return errSubjectTokenRequired
	}

	for _, r := range token {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
		default:
			return fmt.Errorf("%w: %q", errSubjectTokenUnsafe, r)
		}
	}

	return nil
}

func AssignmentSubject(workerID, sessionID string) (string, error) {
	err := ValidateSubjectToken(workerID)
	if err != nil {
		return "", fmt.Errorf("worker_id: %w", err)
	}

	err = ValidateSubjectToken(sessionID)
	if err != nil {
		return "", fmt.Errorf("session_id: %w", err)
	}

	return fmt.Sprintf("straw.v1.executor.%s.%s.assign", workerID, sessionID), nil
}

func StreamSubject(requestID, workerID, sessionID string, direction StreamDirection) (string, error) {
	err := ValidateSubjectToken(requestID)
	if err != nil {
		return "", fmt.Errorf("request_id: %w", err)
	}

	err = ValidateSubjectToken(workerID)
	if err != nil {
		return "", fmt.Errorf("worker_id: %w", err)
	}

	err = ValidateSubjectToken(sessionID)
	if err != nil {
		return "", fmt.Errorf("session_id: %w", err)
	}

	switch direction {
	case DirectionControlToExecutor, DirectionExecutorToControl:
		return fmt.Sprintf("straw.v1.req.%s.%s.%s.%s", requestID, workerID, sessionID, direction), nil
	default:
		return "", fmt.Errorf("%w: %q", errUnsupportedStreamDirection, direction)
	}
}
