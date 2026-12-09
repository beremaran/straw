package wiretest

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"strings"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func (o *Observer) observeHTTP2(conn net.Conn, observation *Observation) error {
	reader := bufio.NewReader(conn)
	preface := make([]byte, len(http2.ClientPreface))

	_, err := io.ReadFull(reader, preface)
	if err != nil {
		return fmt.Errorf("read client preface: %w", err)
	}

	if string(preface) != http2.ClientPreface {
		return fmt.Errorf("%w: %q", errInvalidClientPreface, preface)
	}

	framer := http2.NewFramer(conn, reader)
	framer.ReadMetaHeaders = hpack.NewDecoder(maxHPACKTableSize, nil)

	err = framer.WriteSettings()
	if err != nil {
		return fmt.Errorf("write server settings: %w", err)
	}

	for {
		frame, err := framer.ReadFrame()
		if err != nil {
			return fmt.Errorf("read HTTP/2 frame: %w", err)
		}

		done, err := observeHTTP2Frame(framer, frame, observation)
		if err != nil {
			return err
		}

		if done {
			return nil
		}
	}
}

func observeHTTP2Frame(framer *http2.Framer, frame http2.Frame, observation *Observation) (bool, error) {
	switch frame := frame.(type) {
	case *http2.SettingsFrame:
		return false, observeSettingsFrame(framer, frame, observation)
	case *http2.WindowUpdateFrame:
		if frame.StreamID == 0 {
			observation.ConnectionWindow = frame.Increment
		}
	case *http2.PriorityFrame:
		observation.PrioritySeen = true
	case *http2.MetaHeadersFrame:
		return true, observeRequestHeaders(framer, frame, observation)
	}

	return false, nil
}

func observeSettingsFrame(framer *http2.Framer, frame *http2.SettingsFrame, observation *Observation) error {
	if frame.IsAck() {
		return nil
	}

	for index := 0; index < frame.NumSettings(); index++ {
		setting := frame.Setting(index)
		observation.Settings = append(observation.Settings, Setting{ID: setting.ID.String(), Value: setting.Val})
	}

	err := framer.WriteSettingsAck()
	if err != nil {
		return fmt.Errorf("write settings ACK: %w", err)
	}

	return nil
}

func observeRequestHeaders(framer *http2.Framer, frame *http2.MetaHeadersFrame, observation *Observation) error {
	for _, field := range frame.Fields {
		if strings.HasPrefix(field.Name, ":") {
			observation.PseudoHeaderOrder = append(observation.PseudoHeaderOrder, field.Name)
		} else {
			observation.ApplicationHeaderOrder = append(observation.ApplicationHeaderOrder, field.Name)
		}
	}

	return writeHTTP2Response(framer, frame.StreamID)
}

func writeHTTP2Response(framer *http2.Framer, streamID uint32) error {
	var block bytes.Buffer

	encoder := hpack.NewEncoder(&block)
	for _, field := range []hpack.HeaderField{
		{Name: ":status", Value: "200"},
		{Name: "content-length", Value: "2"},
	} {
		err := encoder.WriteField(field)
		if err != nil {
			return fmt.Errorf("encode response header: %w", err)
		}
	}

	err := framer.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      streamID,
		BlockFragment: block.Bytes(),
		EndHeaders:    true,
	})
	if err != nil {
		return fmt.Errorf("write response headers: %w", err)
	}

	err = framer.WriteData(streamID, true, []byte("ok"))
	if err != nil {
		return fmt.Errorf("write response body: %w", err)
	}

	return nil
}
