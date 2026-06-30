// Package httpexec is the network layer. It builds and sends HTTP requests from
// structured data only (it imports nothing from the compile layer) and returns a
// structured Response, preserving the constitution's layer decoupling.
package httpexec

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Request is a fully-resolved HTTP request described with primitive data.
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
}

// Response captures the structured result of sending a Request.
type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// BuildURL joins an authoritative base URL with a request path+query. The base
// URL is authoritative (FR-003); the path is appended with exactly one slash.
func BuildURL(baseURL, pathAndQuery string) string {
	b := strings.TrimRight(baseURL, "/")
	p := pathAndQuery
	if p == "" {
		return b
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return b + p
}

// Do sends req using client, honoring ctx for timeout/cancellation, and returns
// a structured Response. A transport-level failure is returned as an error.
func Do(ctx context.Context, client *http.Client, req Request) (Response, error) {
	var body io.Reader
	if len(req.Body) > 0 {
		body = bytes.NewReader(req.Body)
	}
	validatedURL, err := validateRequestURL(req.URL)
	if err != nil {
		return Response{}, err
	}
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	httpReq, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), validatedURL, body)
	if err != nil {
		return Response{}, err
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}
	headers := make(map[string]string, len(resp.Header))
	for k := range resp.Header {
		headers[k] = resp.Header.Get(k)
	}
	return Response{StatusCode: resp.StatusCode, Headers: headers, Body: data}, nil
}

func validateRequestURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid request URL: %w", err)
	}
	if !u.IsAbs() {
		return "", fmt.Errorf("invalid request URL: URL must be absolute")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid request URL: scheme must be http or https")
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid request URL: host is required")
	}
	if u.User != nil {
		return "", fmt.Errorf("invalid request URL: user info is not allowed")
	}

	return u.String(), nil
}
