package egress

import (
	"context"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func waitForResult(resultCh <-chan []*strawpb.StreamFrame, frames <-chan *strawpb.StreamFrame, validator *egressproto.StreamValidator, cancel context.CancelFunc, downloadCredit *egressproto.CreditGate) ([]*strawpb.StreamFrame, bool, string) {
	for {
		select {
		case result := <-resultCh:
			return result, false, ""
		case frame := <-frames:
			if validator.Accept(frame) != egressproto.FrameAccepted {
				continue
			}

			if credit := frame.GetCredit(); credit != nil {
				downloadCredit.Grant(credit.GetDownloadCreditBytes())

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
