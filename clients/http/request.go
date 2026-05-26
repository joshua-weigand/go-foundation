package http

import (
	"context"
	"net/url"
	"time"
)

type HTTPRequest struct {
	Method      HTTPMethod        // HTTP method type
	URL         string            // Full or relative URL
	Headers     map[string]string // Custom headers
	QueryParams url.Values        // Query parameters to append to URL
	Body        any               // Struct, string, []byte, or io.Reader
	ContentType string            // Optional override for Content-Type header
	Timeout     time.Duration     // Optional per-request timeout
	Context     context.Context   // Optional context (default: background)
	Retries     int               // Optional override for retry attempts
	FormFields  map[string]string // Form fields for multipart/form-urlencoded
	Files       map[string][]byte // For file uploads (multipart form data)
}
