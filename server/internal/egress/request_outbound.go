package egress

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"

	"golang.org/x/net/http/httpguts"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

func validServerDestinationPolicy(policy *strawpb.DestinationPolicy) bool {
	if _, ok := strawpb.DestinationResolutionMode_name[int32(policy.GetResolutionMode())]; !ok {
		return false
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
	if !netpolicy.InboundHeaderAllowed(name) {
		return false
	}

	return httpguts.ValidHeaderFieldValue(string(value))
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
