package control

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func (d *DefaultRequestDispatcher) assignRequest(in DispatchInput) *strawpb.AssignRequest {
	return &strawpb.AssignRequest{
		Mode:                       requestMode(in.Request),
		ExpectedUploadBytes:        expectedUploadBytes(in.Request),
		InitialUploadCreditBytes:   defaultInitialStreamCredit,
		InitialDownloadCreditBytes: defaultInitialStreamCredit,
	}
}

func requestMode(req *ValidatedRequest) strawpb.RequestMode {
	if req != nil && req.IngressType == IngressTypeConnect {
		return strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL
	}

	return strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP
}

func expectedUploadBytes(req *ValidatedRequest) int64 {
	if req != nil && req.IngressType == IngressTypeConnect {
		return 0
	}

	if req != nil && req.BodyReader != nil {
		return req.BodySizeBytes
	}

	if req != nil && req.BodyRef != nil {
		return req.BodySizeBytes
	}

	return int64(len(req.BodyData))
}

func (d *DefaultRequestDispatcher) deadline(req *ValidatedRequest, snapshot *cachedSnapshot) time.Time {
	timeoutMs := req.TimeoutMs
	if timeoutMs == 0 {
		timeoutMs = resolveRequestTimeoutMs(d.opts.MaxTimeoutMs, snapshot.config.DefaultTimeoutMs)
	}

	if timeoutMs > maxTimeoutDurationMs {
		timeoutMs = maxTimeoutDurationMs
	}

	return time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
}

func resolveRequestTimeoutMs(staticMax, deploymentDefault uint64) uint64 {
	if deploymentDefault == 0 {
		deploymentDefault = defaultRequestTimeoutMS
	}

	if staticMax != 0 && deploymentDefault > staticMax {
		return staticMax
	}

	return deploymentDefault
}

func timeoutTypeName(t strawpb.TimeoutType) string {
	name := strings.TrimPrefix(t.String(), "TIMEOUT_TYPE_")
	name = strings.ToLower(name)

	return name
}

func wireFingerprint(profile string) string {
	if profile == baselineFingerprintProfileName {
		return ""
	}

	return profile
}

func headersToProto(headers []HeaderPair) ([]*strawpb.Header, error) {
	out := make([]*strawpb.Header, 0, len(headers))
	for _, h := range headers {
		value, err := base64.StdEncoding.DecodeString(h.Value)
		if err != nil {
			return nil, fmt.Errorf("decode header %q value: %w", h.Name, err)
		}

		out = append(out, &strawpb.Header{Name: h.Name, Value: value})
	}

	return out, nil
}

func headersFromProto(headers []*strawpb.Header) []HeaderPair {
	out := make([]HeaderPair, 0, len(headers))
	for _, h := range headers {
		out = append(out, HeaderPair{Name: h.GetName(), Value: base64.StdEncoding.EncodeToString(h.GetValue())})
	}

	return out
}

func decodeDispatchFrame(raw []byte, protocolMinor uint32) *strawpb.StreamFrame {
	env, err := egressproto.UnmarshalEnvelope(raw)
	if err != nil || env.GetProtocolMajor() != egressproto.ProtocolMajor || env.GetAttempt() != defaultRequestAttempt || !dispatchEnvelopeMinorCompatible(env.GetProtocolMinor(), protocolMinor) {
		return nil
	}

	return env.GetStreamFrame()
}

func dispatchEnvelopeMinorCompatible(actual, negotiated uint32) bool {
	return actual == negotiated || actual == 0 && negotiated == 1
}

func millisSince(start, end time.Time) int64 {
	return end.Sub(start).Milliseconds()
}
