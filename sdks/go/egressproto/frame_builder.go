package egressproto

import (
	"sync"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

type FrameBuilder struct {
	mu  sync.Mutex
	seq uint64
}

func NewFrameBuilder() *FrameBuilder {
	return &FrameBuilder{}
}

func (b *FrameBuilder) Next(frame *strawpb.StreamFrame) *strawpb.StreamFrame {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.seq++
	frame.StreamSeq = b.seq

	return frame
}

func (b *FrameBuilder) OutboundStart(host string, port uint32, executedProfile, upstreamProxyID string) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{
		TargetHost:                 host,
		TargetPort:                 port,
		ExecutedFingerprintProfile: executedProfile,
		UpstreamProxyId:            upstreamProxyID,
	}}})
}

func (b *FrameBuilder) ResponseStart(status uint32, headers []*strawpb.Header) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_ResponseStart{ResponseStart: &strawpb.ResponseStart{
		Status:  status,
		Headers: headers,
	}}})
}

func (b *FrameBuilder) Data(offset uint64, data []byte) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: data}}})
}

func (b *FrameBuilder) Trailers(headers []*strawpb.Header) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Trailers{Trailers: &strawpb.TrailersFrame{Headers: headers}}})
}

func (b *FrameBuilder) End() *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_End{End: &strawpb.EndFrame{}}})
}

func (b *FrameBuilder) Error(errFrame *strawpb.ErrorFrame) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Error{Error: errFrame}})
}

func (b *FrameBuilder) Cancelled(reason string) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Cancelled{Cancelled: &strawpb.CancelledFrame{Reason: reason}}})
}

func (b *FrameBuilder) CreditDownload(bytes uint64) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: bytes}}})
}

func (b *FrameBuilder) CreditUpload(bytes uint64) *strawpb.StreamFrame {
	return b.Next(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{UploadCreditBytes: bytes}}})
}
