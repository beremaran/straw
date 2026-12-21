package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

var errSingleJSONValue = errors.New("request must contain one JSON value")

func decodeStrict(reader io.Reader, dst any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(dst)
	if err != nil {
		return fmt.Errorf("decode JSON: %w", err)
	}

	err = decoder.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return errSingleJSONValue
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	var body bytes.Buffer

	err := json.NewEncoder(&body).Encode(value)
	if err != nil {
		slog.Debug("encode JSON response failed", "error", err)

		status = http.StatusInternalServerError

		body.Reset()

		fallbackRequestID, _ := generateRequestID()
		fallbackErr := json.NewEncoder(&body).Encode(ErrorResponseFromCode(ControlInternalError, fallbackRequestID, nil))
		if fallbackErr != nil {
			slog.Debug("encode JSON error response failed", "error", fallbackErr)
		}
	}

	w.Header().Set(headerCanonicalContentType, "application/json")
	w.WriteHeader(status)

	_, writeErr := io.Copy(w, &body)
	if writeErr != nil {
		slog.Debug("write JSON response failed", "error", writeErr)
	}
}
