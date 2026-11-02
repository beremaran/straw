package control

import (
	"reflect"
	"testing"
)

const (
	excludedCandidateWorkerA = "candidate-source-a"
	excludedCandidateWorker  = "candidate-source-excluded"
	excludedCandidateWorkerC = "candidate-source-c"
)

type testCandidateSource struct {
	candidates []PoolCandidate
}

func (s testCandidateSource) CandidatesForPool(string) []PoolCandidate {
	return s.candidates
}

func (s testCandidateSource) RecordFailure(string) {}

func TestExcludeWorkersCandidatesForPoolDoesNotModifySourceCandidates(t *testing.T) {
	sourceCandidates := []PoolCandidate{
		{WorkerID: excludedCandidateWorkerA},
		{WorkerID: excludedCandidateWorker},
		{WorkerID: excludedCandidateWorkerC},
	}

	got := (excludeWorkers{
		base:     testCandidateSource{candidates: sourceCandidates},
		workerID: excludedCandidateWorker,
	}).CandidatesForPool("pool")

	want := []PoolCandidate{{WorkerID: excludedCandidateWorkerA}, {WorkerID: excludedCandidateWorkerC}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CandidatesForPool() = %+v, want %+v", got, want)
	}
	if wantSource := []PoolCandidate{
		{WorkerID: excludedCandidateWorkerA},
		{WorkerID: excludedCandidateWorker},
		{WorkerID: excludedCandidateWorkerC},
	}; !reflect.DeepEqual(sourceCandidates, wantSource) {
		t.Fatalf("source candidates = %+v, want unchanged %+v", sourceCandidates, wantSource)
	}
}
