package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
		status = http.StatusInternalServerError

		body.Reset()
		encodeErr := json.NewEncoder(&body).Encode(ErrorResponseFromCode(ControlInternalError, generateRequestID(), nil))
		_ = encodeErr
	}

	w.Header().Set(headerCanonicalContentType, "application/json")
	w.WriteHeader(status)
	_, _ = io.Copy(w, &body)
}
