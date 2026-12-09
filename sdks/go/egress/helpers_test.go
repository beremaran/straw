package egress

import (
	"net/http"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	sdkTestWorker           = "sdk_worker"
	sdkTestSession          = "sdk_session"
	assignmentTestChrome120 = "chrome_120"
	testTunnelHost          = "tunnel.test"
	testCancel              = "client_disconnect"
)

func assignmentEnvelope(req *strawpb.AssignRequest) *strawpb.Envelope {
	return &strawpb.Envelope{
		RequestId:      "sdk_req",
		DeploymentId:   "ten_sdk",
		DeadlineUnixMs: time.Now().Add(time.Second).UnixMilli(),
		ProtocolMajor:  ProtocolMajor,
		ProtocolMinor:  ProtocolMinor,
		Attempt:        1,
		Payload:        &strawpb.Envelope_AssignRequest{AssignRequest: req},
	}
}

func requestStartFrame(seq uint64, url string) *strawpb.StreamFrame {
	return &strawpb.StreamFrame{StreamSeq: seq, Payload: &strawpb.StreamFrame_RequestStart{RequestStart: &strawpb.RequestStart{Method: http.MethodGet, Url: url}}}
}

func rawTunnelStartFrame(seq uint64) *strawpb.StreamFrame {
	return &strawpb.StreamFrame{StreamSeq: seq, Payload: &strawpb.StreamFrame_RequestStart{RequestStart: &strawpb.RequestStart{
		Method:            http.MethodConnect,
		Url:               "connect://" + testTunnelHost + ":443",
		DestinationPolicy: &strawpb.DestinationPolicy{ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL},
	}}}
}

func nextPublishedData(t *testing.T, conn *assignmentFakeConn) *strawpb.StreamFrame {
	t.Helper()

	for {
		frame := conn.nextFrame(t)
		if frame.GetData() != nil {
			return frame
		}
	}
}

func nextPublishedEnd(t *testing.T, conn *assignmentFakeConn) *strawpb.StreamFrame {
	t.Helper()

	for {
		frame := conn.nextFrame(t)
		if frame.GetEnd() != nil {
			return frame
		}
	}
}

func nextPublishedCancelled(t *testing.T, conn *assignmentFakeConn) *strawpb.StreamFrame {
	t.Helper()

	for {
		frame := conn.nextFrame(t)
		if frame.GetCancelled() != nil {
			return frame
		}
	}
}

func framesWith(frames ...*strawpb.StreamFrame) chan *strawpb.StreamFrame {
	ch := make(chan *strawpb.StreamFrame, len(frames))
	for _, frame := range frames {
		ch <- frame
	}

	return ch
}
