package straw_impersonator

import (
	"encoding/json"
	"net/http"
)

// Response represents the HTTP response returned by Client.
type Response struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
	Cookies    []*http.Cookie
}

// Text returns the response body as a string.
func (r *Response) Text() string {
	return string(r.Body)
}

// JSON parses the JSON-encoded response body into the provided interface.
func (r *Response) JSON(v interface{}) error {
	return json.Unmarshal(r.Body, v)
}
