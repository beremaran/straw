package egress

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func doProfiledHTTP2(req outboundRequest, conn net.Conn, config profiledHTTP2Config) (*http.Response, error) {
	framer := http2.NewFramer(conn, conn)
	framer.ReadMetaHeaders = hpack.NewDecoder(config.headerTableSize, nil)
	framer.MaxHeaderListSize = config.maxHeaderListSize

	err := initializeProfiledHTTP2(framer, conn, config)
	if err != nil {
		return nil, err
	}

	headerBlock, err := encodeProfiledHTTP2Headers(req, config.pseudoHeaderOrder)
	if err != nil {
		return nil, err
	}

	hasBody := req.request.Body != nil && req.request.ContentLength != 0

	err = framer.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      config.streamID,
		BlockFragment: headerBlock,
		EndHeaders:    true,
		EndStream:     !hasBody,
		Priority:      config.headerPriority,
	})
	if err != nil {
		return nil, fmt.Errorf("write profiled HTTP/2 request headers: %w", err)
	}

	var earlyResponse *http2.MetaHeadersFrame

	if hasBody {
		earlyResponse, err = sendProfiledHTTP2Body(framer, config.streamID, req.request.Body)
		if err != nil {
			return nil, err
		}
	}

	return readProfiledHTTP2Response(req.request, framer, conn, config.streamID, earlyResponse)
}

func initializeProfiledHTTP2(framer *http2.Framer, conn net.Conn, config profiledHTTP2Config) error {
	_, err := io.WriteString(conn, http2.ClientPreface)
	if err != nil {
		return fmt.Errorf("write profiled HTTP/2 preface: %w", err)
	}

	err = framer.WriteSettings(config.settings...)
	if err != nil {
		return fmt.Errorf("write profiled HTTP/2 settings: %w", err)
	}

	if config.connectionWindow > 0 {
		err = framer.WriteWindowUpdate(0, config.connectionWindow)
		if err != nil {
			return fmt.Errorf("write profiled HTTP/2 connection window: %w", err)
		}
	}

	for _, priority := range config.priorities {
		err = framer.WritePriority(priority.StreamID, priority.PriorityParam)
		if err != nil {
			return fmt.Errorf("write profiled HTTP/2 priority: %w", err)
		}
	}

	return nil
}

func sendProfiledHTTP2Body(framer *http2.Framer, streamID uint32, bodyReader io.Reader) (*http2.MetaHeadersFrame, error) {
	return writeProfiledHTTP2Data(framer, streamID, bodyReader)
}

func encodeProfiledHTTP2Headers(req outboundRequest, pseudoHeaderOrder []string) ([]byte, error) {
	var block bytes.Buffer

	encoder := hpack.NewEncoder(&block)

	pseudoHeaders := map[string]string{
		":method":    req.request.Method,
		":authority": req.request.URL.Host,
		":scheme":    req.request.URL.Scheme,
		":path":      req.request.URL.RequestURI(),
	}
	for _, name := range pseudoHeaderOrder {
		value, ok := pseudoHeaders[name]
		if !ok {
			continue
		}

		err := encoder.WriteField(hpack.HeaderField{Name: name, Value: value})
		if err != nil {
			return nil, fmt.Errorf("encode profiled HTTP/2 pseudo-header: %w", err)
		}
	}

	for _, name := range req.headerOrder {
		for _, value := range req.request.Header.Values(name) {
			err := encoder.WriteField(hpack.HeaderField{Name: strings.ToLower(name), Value: value})
			if err != nil {
				return nil, fmt.Errorf("encode profiled HTTP/2 header: %w", err)
			}
		}
	}

	if req.request.ContentLength > 0 {
		err := encoder.WriteField(hpack.HeaderField{Name: headerContentLength, Value: strconv.FormatInt(req.request.ContentLength, 10)})
		if err != nil {
			return nil, fmt.Errorf("encode profiled HTTP/2 content length: %w", err)
		}
	}

	return block.Bytes(), nil
}

func writeProfiledHTTP2Data(framer *http2.Framer, streamID uint32, body io.Reader) (*http2.MetaHeadersFrame, error) {
	flow := profiledSendFlow{
		connection:    profiledDefaultFlowWindow,
		stream:        profiledDefaultFlowWindow,
		initialStream: profiledDefaultFlowWindow,
		maxFrame:      profiledHTTP2MaxFrameSize,
	}

	for !flow.seenSettings {
		early, err := readProfiledSendControl(framer, streamID, &flow)
		if err != nil || early != nil {
			return early, err
		}
	}

	for {
		available := min(flow.connection, flow.stream, flow.maxFrame)
		if available == 0 {
			early, err := readProfiledSendControl(framer, streamID, &flow)
			if err != nil || early != nil {
				return early, err
			}

			continue
		}

		chunk := make([]byte, available)
		n, readErr := io.ReadFull(body, chunk)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			return nil, fmt.Errorf("read profiled HTTP/2 request body: %w", readErr)
		}

		end := n < len(chunk)

		err := framer.WriteData(streamID, end, chunk[:n])
		if err != nil {
			return nil, fmt.Errorf("write profiled HTTP/2 request body: %w", err)
		}

		flow.connection -= n
		flow.stream -= n

		if end {
			return nil, nil
		}
	}
}
