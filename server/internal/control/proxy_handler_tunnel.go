package control

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
)

func readBoundedProxyBody(body io.ReadCloser, maxBytes uint64) ([]byte, *ValidationError) {
	if body == nil {
		return nil, nil
	}
	defer func() { _ = body.Close() }()

	limit := int64(math.MaxInt64)
	if maxBytes < math.MaxInt64 {
		limit = int64(maxBytes) + 1
	}

	data, err := io.ReadAll(io.LimitReader(body, limit))
	if err != nil {
		return nil, &ValidationError{Code: InvalidRequest, Message: "request body could not be read"}
	}

	if uint64(len(data)) > maxBytes {
		return nil, &ValidationError{Code: BodyTooLarge, Message: requestBodyExceedsLimit, Details: map[string]string{
			errorDetailDirectionKey:  errorDetailDirectionRequest,
			errorDetailLimitBytesKey: strconv.FormatUint(maxBytes, 10),
		}}
	}

	return data, nil
}

func asValidationError(err error) *ValidationError {
	if validationErr, ok := errors.AsType[*ValidationError](err); ok {
		return validationErr
	}

	return &ValidationError{Code: InvalidRequest, Message: "invalid proxy request"}
}

func writeProxyAuthFailure(w http.ResponseWriter, requestID string) {
	w.Header().Set("Proxy-Authenticate", `Bearer realm="straw", Basic realm="straw"`)
	WriteError(w, http.StatusProxyAuthRequired, ErrorResponseFromCode(AuthFailure, requestID, nil))
}

type bufferedTunnelClient struct {
	rw *bufio.ReadWriter
}

func (c *bufferedTunnelClient) Read(p []byte) (int, error) {
	n, err := c.rw.Read(p)
	if err != nil {
		return n, fmt.Errorf("read tunnel client: %w", err)
	}

	return n, nil
}

func (c *bufferedTunnelClient) Write(p []byte) (int, error) {
	n, err := c.rw.Write(p)
	if err != nil {
		return n, fmt.Errorf("write tunnel client: %w", err)
	}

	err = c.rw.Flush()
	if err != nil {
		return n, fmt.Errorf("flush tunnel client: %w", err)
	}

	return n, nil
}

func writeHijackedPipelineError(client io.Writer, requestID string, perr *PipelineError) {
	status, response := pipelineHTTPError(requestID, perr)

	body, err := json.Marshal(response)
	if err != nil {
		return
	}

	_, _ = fmt.Fprintf(client, "HTTP/1.1 %d %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", status, http.StatusText(status), len(body))
	_, _ = client.Write(body)
}
