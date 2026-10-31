package control

import (
	"reflect"
	"testing"
)

type testCandidateSource struct {
	candidates []PoolCandidate
}

func (s testCandidateSource) CandidatesForPool(_, _ string) []PoolCandidate {
	return s.candidates
}

func TestExcludeWorkersCandidatesForPoolDoesNotModifySourceCandidates(t *testing.T) {
	sourceCandidates := []PoolCandidate{
		{WorkerID: "worker-a"},
		{WorkerID: "worker-excluded"},
		{WorkerID: "worker-c"},
	}

	got := (excludeWorkers{
		base:     testCandidateSource{candidates: sourceCandidates},
		workerID: "worker-excluded",
	}).CandidatesForPool("deployment", "pool")

	want := []PoolCandidate{{WorkerID: "worker-a"}, {WorkerID: "worker-c"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CandidatesForPool() = %+v, want %+v", got, want)
	}
	if wantSource := []PoolCandidate{
		{WorkerID: "worker-a"},
		{WorkerID: "worker-excluded"},
		{WorkerID: "worker-c"},
	}; !reflect.DeepEqual(sourceCandidates, wantSource) {
		t.Fatalf("source candidates = %+v, want unchanged %+v", sourceCandidates, wantSource)
	}
}
