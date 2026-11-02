package egress

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/egress/profilecatalog"
)

const (
	profiledDefaultHTTP2StreamID    = 1
	profiledHTTP2Major              = 2
	profiledHTTP2MaxFrameSize       = 16 << 10
	profiledDefaultFlowWindow       = 65535
	profiledDefaultHeaderTableSize  = 4096
	profiledDefaultMaxHeaderList    = 10 << 20
	profiledDefaultConnectionWindow = 15663105
	profiledNextClientStreamIDStep  = 2
	profiledDefaultHeaderWeight     = 255
)

var (
	errProfiledHTTP2GoAway        = errors.New("profiled HTTP/2 GOAWAY")
	errProfiledHTTP2InvalidStatus = errors.New("invalid profiled HTTP/2 response status")
)

type profiledHTTP2Config struct {
	streamID          uint32
	settings          []http2.Setting
	connectionWindow  uint32
	pseudoHeaderOrder []string
	priorities        []profilecatalog.Priority
	headerPriority    http2.PriorityParam
	headerTableSize   uint32
	maxHeaderListSize uint32
}

func newProfiledHTTP2Config(profile profilecatalog.ClientProfile) profiledHTTP2Config {
	settingsMap := profile.GetSettings()
	settingsOrder := profile.GetSettingsOrder()

	settings := make([]http2.Setting, 0, len(settingsOrder))
	for _, id := range settingsOrder {
		settings = append(settings, http2.Setting{ID: id, Val: settingsMap[id]})
	}

	headerTableSize := uint32(profiledDefaultHeaderTableSize)
	if value, ok := settingsMap[http2.SettingHeaderTableSize]; ok {
		headerTableSize = value
	}

	maxHeaderListSize := uint32(profiledDefaultMaxHeaderList)
	if value := settingsMap[http2.SettingMaxHeaderListSize]; value != 0 {
		maxHeaderListSize = value
		if value == ^uint32(0) {
			maxHeaderListSize = 0
		}
	}

	connectionWindow := profile.GetConnectionFlow()
	if connectionWindow == 0 {
		connectionWindow = profiledDefaultConnectionWindow
	}

	streamID := profile.GetStreamID()
	if streamID == 0 {
		streamID = profiledDefaultHTTP2StreamID
	}

	for _, priority := range profile.GetPriorities() {
		streamID = priority.StreamID + profiledNextClientStreamIDStep
	}

	headerPriority := http2.PriorityParam{Exclusive: true, Weight: profiledDefaultHeaderWeight}
	if configured := profile.GetHeaderPriority(); configured != nil {
		headerPriority = *configured
	}

	return profiledHTTP2Config{
		streamID:          streamID,
		settings:          settings,
		connectionWindow:  connectionWindow,
		pseudoHeaderOrder: append([]string(nil), profile.GetPseudoHeaderOrder()...),
		priorities:        append([]profilecatalog.Priority(nil), profile.GetPriorities()...),
		headerPriority:    headerPriority,
		headerTableSize:   headerTableSize,
		maxHeaderListSize: maxHeaderListSize,
	}
}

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
	body, err := io.ReadAll(bodyReader)
	if err != nil {
		return nil, fmt.Errorf("read profiled HTTP/2 request body: %w", err)
	}

	return writeProfiledHTTP2Data(framer, streamID, body)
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

func writeProfiledHTTP2Data(framer *http2.Framer, streamID uint32, body []byte) (*http2.MetaHeadersFrame, error) {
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

	for len(body) > 0 {
		available := min(flow.connection, flow.stream, flow.maxFrame, len(body))
		if available == 0 {
			early, err := readProfiledSendControl(framer, streamID, &flow)
			if err != nil || early != nil {
				return early, err
			}

			continue
		}

		end := available == len(body)

		err := framer.WriteData(streamID, end, body[:available])
		if err != nil {
			return nil, fmt.Errorf("write profiled HTTP/2 request body: %w", err)
		}

		flow.connection -= available
		flow.stream -= available
		body = body[available:]
	}

	return nil, nil
}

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
