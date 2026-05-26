package http

import (
	"io"
	"net/http"
	"time"
)

type HTTPResponse struct {
	StatusCode   int               // HTTP status code (e.g. 200, 404, etc.)
	Status       string            // Raw status string (e.g. "200 OK")
	Headers      map[string]string // Flattened headers
	Body         []byte            // Raw response body
	ContentType  string            // Value of the Content-Type header
	Duration     time.Duration     // Time taken to complete the request
	RequestURL   string            // Final resolved request URL
	Method       string            // Request method used
	Err          error             // Populated if an error occurred
	RetryAttempt int               // Number of retry attempts used

	// Optional fields for advanced scenarios:
	RawResponse *http.Response // Full raw response (opt-in)
	BodyReader  io.ReadCloser  // Streamed response body (opt-in)
	ParsedBody  interface{}    // Optional deserialized JSON/XML/etc
}
