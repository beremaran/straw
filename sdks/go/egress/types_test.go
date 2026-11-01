package egress

import (
	"slices"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	testUpstreamProxyID = "proxy-1"
)

const sdkTypesTestChrome120 = "chrome_120"

const (
	testWorker1 = "worker-1"
	testTenantA = "ten_a"
	testPool1   = "pool_1"
)

func TestBuildRegisterRequestCarriesCapabilities(t *testing.T) {
	t.Parallel()

	poolRef := &strawpb.RegisterRequest_PoolRef{DeploymentId: testTenantA, PoolId: testPool1, UpstreamProxyId: testUpstreamProxyID}
	req, err := BuildRegisterRequest(
		Identity{WorkerID: testWorker1, ExecutorType: executorTypeEgress},
		Capabilities{
			AllowedPools:          []*strawpb.RegisterRequest_PoolRef{poolRef, nil},
			Tags:                  []string{"local"},
			Countries:             []string{"AU"},
			Regions:               []string{"wa"},
			IPTypes:               []string{"datacenter"},
			SupportedIngressModes: []string{"rest"},
			MaxConcurrency:        4,
			SoftwareVersion:       "test",
			InitialDraining:       true,
		},
	)
	if err != nil {
		t.Fatalf("BuildRegisterRequest: %v", err)
	}

	if req.GetProtocolMajor() != ProtocolMajor {
		t.Fatalf("protocol major = %d, want %d", req.GetProtocolMajor(), ProtocolMajor)
	}
	if !slices.Equal(req.GetCountries(), []string{"AU"}) || req.GetMaxConcurrency() != 4 || !req.GetInitialDraining() {
		t.Fatalf("capabilities not copied into RegisterRequest: %+v", req)
	}
	if got := req.GetAllowedPools()[0].GetUpstreamProxyId(); got != testUpstreamProxyID {
		t.Fatalf("upstream proxy id = %q, want proxy-1", got)
	}
	if req.GetAllowedPools()[0] != poolRef {
		t.Fatal("allowed pool reference was copied")
	}
	if req.GetAllowedPools()[1] == nil || req.GetAllowedPools()[1].GetPoolId() != "" {
		t.Fatalf("nil allowed pool reference = %v, want an empty reference", req.GetAllowedPools()[1])
	}
	if req.GetExecutorType() != strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS || !slices.Equal(req.GetSupportedIngressModes(), []strawpb.IngressMode{strawpb.IngressMode_INGRESS_MODE_REST}) {
		t.Fatalf("typed capabilities = executor %v, ingress %v", req.GetExecutorType(), req.GetSupportedIngressModes())
	}
}

func TestBuildRegisterRequestCopiesFingerprintProfiles(t *testing.T) {
	t.Parallel()

	profiles := []string{sdkTypesTestChrome120}
	req, err := BuildRegisterRequest(
		Identity{WorkerID: testWorker1, ExecutorType: executorTypeEgress},
		Capabilities{SupportedFingerprintProfiles: profiles},
	)
	if err != nil {
		t.Fatalf("BuildRegisterRequest: %v", err)
	}

	profiles[0] = "mutated_after_build"
	if got := req.GetSupportedFingerprintProfiles(); !slices.Equal(got, []string{sdkTypesTestChrome120}) {
		t.Fatalf("supported fingerprint profiles = %v, want copied [chrome_120]", got)
	}
	if req.GetProtocolMinor() != ProtocolMinor {
		t.Fatalf("protocol minor = %d, want %d", req.GetProtocolMinor(), ProtocolMinor)
	}
}

func TestBuildRegisterRequestRejectsUnknownCapabilityLabels(t *testing.T) {
	t.Parallel()

	_, executorErr := BuildRegisterRequest(Identity{WorkerID: testWorker1, ExecutorType: "http"}, Capabilities{})
	if executorErr == nil {
		t.Fatal("unknown executor type accepted")
	}
	_, ingressErr := BuildRegisterRequest(Identity{WorkerID: testWorker1, ExecutorType: executorTypeEgress}, Capabilities{SupportedIngressModes: []string{"mitm"}})
	if ingressErr == nil {
		t.Fatal("unknown ingress mode accepted")
	}
}

func TestBuildHeartbeat(t *testing.T) {
	t.Parallel()

	args := HeartbeatArgs{
		Identity:          Identity{WorkerID: testWorker1},
		SessionID:         "sess_1",
		Health:            strawpb.WorkerHealth_WORKER_HEALTH_READY,
		ActiveRequests:    2,
		AvailableCapacity: 6,
		MaxConcurrency:    8,
		Draining:          true,
	}
	hb := BuildHeartbeat(args)
	if hb.GetWorkerId() != testWorker1 || hb.GetSessionId() != "sess_1" || hb.GetHealth() != strawpb.WorkerHealth_WORKER_HEALTH_READY {
		t.Fatalf("heartbeat = %+v, unexpected identity/session/health", hb)
	}
	if hb.GetActiveRequests() != 2 || hb.GetAvailableCapacity() != 6 || hb.GetMaxConcurrency() != 8 || !hb.GetDraining() {
		t.Fatalf("heartbeat capacity fields = %+v", hb)
	}
	if hb.GetWorkerTimestampMs() == 0 {
		t.Fatal("worker timestamp not set")
	}
}

