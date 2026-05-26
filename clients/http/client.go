package http

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HTTPClient struct {
	BaseURL             string
	Headers             map[string]string
	Timeout             time.Duration
	RetryCount          int
	RetryWait           time.Duration
	AuthProvider        AuthProvider
	Client              *http.Client
	DefaultQuery        url.Values
	BeforeRequest       func(*http.Request) error
	AfterResponse       func(*http.Response) error
	MaxResponseBodySize int64
	Debug               bool
}

// Send executes a fully-formed HTTPRequest and returns a structured HTTPResponse.
func (c *HTTPClient) Send(req HTTPRequest) HTTPResponse {
	start := time.Now()

	ctx, cancel := resolveContext(req, c)
	defer cancel()

	// Compose full URL
	fullURL := c.BaseURL + req.URL
	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return HTTPResponse{Err: err}
	}

	// Merge query params
	q := parsedURL.Query()
	for key, values := range c.DefaultQuery {
		for _, v := range values {
			q.Add(key, v)
		}
	}
	for key, values := range req.QueryParams {
		for _, v := range values {
			q.Add(key, v)
		}
	}
	parsedURL.RawQuery = q.Encode()

	// Handle body and content type
	var body io.Reader
	contentType := req.ContentType

	if len(req.Files) > 0 || len(req.FormFields) > 0 {
		// Multipart form
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		for field, value := range req.FormFields {
			_ = writer.WriteField(field, value)
		}
		for field, file := range req.Files {
			part, _ := writer.CreateFormFile(field, field)
			_, _ = part.Write(file)
		}
		writer.Close()
		body = &buf
		contentType = writer.FormDataContentType()
	} else if req.Body != nil {
		switch v := req.Body.(type) {
		case string:
			body = strings.NewReader(v)
		case []byte:
			body = bytes.NewReader(v)
		case io.Reader:
			body = v
		default:
			jsonBody, err := json.Marshal(v)
			if err != nil {
				return HTTPResponse{Err: err}
			}
			body = bytes.NewReader(jsonBody)
			if contentType == "" {
				contentType = "application/json"
			}
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, string(req.Method), parsedURL.String(), body)
	if err != nil {
		return HTTPResponse{Err: err}
	}

	// Add headers
	for k, v := range c.Headers {
		httpReq.Header.Set(k, v)
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	if contentType != "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	// Add auth
	if c.AuthProvider != nil {
		token, err := c.AuthProvider.GetToken()
		if err != nil {
			return HTTPResponse{Err: err}
		}
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	// Before hook
	if c.BeforeRequest != nil {
		if err := c.BeforeRequest(httpReq); err != nil {
			return HTTPResponse{Err: err}
		}
	}

	var httpResp *http.Response
	var attempt int

	for attempt = 0; attempt <= c.RetryCount; attempt++ {
		httpResp, err = c.Client.Do(httpReq)
		if !shouldRetry(httpResp, err) {
			break
		}

		if httpResp != nil {
			httpResp.Body.Close() // prevent leaks
		}

		time.Sleep(backoffDuration(c.RetryWait, attempt))
	}

	if err != nil {
		return HTTPResponse{
			Err:          err,
			Duration:     time.Since(start),
			RetryAttempt: attempt,
		}
	}
	defer httpResp.Body.Close()

	// After hook
	if c.AfterResponse != nil {
		_ = c.AfterResponse(httpResp)
	}

	// Limit response body size
	var reader io.Reader = httpResp.Body
	if c.MaxResponseBodySize > 0 {
		reader = io.LimitReader(httpResp.Body, c.MaxResponseBodySize)
	}

	bodyBytes, err := io.ReadAll(reader)
	if err != nil {
		return HTTPResponse{
			Err:          err,
			StatusCode:   httpResp.StatusCode,
			Status:       httpResp.Status,
			Duration:     time.Since(start),
			RetryAttempt: attempt,
		}
	}

	headers := map[string]string{}
	for k, v := range httpResp.Header {
		headers[k] = strings.Join(v, ", ")
	}

	return HTTPResponse{
		StatusCode:   httpResp.StatusCode,
		Status:       httpResp.Status,
		Headers:      headers,
		Body:         bodyBytes,
		ContentType:  httpResp.Header.Get("Content-Type"),
		Duration:     time.Since(start),
		RequestURL:   parsedURL.String(),
		Method:       string(req.Method),
		RetryAttempt: attempt,
		RawResponse:  httpResp,
	}
}
