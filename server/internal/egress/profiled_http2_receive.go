package egress

import (
	"fmt"
	"net/http"
	"strconv"

	"golang.org/x/net/http2"
)

type profiledSendFlow struct {
	connection    int
	stream        int
	initialStream int
	maxFrame      int
	seenSettings  bool
}

func readProfiledSendControl(framer *http2.Framer, streamID uint32, flow *profiledSendFlow) (*http2.MetaHeadersFrame, error) {
	frame, err := framer.ReadFrame()
	if err != nil {
		return nil, fmt.Errorf("read profiled HTTP/2 send control: %w", err)
	}

	return processProfiledSendControl(framer, streamID, flow, frame)
}

func processProfiledSendControl(framer *http2.Framer, streamID uint32, flow *profiledSendFlow, incoming http2.Frame) (*http2.MetaHeadersFrame, error) {
	switch frame := incoming.(type) {
	case *http2.SettingsFrame:
		return nil, applyProfiledPeerSettings(framer, flow, frame)
	case *http2.WindowUpdateFrame:
		applyProfiledWindowUpdate(streamID, flow, frame)
	case *http2.PingFrame:
		return nil, acknowledgeProfiledPing(framer, frame)
	case *http2.RSTStreamFrame:
		return nil, profiledResetError(streamID, frame)
	case *http2.GoAwayFrame:
		return nil, fmt.Errorf("%w: %s", errProfiledHTTP2GoAway, frame.ErrCode)
	case *http2.MetaHeadersFrame:
		return finalProfiledResponseHeaders(streamID, frame)
	}

	return nil, nil
}

func finalProfiledResponseHeaders(streamID uint32, frame *http2.MetaHeadersFrame) (*http2.MetaHeadersFrame, error) {
	if frame.StreamID != streamID {
		return nil, nil
	}

	status, err := strconv.Atoi(frame.PseudoValue("status"))
	if err != nil || status < http.StatusContinue || status > 999 {
		return nil, errProfiledHTTP2InvalidStatus
	}

	if status < http.StatusOK {
		return nil, nil
	}

	return frame, nil
}

func applyProfiledPeerSettings(framer *http2.Framer, flow *profiledSendFlow, frame *http2.SettingsFrame) error {
	if frame.IsAck() {
		return nil
	}

	err := frame.ForeachSetting(func(setting http2.Setting) error {
		switch setting.ID {
		case http2.SettingInitialWindowSize:
			flow.stream += int(setting.Val) - flow.initialStream
			flow.initialStream = int(setting.Val)
		case http2.SettingMaxFrameSize:
			flow.maxFrame = int(setting.Val)
		case http2.SettingHeaderTableSize,
			http2.SettingEnablePush,
			http2.SettingMaxConcurrentStreams,
			http2.SettingMaxHeaderListSize,
			http2.SettingEnableConnectProtocol,
			http2.SettingNoRFC7540Priorities:
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("apply profiled HTTP/2 peer settings: %w", err)
	}

	flow.seenSettings = true

	err = framer.WriteSettingsAck()
	if err != nil {
		return fmt.Errorf("acknowledge profiled HTTP/2 settings: %w", err)
	}

	return nil
}

func applyProfiledWindowUpdate(streamID uint32, flow *profiledSendFlow, frame *http2.WindowUpdateFrame) {
	switch frame.StreamID {
	case 0:
		flow.connection += int(frame.Increment)
	case streamID:
		flow.stream += int(frame.Increment)
	}
}

func acknowledgeProfiledPing(framer *http2.Framer, frame *http2.PingFrame) error {
	if frame.Flags.Has(http2.FlagPingAck) {
		return nil
	}

	err := framer.WritePing(true, frame.Data)
	if err != nil {
		return fmt.Errorf("acknowledge profiled HTTP/2 ping: %w", err)
	}

	return nil
}

func profiledResetError(streamID uint32, frame *http2.RSTStreamFrame) error {
	if frame.StreamID != streamID {
		return nil
	}

	return http2.StreamError{StreamID: frame.StreamID, Code: frame.ErrCode}
}
