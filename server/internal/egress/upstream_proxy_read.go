package egress

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/http/httpguts"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func readUpstreamProxyResponse(reader *bufio.Reader) (uint32, error) {
	total := 0

	statusLine, err := readUpstreamProxyLine(reader, &total)
	if err != nil {
		return 0, err
	}

	status, err := parseUpstreamProxyStatusLine(statusLine)
	if err != nil {
		return 0, err
	}

	for {
		line, err := readUpstreamProxyLine(reader, &total)
		if err != nil {
			return 0, err
		}

		if len(line) == 0 {
			return status, nil
		}

		err = validateUpstreamProxyHeader(line)
		if err != nil {
			return 0, err
		}
	}
}

func validateUpstreamProxyHeader(line []byte) error {
	name, value, err := parseUpstreamProxyHeader(line)
	if err != nil {
		return err
	}

	switch name {
	case "transfer-encoding":
		return upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	case headerContentLength:
		length, parseErr := strconv.ParseUint(value, 10, 63)
		if parseErr != nil || length != 0 {
			return upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
		}
	}

	return nil
}

func parseUpstreamProxyHeader(line []byte) (string, string, error) {
	if line[0] == ' ' || line[0] == '\t' {
		return "", "", upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	colon := bytes.IndexByte(line, ':')
	if colon <= 0 || !httpguts.ValidHeaderFieldName(string(line[:colon])) || hasHTTPControl(line[colon+1:]) {
		return "", "", upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	name := strings.ToLower(string(line[:colon]))
	value := strings.TrimSpace(string(line[colon+1:]))

	return name, value, nil
}

func readUpstreamProxyLine(reader *bufio.Reader, total *int) ([]byte, error) {
	line := make([]byte, 0, upstreamProxyResponseLineCapacity)

	for {
		fragment, err := reader.ReadSlice('\n')
		if len(fragment) > upstreamProxyResponseHeaderBytes-*total-len(line) {
			return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonHeaderTooLarge, nil)
		}

		line = append(line, fragment...)

		if err == nil {
			break
		}

		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, err)
		}
	}

	*total += len(line)
	if len(line) < 2 || line[len(line)-2] != '\r' || line[len(line)-1] != '\n' {
		return nil, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	return line[:len(line)-2], nil
}

func parseUpstreamProxyStatusLine(line []byte) (uint32, error) {
	if !validUpstreamProxyStatusLine(line) {
		return 0, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	status := uint32(line[9]-'0')*100 + uint32(line[10]-'0')*10 + uint32(line[11]-'0')
	if status < http.StatusContinue {
		return 0, upstreamproxy.NewProfileError("", upstreamProxyReasonProtocol, nil)
	}

	return status, nil
}

func validUpstreamProxyStatusLine(line []byte) bool {
	if len(line) < 12 || string(line[:8]) != httpProtocol11 || line[8] != ' ' {
		return false
	}

	if !isHTTPStatusDigit(line[9]) || !isHTTPStatusDigit(line[10]) || !isHTTPStatusDigit(line[11]) {
		return false
	}

	return (len(line) == 12 || line[12] == ' ') && !hasHTTPControl(line)
}

func isHTTPStatusDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func hasHTTPControl(value []byte) bool {
	for _, c := range value {
		if c < ' ' || c == 0x7f {
			return true
		}
	}

	return false
}

type bufferedProxyConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedProxyConn) Read(value []byte) (int, error) {
	n, err := c.reader.Read(value)
	if err != nil {
		return n, upstreamproxy.NewProfileError("", upstreamProxyReasonBufferedConnectionRead, err)
	}

	return n, nil
}
