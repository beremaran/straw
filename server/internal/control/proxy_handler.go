package control

import (
	"errors"
	"net/http"

	"github.com/beremaran/straw/server/internal/logging"
)

type ProxyHandler struct {
	maxRequestBodyBytes uint64
	authenticator       *Authenticator
	rawDispatcher       RawResponseDispatcher
	tunnelDispatcher    TunnelDispatcher
}

var errProxyHandlerDependencies = errors.New("proxy handler dependencies are required")

func NewProxyHandler(maxRequestBodyBytes uint64, auth *Authenticator, raw RawResponseDispatcher, tunnels TunnelDispatcher) (*ProxyHandler, error) {
	if auth == nil || raw == nil || tunnels == nil {
		return nil, errProxyHandlerDependencies
	}

	return &ProxyHandler{
		maxRequestBodyBytes: maxRequestBodyBytes,
		authenticator:       auth,
		rawDispatcher:       raw,
		tunnelDispatcher:    tunnels,
	}, nil
}

func (h *ProxyHandler) Wrap(api http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect || (r.URL != nil && r.URL.IsAbs()) {
			h.ServeHTTP(w, r)

			return
		}

		api.ServeHTTP(w, r)
	})
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		h.serveConnect(w, r)

		return
	}

	if r.URL == nil || !r.URL.IsAbs() {
		http.NotFound(w, r)

		return
	}

	h.serveHTTP(w, r)
}

func (h *ProxyHandler) serveHTTP(w http.ResponseWriter, r *http.Request) {
	requestID, err := generateRequestID()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrorResponseFromCode(ControlInternalError, "", nil))

		return
	}

	traceID, _ := logging.NewTraceID()

	identity, err := h.authenticate(r)
	if err != nil {
		writeProxyAuthFailure(w, requestID)

		return
	}

	validated, validationErr := h.validateHTTPProxyRequest(r)
	if validationErr != nil {
		WriteValidationError(w, requestID, validationErr)

		return
	}

	_, dispatchErr, wroteHeader := h.rawDispatcher.DispatchRaw(r.Context(), DispatchInput{
		RequestID: requestID,
		TraceID:   traceID,
		Identity:  identity,
		Request:   validated,
	}, w)
	if dispatchErr != nil && !wroteHeader {
		writePipelineError(w, requestID, dispatchErr)
	}
}

func (h *ProxyHandler) serveConnect(w http.ResponseWriter, r *http.Request) {
	requestID, err := generateRequestID()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrorResponseFromCode(ControlInternalError, "", nil))

		return
	}

	traceID, _ := logging.NewTraceID()

	identity, err := h.authenticate(r)
	if err != nil {
		writeProxyAuthFailure(w, requestID)

		return
	}

	validated, validationErr := h.validateConnectRequest(r)
	if validationErr != nil {
		WriteValidationError(w, requestID, validationErr)

		return
	}

	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		WriteError(w, http.StatusHTTPVersionNotSupported, ErrorResponseFromCode(UnsupportedIngressMode, requestID, nil))

		return
	}
	defer func() { _ = conn.Close() }()

	client := &bufferedTunnelClient{rw: rw}

	response, dispatchErr := h.tunnelDispatcher.DispatchTunnel(r.Context(), DispatchInput{
		RequestID: requestID,
		TraceID:   traceID,
		Identity:  identity,
		Request:   validated,
	}, client)
	if dispatchErr != nil && response.Status != http.StatusOK {
		writeHijackedPipelineError(client, requestID, dispatchErr)
	}
}
