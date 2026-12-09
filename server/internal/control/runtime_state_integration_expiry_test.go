package control

import (
	"testing"
	"time"
)

func TestJetStreamRuntimeStateStickyExpiry(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)

	const workerID = "worker-a"
	err := state.setSticky(ctx, "session a", workerID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	value, found, getErr := state.getSticky(ctx, "session a")
	if getErr != nil || !found || value != workerID {
		t.Fatalf("sticky read = %q, %v, %v", value, found, getErr)
	}
	expiresBy := time.Now().Add(3 * time.Second)
	for {
		_, found, getErr := state.getSticky(ctx, "session a")
		if getErr != nil {
			t.Fatal(getErr)
		}
		if !found {
			break
		}
		if time.Now().After(expiresBy) {
			t.Fatal("JetStream KV key did not expire")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestJetStreamRuntimeStateRequestLease(t *testing.T) {
	ctx, state := newIntegrationRuntimeState(t)
	const workerTTL = 2 * time.Second

	const requestID = "request-a"
	claimed, claimErr := state.claimRequest(ctx, requestID, "control-a", workerTTL)
	if claimErr != nil || !claimed {
		t.Fatalf("claim request = %v, %v", claimed, claimErr)
	}
	time.Sleep(1200 * time.Millisecond)
	renewed, renewErr := state.renewRequest(ctx, requestID, "control-a", workerTTL)
	if renewErr != nil || !renewed {
		t.Fatalf("renew request = %v, %v", renewed, renewErr)
	}
	time.Sleep(1200 * time.Millisecond)
	owner, found, ownerErr := state.requestOwner(ctx, requestID)
	if ownerErr != nil || !found || owner != "control-a" {
		t.Fatalf("request owner after renewal = %q, %v, %v", owner, found, ownerErr)
	}
	expiresBy := time.Now().Add(3 * time.Second)
	for {
		_, found, ownerErr = state.requestOwner(ctx, requestID)
		if ownerErr != nil {
			t.Fatal(ownerErr)
		}
		if !found {
			break
		}
		if time.Now().After(expiresBy) {
			t.Fatal("JetStream KV request key did not expire")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
