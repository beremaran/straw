package egress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
	"syscall"

	"golang.org/x/net/http2"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type executionError struct {
	code           strawpb.ErrorCode
	fact           string
	timeoutType    strawpb.TimeoutType
	upstreamStatus *uint32
}

func (e *executionError) Error() string {
	return fmt.Sprintf("%s: %s", e.code, e.fact)
}

func executorFailure(code strawpb.ErrorCode, fact string) *executionError {
	return &executionError{code: code, fact: fact}
}

func timeoutFailure() *executionError {
	return &executionError{
		code:        strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED,
		fact:        deadlineExceededFact,
		timeoutType: strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT,
	}
}

func mapHTTPError(ctx context.Context, err error) *executionError {
	var failure *executionError
	if errors.As(err, &failure) {
		return failure
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return timeoutFailure()
	}

	if errors.Is(ctx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_CANCELLED, requestCancelledFact)
	}

	return mapHTTPErrorOther(err)
}

func mapHTTPErrorOther(err error) *executionError {
	if h2Err, ok := mapHTTP2Error(err); ok {
		return h2Err
	}

	if errors.Is(err, syscall.ECONNREFUSED) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED, tcpRefusedFact)
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, upstreamResetFact)
	}

	if looksLikeTLSError(err) {
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE, tlsHandshakeFailedFact)
	}

	return executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, executorInternalFact)
}

func mapHTTP2Error(err error) (*executionError, bool) {
	var streamErr http2.StreamError
	if errors.As(err, &streamErr) {
		return mapHTTP2StreamError(streamErr.Code), true
	}

	s := strings.ToLower(err.Error())
	if strings.Contains(s, "http2") && strings.Contains(s, "stream") {
		if strings.Contains(s, "refused_stream") {
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "upstream_reset"), true
		}

		if strings.Contains(s, "http_1_1_required") {
			return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "http_1_1_required"), true
		}
	}

	return nil, false
}

func mapHTTP2StreamError(code http2.ErrCode) *executionError {
	switch code {
	case http2.ErrCodeConnect:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED, "upstream_connection_refused")
	case http2.ErrCodeInadequateSecurity:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE, "upstream_tls_failure")
	case http2.ErrCodeEnhanceYourCalm:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "enhance_your_calm")
	case http2.ErrCodeHTTP11Required:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "http_1_1_required")
	case http2.ErrCodeNo,
		http2.ErrCodeProtocol,
		http2.ErrCodeInternal,
		http2.ErrCodeFlowControl,
		http2.ErrCodeSettingsTimeout,
		http2.ErrCodeStreamClosed,
		http2.ErrCodeFrameSize,
		http2.ErrCodeRefusedStream,
		http2.ErrCodeCancel,
		http2.ErrCodeCompression:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "upstream_reset")
	default:
		return executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, "upstream_reset")
	}
}

func looksLikeTLSError(err error) bool {
	s := strings.ToLower(err.Error())

	return strings.Contains(s, "tls") || strings.Contains(s, "certificate")
}

func netIPAddr(ip net.IPAddr) (netip.Addr, bool) {
	if v4 := ip.IP.To4(); v4 != nil {
		addr, ok := netip.AddrFromSlice(v4)

		return addr, ok
	}

	addr, ok := netip.AddrFromSlice(ip.IP)

	return addr, ok
}
