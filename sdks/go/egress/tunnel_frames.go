package egress

import (
	"sync"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type tunnelFrameBuilder struct {
	mu  sync.Mutex
	seq uint64
}

func newTunnelFrameBuilder() *tunnelFrameBuilder {
	return &tunnelFrameBuilder{}
}

func (b *tunnelFrameBuilder) next(frame *strawpb.StreamFrame) *strawpb.StreamFrame {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.seq++
	frame.StreamSeq = b.seq

	return frame
}

func (b *tunnelFrameBuilder) outboundStart(target TunnelTarget) *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{TargetHost: target.Host, TargetPort: target.Port, UpstreamProxyId: target.UpstreamProxyID}}})
}

func (b *tunnelFrameBuilder) responseStart() *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{Status: rawTunnelEstablished}}})
}

func (b *tunnelFrameBuilder) data(offset uint64, data []byte) *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: data}}})
}

func (b *tunnelFrameBuilder) uploadCredit(bytes uint64) *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{UploadCreditBytes: bytes}}})
}

func (b *tunnelFrameBuilder) cancelled(reason string) *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Cancelled{Cancelled: &strawpb.CancelledFrame{Reason: reason}}})
}

func (b *tunnelFrameBuilder) end() *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}})
}

func (b *tunnelFrameBuilder) error(frame *strawpb.ErrorFrame) *strawpb.StreamFrame {
	return b.next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Error{Error: frame}})
}
