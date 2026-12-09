package control

import (
	"fmt"
	"io"
	"net/http"
)

func readRequestBody(r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, maxHandlerBodyBytes)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("read request body: %w", err)
	}

	return body, nil
}

func writePipelineError(w http.ResponseWriter, requestID string, err *PipelineError) {
	status, response := pipelineHTTPError(requestID, err)
	WriteError(w, status, response)
}

func pipelineErrorResponse(requestID string, err *PipelineError) ErrorResponse {
	if err == nil {
		err = &PipelineError{Code: ControlInternalError}
	}

	response := ErrorResponseFromCode(err.Code, requestID, err.Details)
	if err.RetryAfterMs > 0 {
		response.RetryAfterMs = err.RetryAfterMs
	}

	if err.Message != "" {
		response.Message = err.Message
	}

	if err.TimeoutType != "" {
		response.TimeoutType = err.TimeoutType
	}

	if err.UpstreamStatus != nil {
		status := *err.UpstreamStatus
		response.UpstreamStatus = &status
	}

	return response
}

func pipelineHTTPError(requestID string, err *PipelineError) (int, ErrorResponse) {
	response := pipelineErrorResponse(requestID, err)
	if err == nil {
		err = &PipelineError{Code: ControlInternalError}
	}

	status := http.StatusInternalServerError
	if entry, ok := ErrorRegistry[err.Code]; ok {
		status = entry.HTTPStatus
	}

	return status, response
}
