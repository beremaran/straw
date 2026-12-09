package egress

import (
	"context"
	"sync"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func waitForResult(resultCh <-chan []*strawpb.StreamFrame, frames <-chan *strawpb.StreamFrame, validator *StreamValidator, cancel context.CancelFunc, downloadCredit *responseCreditGate) ([]*strawpb.StreamFrame, bool, string) {
	for {
		select {
		case result := <-resultCh:
			return result, false, ""
		case frame := <-frames:
			if validator.Accept(frame) != FrameAccepted {
				continue
			}

			if credit := frame.GetCredit(); credit != nil {
				downloadCredit.grant(credit.GetDownloadCreditBytes())

				continue
			}

			cancelFrame, isCancel := frame.GetPayload().(*strawpb.StreamFrame_Cancel)
			if !isCancel {
				continue
			}

			cancel()

			return <-resultCh, true, cancelFrame.Cancel.GetReason()
		}
	}
}

type responseCreditGate struct {
	mu     sync.Mutex
	credit uint64
	wake   chan struct{}
}

func newResponseCreditGate(initial uint64) *responseCreditGate {
	if initial == 0 {
		return nil
	}

	return &responseCreditGate{credit: initial, wake: make(chan struct{}, 1)}
}

func (g *responseCreditGate) grant(bytes uint64) {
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

func (g *responseCreditGate) takeAvailable(ctx context.Context, limit int) (int, bool) {
	if g == nil {
		return limit, true
	}

	want := uint64FromInt(limit)

	for {
		g.mu.Lock()

		if g.credit > 0 {
			taken := min(g.credit, want)
			g.credit -= taken
			g.mu.Unlock()

			return intFromUint64(taken), true
		}

		g.mu.Unlock()

		select {
		case <-ctx.Done():
			return 0, false
		case <-g.wake:
		}
	}
}
