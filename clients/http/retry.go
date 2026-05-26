package http

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"time"
)

// shouldRetry returns true if the request should be retried
func shouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		// Retry on common transient errors
		var netErr net.Error
		return errors.As(err, &netErr) || strings.Contains(err.Error(), "connection")
	}

	if resp != nil {
		if resp.StatusCode >= 500 || resp.StatusCode == 429 {
			return true
		}
	}
	return false
}

// backoffDuration returns the exponential backoff duration
func backoffDuration(base time.Duration, attempt int) time.Duration {
	return base * (1 << attempt)
}
