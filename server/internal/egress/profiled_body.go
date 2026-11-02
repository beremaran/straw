package egress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"

	"golang.org/x/net/http2"
)

func watchProfiledCancellation(ctx context.Context, conn net.Conn) func() {
	done := make(chan struct{})

	var once sync.Once

	stop := func() { once.Do(func() { close(done) }) }

	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()

	return stop
}

type profiledWatchedBody struct {
	io.ReadCloser
	stop func()
}

func (b *profiledWatchedBody) Close() error {
	b.stop()

	err := b.ReadCloser.Close()
	if err != nil {
		return fmt.Errorf("close profiled response body: %w", err)
	}

	return nil
}

func buildProfiledHTTP2Response(request *http.Request, framer *http2.Framer, conn net.Conn, streamID uint32, frame *http2.MetaHeadersFrame) (*http.Response, error) {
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

	headers := make(http.Header)

	for _, field := range frame.RegularFields() {
		headers.Add(field.Name, field.Value)
	}

	trailers := make(http.Header)
	body := &profiledHTTP2Body{
		framer:   framer,
		conn:     conn,
		streamID: streamID,
		trailers: trailers,
		done:     frame.StreamEnded(),
	}

	return &http.Response{
		StatusCode: status,
		Status:     strconv.Itoa(status) + " " + http.StatusText(status),
		Proto:      httpProtocol20,
		ProtoMajor: profiledHTTP2Major,
		Header:     headers,
		Trailer:    trailers,
		Body:       body,
		Request:    request,
	}, nil
}

type profiledHTTP2Body struct {
	framer   *http2.Framer
	conn     net.Conn
	streamID uint32
	trailers http.Header
	pending  []byte
	done     bool
}

func (b *profiledHTTP2Body) Read(destination []byte) (int, error) {
	if len(b.pending) > 0 {
		return b.consumePending(destination), nil
	}

	if b.done {
		return 0, io.EOF
	}

	for {
		frame, err := b.framer.ReadFrame()
		if err != nil {
			return 0, fmt.Errorf("read profiled HTTP/2 response body frame: %w", err)
		}

		err = b.processFrame(frame)
		if err != nil {
			return 0, err
		}

		if len(b.pending) > 0 {
			return b.consumePending(destination), nil
		}

		if b.done {
			return 0, io.EOF
		}
	}
}

func (b *profiledHTTP2Body) Close() error {
	err := b.conn.Close()
	if err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("close profiled HTTP/2 connection: %w", err)
	}

	return nil
}

func (b *profiledHTTP2Body) consumePending(destination []byte) int {
	n := copy(destination, b.pending)
	b.pending = b.pending[n:]

	return n
}

func (b *profiledHTTP2Body) processFrame(incoming http2.Frame) error {
	switch frame := incoming.(type) {
	case *http2.DataFrame:
		b.acceptData(frame)
	case *http2.MetaHeadersFrame:
		b.acceptTrailers(frame)
	case *http2.SettingsFrame:
		return acknowledgeProfiledSettings(b.framer, frame)
	case *http2.PingFrame:
		return acknowledgeProfiledPing(b.framer, frame)
	case *http2.RSTStreamFrame:
		return profiledResetError(b.streamID, frame)
	case *http2.GoAwayFrame:
		return fmt.Errorf("%w: %s", errProfiledHTTP2GoAway, frame.ErrCode)
	}

	return nil
}

func (b *profiledHTTP2Body) acceptData(frame *http2.DataFrame) {
	if frame.StreamID != b.streamID {
		return
	}

	data := frame.Data()
	if len(data) > 0 {
		b.pending = append(b.pending[:0], data...)
	}

	b.done = frame.StreamEnded()
}

func (b *profiledHTTP2Body) acceptTrailers(frame *http2.MetaHeadersFrame) {
	if frame.StreamID != b.streamID {
		return
	}

	for _, field := range frame.RegularFields() {
		b.trailers.Add(field.Name, field.Value)
	}

	b.done = frame.StreamEnded()
}
