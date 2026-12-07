package egress

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"unicode"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	payloadSafetyMargin = 64 * 1024

	ProtocolMajor uint32 = 1

	ProtocolMinor uint32 = 2
)

var (
	errNilEnvelope                = errors.New("marshal envelope: nil")
	errSubjectTokenRequired       = errors.New("subject token is required")
	errSubjectTokenUnsafe         = errors.New("subject token contains unsafe character")
	errUnsupportedStreamDirection = errors.New("unsupported stream direction")
	errMaxPayloadTooSmall         = errors.New("nats max payload must exceed safety margin")
	errFrameBodyLimitTooLarge     = errors.New("configured frame/body limit exceeds nats max payload")
	errNATSServersRequired        = errors.New("nats servers are required")
	errNATSServerEmpty            = errors.New("nats server is empty")
	errUnsupportedExecutorType    = errors.New("unsupported executor type")
	errUnsupportedIngressMode     = errors.New("unsupported ingress mode")
)

type Executor interface {
	Execute(ctx context.Context, start *strawpb.RequestStart, body []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame
}

type DeploymentExecutor interface {
	ExecuteWithDeployment(ctx context.Context, deploymentID string, start *strawpb.RequestStart, body []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame
}

type BodyRefResolver interface {
	DownloadBodyRef(ctx context.Context, frame *strawpb.BodyRefFrame) ([]byte, *strawpb.ErrorFrame)
}

type TunnelOpener interface {
	OpenTunnel(ctx context.Context, start *strawpb.RequestStart) (net.Conn, TunnelTarget, *strawpb.ErrorFrame)
}

type TunnelTarget struct {
	Host            string
	Port            uint32
	UpstreamProxyID string
}

type Identity struct {
	WorkerID     string
	ExecutorType string
}

type Capabilities struct {
	AllowedPools                 []*strawpb.RegisterRequest_PoolRef
	Tags                         []string
	Countries                    []string
	Regions                      []string
	IPTypes                      []string
	SupportedIngressModes        []string
	SupportedFingerprintProfiles []string
	MaxConcurrency               uint32
	InitialDraining              bool
}

type Capacity struct {
	Draining       bool
	ActiveRequests uint32
	MaxConcurrency uint32

	SupportedModes []strawpb.RequestMode
}

type HeartbeatArgs struct {
	Identity          Identity
	SessionID         string
	Health            strawpb.WorkerHealth
	ActiveRequests    uint32
	AvailableCapacity uint32
	MaxConcurrency    uint32
	Draining          bool
}

type StreamDirection string

const (
	DirectionControlToExecutor StreamDirection = "c2e"

	DirectionExecutorToControl StreamDirection = "e2c"
)

func BuildRegisterRequest(id Identity, caps Capabilities) (*strawpb.RegisterRequest, error) {
	executorType, ok := executorType(id.ExecutorType)
	if !ok {
		return nil, fmt.Errorf("%w %q", errUnsupportedExecutorType, id.ExecutorType)
	}

	modes, ok := ingressModes(caps.SupportedIngressModes)
	if !ok {
		return nil, errUnsupportedIngressMode
	}

	pools := caps.AllowedPools
	if slices.Contains(pools, nil) {
		pools = slices.Clone(pools)
		for i, pool := range pools {
			if pool == nil {
				pools[i] = &strawpb.RegisterRequest_PoolRef{}
			}
		}
	}

	req := &strawpb.RegisterRequest{
		WorkerId:                     id.WorkerID,
		ExecutorType:                 executorType,
		AllowedPools:                 pools,
		Tags:                         caps.Tags,
		Countries:                    caps.Countries,
		Regions:                      caps.Regions,
		IpTypes:                      caps.IPTypes,
		SupportedIngressModes:        modes,
		SupportedFingerprintProfiles: slices.Clone(caps.SupportedFingerprintProfiles),
		MaxConcurrency:               caps.MaxConcurrency,
		InitialDraining:              caps.InitialDraining,
	}

	return req, nil
}

func executorType(value string) (strawpb.ExecutorType, bool) {
	executor, ok := ExecutorTypeFromREST[value]

	return executor, ok
}

func ingressModes(values []string) ([]strawpb.IngressMode, bool) {
	modes := make([]strawpb.IngressMode, 0, len(values))
	for _, value := range values {
		mode, ok := IngressModeFromREST[value]
		if !ok {
			return nil, false
		}

		modes = append(modes, mode)
	}

	return modes, true
}

func BuildHeartbeat(args HeartbeatArgs) *strawpb.HeartbeatRequest {
	return &strawpb.HeartbeatRequest{
		WorkerId:          args.Identity.WorkerID,
		SessionId:         args.SessionID,
		Health:            args.Health,
		ActiveRequests:    args.ActiveRequests,
		AvailableCapacity: args.AvailableCapacity,
		MaxConcurrency:    args.MaxConcurrency,
		Draining:          args.Draining,
	}
}

func (id Identity) InboxPrefix() (string, error) {
	return WorkerInboxPrefix(id.WorkerID)
}

func (c Capacity) hasCapacity() bool {
	if c.MaxConcurrency == 0 {
		return true
	}

	return c.ActiveRequests < c.MaxConcurrency
}

func (c Capacity) supportsMode(mode strawpb.RequestMode) bool {
	if len(c.SupportedModes) == 0 {
		return true
	}

	return slices.Contains(c.SupportedModes, mode)
}

func EvaluateAssignment(req *strawpb.AssignRequest, capacity Capacity) strawpb.AssignAckCode {
	if ValidateAssignRequest(req) != nil {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_ERROR
	}

	if capacity.Draining {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_DRAINING
	}

	if !capacity.supportsMode(req.GetMode()) {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_UNSUPPORTED
	}

	if !capacity.hasCapacity() {
		return strawpb.AssignAckCode_ASSIGN_ACK_CODE_REJECTED_CAPACITY
	}

	return strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED
}

func RegistrationSubject() string { return "straw.v1.control.register" }

func HeartbeatSubject() string { return "straw.v1.control.heartbeat" }

func ControlInboxPrefix() string { return "_INBOX.ctl" }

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

func ValidateMaxPayload(maxPayloadBytes *uint64, maxFrameDataBytes, maxInlineRequestBodyBytes, maxInlineResponseBodyBytes uint64) error {
	if maxPayloadBytes == nil {
		return nil
	}

	if *maxPayloadBytes <= payloadSafetyMargin {
		return fmt.Errorf("%w: %d <= %d", errMaxPayloadTooSmall, *maxPayloadBytes, payloadSafetyMargin)
	}

	limit := max(maxInlineRequestBodyBytes, maxFrameDataBytes)

	limit = max(limit, maxInlineResponseBodyBytes)
	if limit > *maxPayloadBytes-payloadSafetyMargin {
		return fmt.Errorf("%w: %d > %d - %d safety margin", errFrameBodyLimitTooLarge, limit, *maxPayloadBytes, payloadSafetyMargin)
	}

	return nil
}

func ValidateServers(servers []string) error {
	if len(servers) == 0 {
		return errNATSServersRequired
	}

	for i, server := range servers {
		if strings.TrimSpace(server) == "" {
			return fmt.Errorf("%w: %d", errNATSServerEmpty, i)
		}
	}

	return nil
}

func MarshalEnvelope(env *strawpb.Envelope) ([]byte, error) {
	if env == nil {
		return nil, errNilEnvelope
	}

	raw, err := proto.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("marshal envelope: %w", err)
	}

	return raw, nil
}

func UnmarshalEnvelope(raw []byte) (*strawpb.Envelope, error) {
	env := &strawpb.Envelope{}

	err := proto.Unmarshal(raw, env)
	if err != nil {
		return nil, fmt.Errorf("unmarshal envelope: %w", err)
	}

	return env, nil
}
