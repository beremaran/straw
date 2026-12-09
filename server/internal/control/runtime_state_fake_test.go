package control

import (
	"context"
	"maps"
	"strings"
	"sync"
	"time"
)

type fakeRuntimeState struct {
	mu        sync.Mutex
	sessions  map[string]workerSession
	failures  map[string][]time.Time
	cooldowns map[string]time.Time
	owners    map[string]string
	sticky    map[string]string
}

func newFakeRuntimeState() *fakeRuntimeState {
	return &fakeRuntimeState{sessions: make(map[string]workerSession), failures: make(map[string][]time.Time), cooldowns: make(map[string]time.Time), owners: make(map[string]string), sticky: make(map[string]string)}
}
func (f *fakeRuntimeState) Ping(context.Context) error { return nil }
func (f *fakeRuntimeState) putWorker(_ context.Context, id string, w workerSession, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[id] = w

	return nil
}

func (f *fakeRuntimeState) worker(_ context.Context, id string) (workerSession, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w, ok := f.sessions[id]

	return w, ok, nil
}

func (f *fakeRuntimeState) heartbeatWorker(_ context.Context, id, session string, w workerSession, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, ok := f.sessions[id]
	if !ok || old.SessionID != session {
		return false, nil
	}
	f.sessions[id] = w

	return true, nil
}

func (f *fakeRuntimeState) workers(context.Context) (map[string]workerSession, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]workerSession, len(f.sessions))
	maps.Copy(out, f.sessions)

	return out, nil
}

func (f *fakeRuntimeState) recordWorkerFailure(_ context.Context, id string, timings WorkerTimings) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	worker, exists := f.sessions[id]
	if !exists {
		return nil
	}
	now := time.Now()
	key := id + "\x00" + worker.SessionID
	cutoff := now.Add(-timings.CooldownWindow)
	kept := f.failures[key][:0]
	for _, failure := range f.failures[key] {
		if failure.After(cutoff) {
			kept = append(kept, failure)
		}
	}
	kept = append(kept, now)
	f.failures[key] = kept
	if len(kept) >= timings.CooldownFailureCount {
		f.cooldowns[key] = now.Add(timings.CooldownDuration)
		delete(f.failures, key)
	}

	return nil
}

func (f *fakeRuntimeState) workerCoolingDown(_ context.Context, id, sessionID string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return time.Now().Before(f.cooldowns[id+"\x00"+sessionID]), nil
}

func (f *fakeRuntimeState) getSticky(_ context.Context, session string) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	worker, ok := f.sticky[session]

	return worker, ok, nil
}

func (f *fakeRuntimeState) setSticky(_ context.Context, session, worker string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sticky[session] = worker

	return nil
}

func (f *fakeRuntimeState) claimRequest(_ context.Context, requestID, owner string, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.owners[requestID]; exists {
		return false, nil
	}
	f.owners[requestID] = owner

	return true, nil
}

func (f *fakeRuntimeState) renewRequest(context.Context, string, string, time.Duration) (bool, error) {
	return true, nil
}

func (f *fakeRuntimeState) releaseRequest(_ context.Context, requestID, owner string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, ok := f.owners[requestID]
	if ok && strings.HasPrefix(value, owner+"|") {
		delete(f.owners, requestID)
	}

	return nil
}
func (f *fakeRuntimeState) requests(context.Context) ([]InFlightRequest, error) { return nil, nil }
func (f *fakeRuntimeState) requestOwner(_ context.Context, requestID string) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, ok := f.owners[requestID]
	owner, _, _ := strings.Cut(value, "|")

	return owner, ok, nil
}

type recordingPublisher struct {
	subject string
	data    []byte
}

func (p *recordingPublisher) Publish(subject string, data []byte) error {
	p.subject = subject
	p.data = append([]byte(nil), data...)

	return nil
}

func (f *fakeRuntimeState) touchInstance(context.Context, string, string, time.Duration) error {
	return nil
}
