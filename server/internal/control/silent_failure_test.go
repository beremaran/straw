package control

import (
	"context"
	"errors"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

func TestCompileDestinationRulesRejectsUnparsableCIDR(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		ruleType string
		raw      string
	}{
		{name: "cidr", ruleType: destinationRuleTypeCIDR, raw: "not-a-cidr"},
		{name: "ip", ruleType: destinationRuleTypeIP, raw: "999.0.0.1"},
		{name: "private_range", ruleType: destinationRuleTypePrivateRange, raw: "10.0.0.0/33"},
		{name: "empty", ruleType: destinationRuleTypeCIDR, raw: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := compileDestinationRules([]config.DestinationRule{{
				ID: "bad", RuleType: tc.ruleType, Action: destinationRuleActionDeny, Enabled: true, Normalized: tc.raw,
			}})
			if err == nil {
				t.Fatalf("compileDestinationRules(%s %q) error = nil, want error", tc.ruleType, tc.raw)
			}
		})
	}
}

func TestPrepareRuntimeSnapshotRejectsUnparsableDestinationRule(t *testing.T) {
	t.Parallel()

	snapshot := adminTestSnapshot()
	snapshot.DestinationRules = []config.DestinationRule{{
		ID: "bad", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionDeny, Enabled: true, Normalized: "not-a-cidr",
	}}

	if _, err := prepareRuntimeSnapshot(snapshot); !errors.Is(err, config.ErrInvalidSnapshot) {
		t.Fatalf("prepareRuntimeSnapshot() error = %v, want ErrInvalidSnapshot", err)
	}
}

func TestResolveDestinationPolicyRejectsUnparsableDestinationRule(t *testing.T) {
	t.Parallel()

	_, verr := ResolveDestinationPolicy(DestinationPolicyRequest{
		Snapshot: config.Snapshot{
			FingerprintProfiles: fingerprintSnapshot(),
			DestinationRules: []config.DestinationRule{{
				ID: "bad", RuleType: destinationRuleTypeCIDR, Action: destinationRuleActionDeny, Enabled: true, Normalized: "not-a-cidr",
			}},
		},
		TargetURL:              mustURL(t, "https://example.com/"),
		MaxInjectedHeaderBytes: 1024,
	})
	if verr == nil {
		t.Fatal("ResolveDestinationPolicy() verr = nil, want error for unparsable CIDR rule")
	}
}

func TestHeadersToProtoRejectsInvalidBase64(t *testing.T) {
	t.Parallel()

	_, err := headersToProto([]HeaderPair{{Name: "X-Bad", Value: "!!!"}})
	if err == nil {
		t.Fatal("headersToProto() error = nil, want error for invalid base64")
	}

	got, err := headersToProto([]HeaderPair{{Name: "X-Good", Value: b64("ok")}})
	if err != nil {
		t.Fatalf("headersToProto() error = %v, want nil", err)
	}
	if len(got) != 1 || string(got[0].Value) != "ok" {
		t.Fatalf("headersToProto() = %+v, want one decoded header", got)
	}
}

type failingSnapshotPublisher struct {
	attempted []string
}

func (p *failingSnapshotPublisher) Publish(subject string, _ []byte) error {
	p.attempted = append(p.attempted, subject)
	return errors.New("publish failed")
}

func TestPublishCurrentCountsFailuresAndAttemptsBothSubjects(t *testing.T) {
	t.Parallel()

	fixture := newTestAdmin(t)
	publisher := &failingSnapshotPublisher{}
	fixture.admin.publisher = publisher

	fixture.admin.publishCurrent()

	if got := fixture.admin.PublishFailures(); got != 2 {
		t.Fatalf("PublishFailures() = %d, want 2", got)
	}
	if len(publisher.attempted) != 2 {
		t.Fatalf("publish attempts = %v, want both subjects attempted", publisher.attempted)
	}
}

type failingInFlightState struct {
	*fakeRuntimeState
}

func (f *failingInFlightState) requests(context.Context) ([]InFlightRequest, error) {
	return nil, errors.New("shared store unavailable")
}

func (f *failingInFlightState) releaseRequest(context.Context, string, string) error {
	return errors.New("shared store unavailable")
}

func TestInFlightSharedStoreFailuresAreCounted(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := NewSharedInFlightRegistry(&failingInFlightState{fakeRuntimeState: newFakeRuntimeState()}, "control-test", 0, nil)

	if got := registry.Requests(ctx); got != nil {
		t.Fatalf("Requests() = %+v, want nil on shared-store error", got)
	}
	registry.Deregister(ctx, "req-a")

	if got := registry.SharedStoreFailures(); got != 2 {
		t.Fatalf("SharedStoreFailures() = %d, want 2 (one for Requests, one for Deregister)", got)
	}
}
