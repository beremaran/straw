package egress

import (
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/errorcode"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
)

const (
	metricLabelOutcome   = "outcome"
	metricLabelDirection = "direction"
	metricLabelCode      = "code"

	outcomeSuccess = "success"
	outcomeError   = "error"

	directionOut = "out"
	directionIn  = "in"
)

type Metrics struct {
	assignmentsTotal *prometheus.CounterVec
	requestDuration  prometheus.Histogram
	bytesTotal       *prometheus.CounterVec
	upstreamErrors   *prometheus.CounterVec
	natsErrors       *prometheus.CounterVec
}

func NewMetrics(registerer prometheus.Registerer) *Metrics {
	m := &Metrics{
		assignmentsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "straw_egress_assignments_total", Help: "Assignments this worker finished executing, by outcome.",
		}, []string{metricLabelOutcome}),
		requestDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name: "straw_egress_request_duration_seconds", Help: "Decoded outbound request duration measured inside the worker.",
		}),
		bytesTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "straw_egress_bytes_total", Help: "Decoded request and response body bytes by direction.",
		}, []string{metricLabelDirection}),
		upstreamErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "straw_egress_upstream_errors_total", Help: "Failed assignments by canonical error code.",
		}, []string{metricLabelCode}),
		natsErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "straw_egress_nats_errors_total", Help: "NATS transport errors by code.",
		}, []string{metricLabelCode}),
	}
	registerer.MustRegister(
		m.assignmentsTotal, m.requestDuration, m.bytesTotal, m.upstreamErrors, m.natsErrors,
	)

	return m
}

func (m *Metrics) ObserveRequest(errorCode string, duration time.Duration) {
	if m != nil {
		m.observeOutcome(errorCode)
		m.requestDuration.Observe(duration.Seconds())
	}
}

func (m *Metrics) ObserveTunnel(errorCode string) {
	if m != nil {
		m.observeOutcome(errorCode)
	}
}

func (m *Metrics) AddRequestBytes(count uint64) {
	if m != nil {
		m.bytesTotal.WithLabelValues(directionOut).Add(float64(count))
	}
}

func (m *Metrics) AddResponseBytes(count uint64) {
	if m != nil {
		m.bytesTotal.WithLabelValues(directionIn).Add(float64(count))
	}
}

func (m *Metrics) IncNATSError(errorCode string) {
	if m != nil {
		m.natsErrors.WithLabelValues(errorCode).Inc()
	}
}

func (m *Metrics) observeOutcome(errorCode string) {
	if errorCode == "" {
		m.assignmentsTotal.WithLabelValues(outcomeSuccess).Inc()

		return
	}

	m.assignmentsTotal.WithLabelValues(outcomeError).Inc()
	m.upstreamErrors.WithLabelValues(errorCode).Inc()
}

var upstreamErrorCodes = map[strawpb.ErrorCode]string{
	strawpb.ErrorCode_ERROR_CODE_INVALID_REQUEST:             errorcode.InvalidRequest,
	strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED:          errorcode.DestinationDenied,
	strawpb.ErrorCode_ERROR_CODE_HEADER_INJECTION_FAILED:     errorcode.HeaderInjectionFailed,
	strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED:            errorcode.TimeoutExceeded,
	strawpb.ErrorCode_ERROR_CODE_UNSUPPORTED_FINGERPRINT:     errorcode.UnsupportedFingerprint,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE:        errorcode.UpstreamDNSFailure,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_TLS_FAILURE:        errorcode.UpstreamTLSFailure,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECTION_REFUSED: errorcode.UpstreamConnectionRefused,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_CONNECT_TIMEOUT:    errorcode.UpstreamConnectTimeout,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET:              errorcode.UpstreamReset,
	strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE:      errorcode.UpstreamProxyFailure,
	strawpb.ErrorCode_ERROR_CODE_BODY_REF_UNAVAILABLE:        errorcode.BodyRefUnavailable,
	strawpb.ErrorCode_ERROR_CODE_BODY_TOO_LARGE:              errorcode.BodyTooLarge,
	strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR:     errorcode.ExecutorInternalError,
	strawpb.ErrorCode_ERROR_CODE_CANCELLED:                   errorcode.Cancelled,
}

func errorCodeLabel(code strawpb.ErrorCode) string {
	label, ok := upstreamErrorCodes[code]
	if !ok {
		return errorcode.ExecutorInternalError
	}

	return label
}

func terminalErrorCode(frames []*strawpb.StreamFrame) string {
	if len(frames) == 0 {
		return ""
	}

	errFrame := frames[len(frames)-1].GetError()
	if errFrame == nil {
		return ""
	}

	return errorCodeLabel(errFrame.GetCode())
}

type readinessSource interface{ Load() bool }

func RegisterReadinessCollector(registerer prometheus.Registerer, source readinessSource) {
	registerer.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "straw_egress_ready", Help: "Whether the worker holds a registered session and accepts assignments.",
	}, func() float64 {
		if source.Load() {
			return 1
		}

		return 0
	}))
}

type sessionStatsSource interface {
	Sessions() uint32
	ActiveRequests() uint32
	ConcurrencyLimit() uint32
}

func RegisterSessionCollector(registerer prometheus.Registerer, source sessionStatsSource) {
	registerer.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "straw_egress_sessions_active", Help: "Registered worker sessions currently being served.",
	}, func() float64 { return float64(source.Sessions()) }))
	registerer.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "straw_egress_active_requests", Help: "Assignments currently executing on this worker.",
	}, func() float64 { return float64(source.ActiveRequests()) }))
	registerer.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "straw_egress_concurrency_limit", Help: "Maximum concurrent assignments admitted for the live session.",
	}, func() float64 { return float64(source.ConcurrencyLimit()) }))
}

type SessionTracker struct {
	ready  *atomic.Bool
	worker atomic.Pointer[Worker]
	limit  atomic.Uint32
}

func NewSessionTracker(ready *atomic.Bool) *SessionTracker {
	return &SessionTracker{ready: ready}
}

func (t *SessionTracker) Track(worker *Worker, maxConcurrency uint32) {
	t.worker.Store(worker)
	t.limit.Store(maxConcurrency)
}

func (t *SessionTracker) Sessions() uint32 {
	if t.worker.Load() == nil || t.ready == nil || !t.ready.Load() {
		return 0
	}

	return 1
}

func (t *SessionTracker) ActiveRequests() uint32 {
	worker := t.worker.Load()
	if worker == nil {
		return 0
	}

	return worker.ActiveRequests()
}

func (t *SessionTracker) ConcurrencyLimit() uint32 {
	return t.limit.Load()
}

func RegisterNATSErrorHandlers(conn *natsx.Connection, metrics *Metrics) {
	if conn == nil || conn.Conn == nil {
		return
	}

	conn.SetDisconnectErrHandler(func(_ *nats.Conn, err error) {
		if err != nil {
			metrics.IncNATSError(errorcode.WorkerDisconnected)
		}
	})

	conn.SetErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, _ error) {
		metrics.IncNATSError(errorcode.TransportUnavailable)
	})
}
