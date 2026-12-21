package egressproto

import (
	"context"
	"sync"
)

type CreditGate struct {
	mu     sync.Mutex
	credit uint64
	wake   chan struct{}
}

func NewCreditGate(initial uint64) *CreditGate {
	if initial == 0 {
		return nil
	}

	return &CreditGate{credit: initial, wake: make(chan struct{}, 1)}
}

func (g *CreditGate) Grant(bytes uint64) {
	if g == nil || bytes == 0 {
		return
	}

	g.mu.Lock()
	g.credit += bytes
	g.mu.Unlock()

	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *CreditGate) TakeAvailable(ctx context.Context, limit int) (int, bool) {
	if g == nil {
		return limit, true
	}

	want := Uint64FromInt(limit)

	for {
		g.mu.Lock()

		if g.credit > 0 {
			taken := min(g.credit, want)
			g.credit -= taken
			g.mu.Unlock()

			return IntFromUint64(taken), true
		}

		g.mu.Unlock()

		select {
		case <-ctx.Done():
			return 0, false
		case <-g.wake:
		}
	}
}
