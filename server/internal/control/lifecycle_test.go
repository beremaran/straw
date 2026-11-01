package control

import (
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestFingerprintProfileExecutedMismatchRejected(t *testing.T) {
	t.Parallel()

	if !validateExecutedFingerprint("chrome_120", "chrome_120") {
		t.Fatal("matching executed profile was rejected")
	}
	if validateExecutedFingerprint("chrome_120", "firefox_121") {
		t.Fatal("mismatched executed profile was accepted")
	}
	if validateExecutedFingerprint("chrome_120", "") {
		t.Fatal("missing executed profile was accepted for named selection")
	}
}

func TestFingerprintProfileBaselineAllowsEmptyExecutedValue(t *testing.T) {
	t.Parallel()

	if !validateExecutedFingerprint(baselineFingerprintEvidence, "") {
		t.Fatal("baseline selection rejected empty executed profile")
	}
}

func TestValidateExecutorErrorMapsOutOfSetCodes(t *testing.T) {
	t.Parallel()

	if mapped, violation := ValidateExecutorError(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE); violation || mapped != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE {
		t.Fatalf("in-set mapping = %v/%v, want passthrough without violation", mapped, violation)
	}
	if mapped, violation := ValidateExecutorError(strawpb.ErrorCode_ERROR_CODE_UNSPECIFIED); !violation || mapped != strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR {
		t.Fatalf("unspecified mapping = %v/%v, want executor_internal_error/violation", mapped, violation)
	}
	if mapped, violation := ValidateExecutorError(strawpb.ErrorCode_ERROR_CODE_ROUTE_NO_MATCH); !violation || mapped != strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR {
		t.Fatalf("out-of-set mapping = %v/%v, want executor_internal_error/violation", mapped, violation)
	}
}

func TestAckDeadlineUsesEarlierClock(t *testing.T) {
	t.Parallel()

	now := time.Unix(100, 0)
	if got := ackDeadline(now, 10*time.Second, now.Add(5*time.Second)); !got.Equal(now.Add(5 * time.Second)) {
		t.Fatalf("ackDeadline() = %v, want total deadline", got)
	}
	if got := ackDeadline(now, 10*time.Second, time.Time{}); !got.Equal(now.Add(10 * time.Second)) {
		t.Fatalf("ackDeadline() = %v, want ack deadline", got)
	}
}
