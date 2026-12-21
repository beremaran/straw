package egress

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"golang.org/x/net/http2"
)

func TestHandleProfiledControlFrameAcknowledgesPingAndSettings(t *testing.T) {
	t.Parallel()

	var encoded bytes.Buffer
	writer := http2.NewFramer(&encoded, nil)
	if err := writer.WritePing(false, [8]byte{1, 2, 3, 4, 5, 6, 7, 8}); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	if err := writer.WriteSettings(http2.Setting{ID: http2.SettingMaxConcurrentStreams, Val: 100}); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	var out bytes.Buffer
	framer := http2.NewFramer(&out, bytes.NewReader(encoded.Bytes()))

	for range 2 {
		frame, err := framer.ReadFrame()
		if err != nil {
			t.Fatalf("read control frame: %v", err)
		}
		if err := handleProfiledControlFrame(framer, profiledDefaultHTTP2StreamID, frame, nil); err != nil {
			t.Fatalf("handle control frame: %v", err)
		}
	}

	ackReader := http2.NewFramer(nil, bytes.NewReader(out.Bytes()))
	ping, err := ackReader.ReadFrame()
	if err != nil {
		t.Fatalf("read ping ack: %v", err)
	}
	if pingFrame, ok := ping.(*http2.PingFrame); !ok || !pingFrame.Flags.Has(http2.FlagPingAck) {
		t.Fatalf("first ack = %#v, want ping ack", ping)
	}
	settings, err := ackReader.ReadFrame()
	if err != nil {
		t.Fatalf("read settings ack: %v", err)
	}
	if settingsFrame, ok := settings.(*http2.SettingsFrame); !ok || !settingsFrame.IsAck() {
		t.Fatalf("second ack = %#v, want settings ack", settings)
	}
}

func TestHandleProfiledControlFrameRejectsPushPromiseAndReportsErrors(t *testing.T) {
	t.Parallel()

	var discard bytes.Buffer
	framer := http2.NewFramer(&discard, bytes.NewReader(nil))

	push := &http2.PushPromiseFrame{
		FrameHeader: http2.FrameHeader{StreamID: profiledDefaultHTTP2StreamID, Length: 4},
		PromiseID:   2,
	}
	if err := handleProfiledControlFrame(framer, profiledDefaultHTTP2StreamID, push, nil); !errors.Is(err, errProfiledHTTP2PushPromise) {
		t.Fatalf("PUSH_PROMISE error = %v, want errProfiledHTTP2PushPromise", err)
	}

	away := &http2.GoAwayFrame{FrameHeader: http2.FrameHeader{Length: 4}, ErrCode: http2.ErrCodeProtocol}
	if err := handleProfiledControlFrame(framer, profiledDefaultHTTP2StreamID, away, nil); !errors.Is(err, errProfiledHTTP2GoAway) {
		t.Fatalf("GOAWAY error = %v, want errProfiledHTTP2GoAway", err)
	}

	reset := &http2.RSTStreamFrame{
		FrameHeader: http2.FrameHeader{StreamID: profiledDefaultHTTP2StreamID},
		ErrCode:     http2.ErrCodeRefusedStream,
	}
	var streamErr http2.StreamError
	if err := handleProfiledControlFrame(framer, profiledDefaultHTTP2StreamID, reset, nil); !errors.As(err, &streamErr) || streamErr.Code != http2.ErrCodeRefusedStream {
		t.Fatalf("RST error = %#v, want refused-stream error", err)
	}

	if err := handleProfiledControlFrame(framer, profiledDefaultHTTP2StreamID, &http2.WindowUpdateFrame{FrameHeader: http2.FrameHeader{StreamID: 0}, Increment: 1}, nil); err != nil {
		t.Fatalf("WINDOW_UPDATE error = %v, want nil", err)
	}
}

func TestProfiledResponseStatusValidatesSharedly(t *testing.T) {
	t.Parallel()

	status, err := profiledResponseStatus(profiledMetaHeaders(http.StatusOK, profiledDefaultHTTP2StreamID, false))
	if err != nil || status != http.StatusOK {
		t.Fatalf("profiledResponseStatus(200) = (%d, %v)", status, err)
	}
	if _, err := profiledResponseStatus(profiledMetaHeaders(0, profiledDefaultHTTP2StreamID, false)); !errors.Is(err, errProfiledHTTP2InvalidStatus) {
		t.Fatalf("profiledResponseStatus(invalid) error = %v, want errProfiledHTTP2InvalidStatus", err)
	}
	if _, err := profiledResponseStatus(profiledMetaHeaders(1000, profiledDefaultHTTP2StreamID, false)); !errors.Is(err, errProfiledHTTP2InvalidStatus) {
		t.Fatalf("profiledResponseStatus(1000) error = %v, want errProfiledHTTP2InvalidStatus", err)
	}
}
