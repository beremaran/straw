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
	if frame, ok := incoming.(*http2.MetaHeadersFrame); ok {
		return buildProfiledHTTP2Response(request, framer, conn, streamID, frame)
	}

	return nil, handleProfiledControlFrame(framer, streamID, incoming, nil)
}
