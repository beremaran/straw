package egress

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

func writeUpstreamProxyConnect(conn net.Conn, targetHost string, targetPort uint32, authorization string) error {
	authority := net.JoinHostPort(targetHost, strconv.FormatUint(uint64(targetPort), 10))

	var request strings.Builder
	request.Grow(len(authority)*2 + len(authorization) + upstreamProxyRequestOverheadBytes)
	fmt.Fprintf(&request, "CONNECT %s %s\r\nHost: %s\r\n", authority, httpProtocol11, authority)

	if authorization != "" {
		fmt.Fprintf(&request, "Proxy-Authorization: %s\r\n", authorization)
	}

	request.WriteString("\r\n")

	_, err := io.WriteString(conn, request.String())
	if err != nil {
		return upstreamproxy.NewProfileError("", upstreamProxyReasonWriteConnect, err)
	}

	return nil
}

func rejectUpstreamProxyStatus(profileID string, status uint32) *executionError {
	fact := upstreamProxyConnectRejectedFact
	if status == http.StatusProxyAuthRequired {
		fact = upstreamProxyAuthenticationFact
	}

	failure := upstreamProxyFailure(fact)
	failure.upstreamStatus = &status
	logUpstreamProxyFailure(profileID, failure)

	return failure
}
