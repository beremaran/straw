package egress

import (
	"sync/atomic"

	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/errorcode"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
)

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