func TestEvaluateAssignmentPrecedence(t *testing.T) {
	t.Parallel()

	req := &strawpb.AssignRequest{Mode: strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP}
	if got := EvaluateAssignment(req, Capacity{Draining: true}); got != strawpb.AssignAckCode_ASSIGN_ACK_REJECTED_DRAINING {
		t.Fatalf("draining decision = %v, want rejected_draining", got)
	}
	if got := EvaluateAssignment(req, Capacity{SupportedModes: []strawpb.RequestMode{strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL}}); got != strawpb.AssignAckCode_ASSIGN_ACK_REJECTED_UNSUPPORTED {
		t.Fatalf("mode decision = %v, want rejected_unsupported", got)
	}
	if got := EvaluateAssignment(req, Capacity{MaxConcurrency: 1, ActiveRequests: 1}); got != strawpb.AssignAckCode_ASSIGN_ACK_REJECTED_CAPACITY {
		t.Fatalf("capacity decision = %v, want rejected_capacity", got)
	}
	if got := EvaluateAssignment(req, Capacity{}); got != strawpb.AssignAckCode_ASSIGN_ACK_ACCEPTED {
		t.Fatalf("accept decision = %v, want accepted", got)
	}
}

func TestSubjectsValidateSafeTokens(t *testing.T) {
	t.Parallel()

	assign, err := AssignmentSubject("worker-1", "sess_1")
	if err != nil {
		t.Fatalf("AssignmentSubject: %v", err)
	}
	if assign != "straw.v1.executor.worker-1.sess_1.assign" {
		t.Fatalf("assignment subject = %q", assign)
	}

	stream, err := StreamSubject("req_1", "worker-1", "sess_1", DirectionExecutorToControl)
	if err != nil {
		t.Fatalf("StreamSubject: %v", err)
	}
	if stream != "straw.v1.req.req_1.worker-1.sess_1.e2c" {
		t.Fatalf("stream subject = %q", stream)
	}

	_, err = StreamSubject("bad.token", "worker-1", "sess_1", DirectionExecutorToControl)
	if err == nil {
		t.Fatal("StreamSubject accepted unsafe request token")
	}

	_, err = (Identity{WorkerID: "bad.token"}).InboxPrefix()
	if err == nil {
		t.Fatal("InboxPrefix accepted unsafe worker token")
	}
}

func TestValidateMaxPayload(t *testing.T) {
	t.Parallel()

	maxPayload := uint64(1_120_000)
	err := ValidateMaxPayload(&maxPayload, 1_048_576, 1_000_000, 1_000_000)
	if err != nil {
		t.Fatalf("ValidateMaxPayload() error = %v", err)
	}
	tooSmall := uint64(1_100_000)
	err = ValidateMaxPayload(&tooSmall, 1_048_576, 1_000_000, 1_000_000)
	if err == nil {
		t.Fatal("ValidateMaxPayload() = nil, want error")
	}
}

func TestValidateServersRejectsWhitespaceOnly(t *testing.T) {
	t.Parallel()

	for _, server := range []string{"", " \t\n"} {
		err := ValidateServers([]string{server})
		if err == nil {
			t.Fatalf("ValidateServers(%q) = nil, want error", server)
		}
	}
}

func TestValidateServersAcceptsConfiguredListAndRejectsEmptyList(t *testing.T) {
	t.Parallel()

	err := ValidateServers([]string{"nats://nats:4222"})
	if err != nil {
		t.Fatalf("ValidateServers() error = %v", err)
	}

	err = ValidateServers(nil)
	if err == nil {
		t.Fatal("ValidateServers(nil) = nil, want error")
	}
}

func TestEnvelopeRoundTrip(t *testing.T) {
	t.Parallel()

	env := &strawpb.Envelope{
		RequestId:      "req_1",
		DeploymentId:   testTenantA,
		TraceId:        "trace_1",
		ProtocolMajor:  ProtocolMajor,
		Attempt:        1,
		DeadlineUnixMs: 12345,
		Payload: &strawpb.Envelope_StreamFrame{
			StreamFrame: &strawpb.StreamFrame{
				StreamSeq: 1,
				Attempt:   1,
				Payload: &strawpb.StreamFrame_Data{
					Data: &strawpb.DataFrame{Offset: 0, Data: []byte("hello")},
				},
			},
		},
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		t.Fatalf("MarshalEnvelope: %v", err)
	}
	got, err := UnmarshalEnvelope(raw)
	if err != nil {
		t.Fatalf("UnmarshalEnvelope: %v", err)
	}
	if got.GetRequestId() != env.GetRequestId() || string(got.GetStreamFrame().GetData().GetData()) != "hello" {
		t.Fatalf("round trip = %+v, want request/data preserved", got)
	}
	_, err = MarshalEnvelope(nil)
	if err == nil {
		t.Fatal("MarshalEnvelope(nil) succeeded")
	}
}
