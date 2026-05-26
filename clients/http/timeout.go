package http

import (
	"context"
	"time"
)

// resolveContext returns a context with timeout applied based on request and client settings.
// Priority:
// 1. HTTPRequest.Timeout
// 2. HTTPClient.Timeout
// If neither is set, it returns the original context.
func resolveContext(req HTTPRequest, client *HTTPClient) (context.Context, context.CancelFunc) {
	// Use the request context if provided, otherwise use Background
	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}

	// Determine timeout
	timeout := time.Duration(0)
	if req.Timeout > 0 {
		timeout = req.Timeout
	} else if client.Timeout > 0 {
		timeout = client.Timeout
	}

	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}

	// No timeout applied
	return ctx, func() {}
}
