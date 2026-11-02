package egress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"

	"golang.org/x/net/http/httpguts"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const headerContentLength = "content-length"

func validateStart(start *strawpb.RequestStart, mode strawpb.RequestMode) *executionError {
	err := validateRequestStart(start)
	if err != nil {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	if mode == strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL {
		failure := validateRequestMethod(start, true)
		if failure != nil {
			return failure
		}
	}

	if start.GetDestinationPolicy().GetRedirectPolicy() != strawpb.RedirectPolicy_REDIRECT_POLICY_UNSPECIFIED {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	failure := validateDestinationResolutionMode(start)
	if failure != nil {
		return failure
	}

	return validateModeFields(start, mode)
}

// validateModeFields applies the rules that differ between decoded HTTP and raw
// tunnel starts. An unknown mode fails closed.
func validateModeFields(start *strawpb.RequestStart, mode strawpb.RequestMode) *executionError {
	switch mode {
	case strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP:
		return validateRequestMethod(start, false)
	case strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL:
		return validateTunnelStartFields(start)
	case strawpb.RequestMode_REQUEST_MODE_UNSPECIFIED:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	default:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}
}

func validateRequestMethod(start *strawpb.RequestStart, wantConnect bool) *executionError {
	if strings.EqualFold(start.GetMethod(), http.MethodConnect) != wantConnect {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	return nil
}

func validateDestinationResolutionMode(start *strawpb.RequestStart) *executionError {
	mode := start.GetDestinationPolicy().GetResolutionMode()
	if mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL && mode != strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED, unsupportedModeFact)
	}

	return nil
}

func validateTunnelStartFields(start *strawpb.RequestStart) *executionError {
	if start.GetFingerprintInstruction().GetProfileName() != "" {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT, unsupportedFingerprint)
	}

	if len(start.GetInjectionOperations()) != 0 || len(start.GetHeaders()) != 0 {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	return nil
}

var errInvalidWireRequest = errors.New("invalid wire request")

func validateRequestStart(start *strawpb.RequestStart) error {
	if start == nil || start.GetDestinationPolicy() == nil {
		return errInvalidWireRequest
	}

	policy := start.GetDestinationPolicy()
	if !validServerDestinationPolicy(policy) {
		return errInvalidWireRequest
	}

	remote := policy.GetResolutionMode() == strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
	if remote != (start.GetUpstreamProxy() != nil) {
		return errInvalidWireRequest
	}

	if remote && !validServerWireProxyInstruction(start.GetUpstreamProxy()) {
		return errInvalidWireRequest
	}

	return nil
}

func validServerDestinationPolicy(policy *strawpb.DestinationPolicy) bool {
	if _, ok := strawpb.SniHostMismatchPolicy_name[int32(policy.GetSniHostMismatchPolicy())]; !ok {
		return false
	}

	if _, ok := strawpb.RedirectPolicy_name[int32(policy.GetRedirectPolicy())]; !ok {
		return false
	}

	if _, ok := strawpb.DestinationResolutionMode_name[int32(policy.GetResolutionMode())]; !ok {
		return false
	}

	return true
}

func validServerWireProxyInstruction(instruction *strawpb.UpstreamProxyInstruction) bool {
	if instruction == nil || !ValidUpstreamProxyID(instruction.GetUpstreamProxyId()) {
		return false
	}

	if sessionID := instruction.GetProviderSessionId(); sessionID != "" && !validServerProviderSessionID(sessionID) {
		return false
	}

	if country := instruction.GetCountry(); country != "" && !validUpstreamProxyCountry(country) {
		return false
	}

	return validUpstreamProxyText(instruction.GetRegion()) && validUpstreamProxyText(instruction.GetIpType())
}

// ValidUpstreamProxyID reports whether an upstream proxy identifier uses the
// server's bounded ASCII identifier format.
func ValidUpstreamProxyID(value string) bool {
	if len(value) == 0 || len(value) > maxUpstreamProxyIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-", rune(c)) {
			return false
		}
	}

	return true
}

func validServerProviderSessionID(value string) bool {
	if len(value) != serverProviderSessionIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("0123456789abcdef", rune(c)) {
			return false
		}
	}

	return true
}

type outboundRequest struct {
	request     *http.Request
	headerOrder []string
}

func buildOutboundRequest(ctx context.Context, start *strawpb.RequestStart, body []byte) (outboundRequest, *executionError) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, start.GetMethod(), start.GetUrl(), reader)
	if err != nil {
		return outboundRequest{}, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	order := make([]string, 0, len(start.GetHeaders())+len(start.GetInjectionOperations()))
	for _, h := range start.GetHeaders() {
		if !safeOutboundHeader(h.GetName(), h.GetValue()) {
			return outboundRequest{}, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, injectionFactFailed)
		}

		req.Header.Add(h.GetName(), string(h.GetValue()))
		appendOutboundHeaderOrder(&order, h.GetName())
	}

	failure := applyInjection(req.Header, &order, start.GetInjectionOperations())
	if failure != nil {
		return outboundRequest{}, failure
	}

	return outboundRequest{request: req, headerOrder: order}, nil
}

func applyInjection(headers http.Header, order *[]string, ops []*strawpb.InjectionOperation) *executionError {
	seenSet := map[string]struct{}{}

	for _, op := range ops {
		name := op.GetHeaderName()
		if !safeOutboundHeader(name, op.GetValue()) {
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, injectionFactFailed)
		}

		key := strings.ToLower(name)

		switch op.GetOp() {
		case opSet:
			if _, ok := seenSet[key]; ok {
				return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, injectionFactFailed)
			}

			seenSet[key] = struct{}{}

			headers.Set(name, string(op.GetValue()))
			appendOutboundHeaderOrder(order, name)
		case opAppend:
			headers.Add(name, string(op.GetValue()))
			appendOutboundHeaderOrder(order, name)
		case opRemove:
			headers.Del(name)
			removeOutboundHeaderOrder(order, key)
		case strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_UNSPECIFIED:
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, injectionFactFailed)
		default:
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, injectionFactFailed)
		}
	}

	return nil
}

func appendOutboundHeaderOrder(order *[]string, name string) {
	name = strings.ToLower(name)
	if slices.Contains(*order, name) {
		return
	}

	*order = append(*order, name)
}

func removeOutboundHeaderOrder(order *[]string, name string) {
	filtered := (*order)[:0]
	for _, existing := range *order {
		if existing != name {
			filtered = append(filtered, existing)
		}
	}

	*order = filtered
}

func safeOutboundHeader(name string, value []byte) bool {
	if !httpguts.ValidHeaderFieldName(name) {
		return false
	}

	if deniedHeader(name) {
		return false
	}

	return httpguts.ValidHeaderFieldValue(string(value))
}

func deniedHeader(name string) bool {
	switch strings.ToLower(name) {
	case "host", headerContentLength, "transfer-encoding", "connection", "proxy-authorization":
		return true
	default:
		return strings.HasPrefix(strings.ToLower(name), "x-straw-")
	}
}

func responseHeaders(headers http.Header) []*strawpb.Header {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}

	sort.Strings(names)

	out := make([]*strawpb.Header, 0, len(headers))
	for _, name := range names {
		for _, value := range headers.Values(name) {
			out = append(out, &strawpb.Header{Name: name, Value: []byte(value)})
		}
	}

	return out
}
