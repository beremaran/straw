package control

import (
	"errors"
	"testing"
)

func TestValidateRequestAcceptsRoutingHints(t *testing.T) {
	t.Parallel()

	raw := `{
		"method":"GET",
		"url":"https://example.com/",
		"routing":{"tags":["datacenter"],"` + routingCountryField + `":"au","region":"ap-southeast-2","ip_type":"residential","sticky_session_id":"session-1"}
	}`
	req, err := ValidateRequest([]byte(raw), 1<<20, 5000)
	if err != nil {
		t.Fatalf("ValidateRequest() error = %v", err)
	}
	if got := req.Routing; got.Country != "AU" || got.Region != routingRegion || got.IPType != routingIPType || got.StickySessionID != "session-1" || len(got.Tags) != 1 || got.Tags[0] != "datacenter" {
		t.Fatalf("routing hints = %+v", got)
	}
}

func TestValidateRoutingHintsDoesNotModifyCountry(t *testing.T) {
	t.Parallel()

	hints := &RoutingHints{Country: "au"}
	err := validateRoutingHints(hints)
	if err != nil {
		t.Fatalf("validateRoutingHints() error = %v", err)
	}
	if hints.Country != "au" {
		t.Fatalf("country = %q, want unchanged input %q", hints.Country, "au")
	}
}

func TestValidateRequestRejectsInvalidRoutingHints(t *testing.T) {
	t.Parallel()

	for name, routing := range map[string]string{
		routingCountryField: `{"` + routingCountryField + `":"AUS"}`,
		"empty_tag":         `{"tags":[""]}`,
		"duplicate_tag":     `{"tags":["edge","edge"]}`,
		"sticky_whitespace": `{"sticky_session_id":" session "}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			raw := `{"method":"GET","url":"https://example.com/","routing":` + routing + `}`
			_, err := ValidateRequest([]byte(raw), 1<<20, 5000)
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Code != InvalidRequest {
				t.Fatalf("ValidateRequest() error = %#v, want invalid_request", err)
			}
		})
	}
}

func TestValidateRequestRejectsUnsupportedLegacyHints(t *testing.T) {
	t.Parallel()

	_, err := ValidateRequest([]byte(`{"method":"GET","url":"https://example.com/","capture_hint":"all"}`), 1<<20, 5000)
	if err == nil {
		t.Fatal("ValidateRequest() error = nil, want unknown-field rejection")
	}
}

func TestValidateRequestRejectsTrailingJSON(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"method":"GET","url":"https://example.com/"} {}`)
	_, err := ValidateRequest(raw, 1<<20, 5000)
	if err == nil {
		t.Fatal("ValidateRequest() error = nil, want trailing JSON to be rejected")
	}
}
