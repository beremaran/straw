package egress

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"golang.org/x/net/http2"
)

var errProfiledHTTP2PushPromise = errors.New("profiled HTTP/2 PUSH_PROMISE not supported")

func handleProfiledControlFrame(framer *http2.Framer, streamID uint32, frame http2.Frame, onSettings func(*http2.SettingsFrame) error) error {
	switch frame := frame.(type) {
	case *http2.SettingsFrame:
		if onSettings != nil {
			return onSettings(frame)
		}

		return acknowledgeProfiledSettings(framer, frame)
	case *http2.PingFrame:
		return acknowledgeProfiledPing(framer, frame)
	case *http2.RSTStreamFrame:
		return profiledResetError(streamID, frame)
	case *http2.GoAwayFrame:
		return fmt.Errorf("%w: %s", errProfiledHTTP2GoAway, frame.ErrCode)
	case *http2.PushPromiseFrame:
		return errProfiledHTTP2PushPromise
	}

	return nil
}

func profiledResponseStatus(frame *http2.MetaHeadersFrame) (int, error) {
	status, err := strconv.Atoi(frame.PseudoValue("status"))
	if err != nil || status < http.StatusContinue || status > 999 {
		return 0, errProfiledHTTP2InvalidStatus
	}

	return status, nil
}

func acknowledgeProfiledSettings(framer *http2.Framer, frame *http2.SettingsFrame) error {
	if frame.IsAck() {
		return nil
	}

	err := framer.WriteSettingsAck()
	if err != nil {
		return fmt.Errorf("acknowledge profiled HTTP/2 settings: %w", err)
	}

	return nil
}
