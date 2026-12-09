package control

import (
	"errors"
	"testing"
)

const routingCountryField = "country"

func TestValidateRequestRejectsDuplicateFingerprintProfileMembers(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"fingerprint_profile", "Fingerprint_Profile"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()

			raw := `{"method":"GET","url":"https://example.com/","` + key + `":"chrome_120","fingerprint_profile":"default"}`
			_, err := ValidateRequest([]byte(raw), 1<<20, 5000)
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Code != InvalidRequest {
				t.Fatalf("ValidateRequest() error = %#v, want invalid_request for duplicate fingerprint_profile members", err)
			}
		})
	}
}

func TestValidateRequestRejectsNonStringFingerprintProfile(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"null", "120"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			raw := `{"method":"GET","url":"https://example.com/","fingerprint_profile":` + value + `}`
			_, err := ValidateRequest([]byte(raw), 1<<20, 5000)
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Code != InvalidRequest {
				t.Fatalf("ValidateRequest() error = %#v, want invalid_request for non-string fingerprint_profile", err)
			}
		})
	}
}

func TestValidateRequestRejectsURLUserinfo(t *testing.T) {
	t.Parallel()

	_, err := ValidateRequest([]byte(`{"method":"GET","url":"https://user:pass@example.com/"}`), 1<<20, 5000)
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Code != InvalidRequest {
		t.Fatalf("ValidateRequest() error = %#v, want invalid_request for URL userinfo", err)
	}
}

func TestValidateRequestRejectsLiteralBaselineFingerprintProfile(t *testing.T) {
	t.Parallel()

	_, err := ValidateRequest([]byte(`{
		"method":"GET",
		"url":"https://example.com/",
		"fingerprint_profile":"baseline",
		"timeout_ms":5000
	}`), 1<<20, 5000)
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Code != UnsupportedFingerprint {
		t.Fatalf("ValidateRequest() error = %#v, want unsupported_fingerprint for literal baseline", err)
	}
}

func TestValidateRequestRejectsMalformedUTF8FingerprintProfile(t *testing.T) {
	t.Parallel()

	raw := append([]byte(`{"method":"GET","url":"https://example.com/","fingerprint_profile":"`), 0xff)
	raw = append(raw, []byte(`","timeout_ms":5000}`)...)

	_, err := ValidateRequest(raw, 1<<20, 5000)
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Code != InvalidRequest {
		t.Fatalf("ValidateRequest() error = %#v, want invalid_request for malformed UTF-8 fingerprint_profile", err)
	}
}

func TestValidateRequestAllowsDefaultFingerprintAlias(t *testing.T) {
	t.Parallel()

	req, err := ValidateRequest([]byte(`{
		"method":"GET",
		"url":"https://example.com/",
		"fingerprint_profile":"default",
		"timeout_ms":5000
	}`), 1<<20, 5000)
	if err != nil {
		t.Fatalf("ValidateRequest() error = %v", err)
	}
	if req.Fingerprint != defaultFingerprintProfileName {
		t.Fatalf("validated fingerprint = %q, want %q", req.Fingerprint, defaultFingerprintProfileName)
	}
}

func TestValidateRequestAcceptsReceiptBodyAndStoredResponseMode(t *testing.T) {
	t.Parallel()
	req, err := ValidateRequest([]byte(`{"method":"POST","url":"https://example.com/","body":{"mode":"receipt","receipt_id":"rcpt_1"},"response_body_mode":"receipt"}`), 4, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if req.BodyReceiptID != "rcpt_1" || req.ResponseBodyMode != BodyModeReceipt || len(req.BodyData) != 0 {
		t.Fatalf("request = %#v", req)
	}
}

func TestValidateRequestRejectsInvalidHeaderFields(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"invalid name":       `{"method":"GET","url":"https://example.com/","headers":[{"name":"X Bad","value_base64":"eA=="}]}`,
		"control byte value": `{"method":"GET","url":"https://example.com/","headers":[{"name":"X-Test","value_base64":"AA=="}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := ValidateRequest([]byte(raw), 1<<20, 5000)
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Code != InvalidRequest {
				t.Fatalf("ValidateRequest() error = %#v, want invalid_request", err)
			}
		})
	}
}

func TestValidateRequestRejectsMixedReceiptAndInlineData(t *testing.T) {
	t.Parallel()
	_, err := ValidateRequest([]byte(`{"method":"POST","url":"https://example.com/","body":{"mode":"receipt","receipt_id":"rcpt_1","data_base64":"eA=="}}`), 4, 5000)
	if err == nil {
		t.Fatal("mixed receipt and inline body accepted")
	}
}

func TestValidateRequestParsesBodyModesAndRejectsUnknownValues(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		`{"method":"POST","url":"https://example.com/","body":{"mode":"archive"}}`,
		`{"method":"POST","url":"https://example.com/","response_body_mode":"archive"}`,
	} {
		_, err := ValidateRequest([]byte(raw), 4, 5000)
		if err == nil {
			t.Fatalf("unknown body mode accepted: %s", raw)
		}
	}
}
