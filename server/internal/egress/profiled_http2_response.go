package egress

import (
	"fmt"
	"net"
	"net/http"

	"golang.org/x/net/http2"
)

func readProfiledHTTP2Response(request *http.Request, framer *http2.Framer, conn net.Conn, streamID uint32, initial *http2.MetaHeadersFrame) (*http.Response, error) {
	for {
		frame, remainingInitial, err := nextProfiledHTTP2Frame(framer, initial)
		if err != nil {
			return nil, err
		}

		initial = remainingInitial

		response, err := processProfiledHTTP2ResponseFrame(request, framer, conn, streamID, frame)
		if err != nil {
			return nil, err
		}

		if response != nil {
			return response, nil
		}
	}
}

func nextProfiledHTTP2Frame(framer *http2.Framer, initial *http2.MetaHeadersFrame) (http2.Frame, *http2.MetaHeadersFrame, error) {
	if initial != nil {
		return initial, nil, nil
	}

	frame, err := framer.ReadFrame()
	if err != nil {
		return nil, nil, fmt.Errorf("read profiled HTTP/2 response frame: %w", err)
	}

	return frame, nil, nil
}

func processProfiledHTTP2ResponseFrame(request *http.Request, framer *http2.Framer, conn net.Conn, streamID uint32, incoming http2.Frame) (*http.Response, error) {
	switch frame := incoming.(type) {
	case *http2.SettingsFrame:
		return nil, acknowledgeProfiledSettings(framer, frame)
	case *http2.PingFrame:
		return nil, acknowledgeProfiledPing(framer, frame)
	case *http2.RSTStreamFrame:
		return nil, profiledResetError(streamID, frame)
	case *http2.GoAwayFrame:
		return nil, fmt.Errorf("%w: %s", errProfiledHTTP2GoAway, frame.ErrCode)
	case *http2.MetaHeadersFrame:
		return buildProfiledHTTP2Response(request, framer, conn, streamID, frame)
	}

	return nil, nil
}

func acknowledgeProfiledSettings(framer *http2.Framer, frame *http2.SettingsFrame) error {
	if frame.IsAck() {
		return nil
	}

	err := framer.WriteSettingsAck()
	if err != nil {
		return fmt.Errorf("acknowledge profiled HTTP/2 response settings: %w", err)
	}

	return nil
}
