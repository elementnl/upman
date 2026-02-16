package checker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type HTTPChecker struct {
	URL          string
	Method       string
	Headers      map[string]string
	Body         string
	Timeout      time.Duration
	ExpectStatus int
	ExpectBody   string
	ExpectBodyRe *regexp.Regexp
}

func NewHTTPChecker(url, method string, headers map[string]string, body string, timeout time.Duration, expectStatus int, expectBody, expectBodyRe string) (*HTTPChecker, error) {
	checker := &HTTPChecker{
		URL:          url,
		Method:       method,
		Headers:      headers,
		Body:         body,
		Timeout:      timeout,
		ExpectStatus: expectStatus,
		ExpectBody:   expectBody,
	}

	if expectBodyRe != "" {
		re, err := regexp.Compile(expectBodyRe)
		if err != nil {
			return nil, fmt.Errorf("invalid body regex: %w", err)
		}
		checker.ExpectBodyRe = re
	}

	return checker, nil
}

func (h *HTTPChecker) Check(ctx context.Context) Result {
	start := time.Now()
	result := Result{
		Timestamp: start,
	}

	client := &http.Client{
		Timeout: h.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	var bodyReader io.Reader
	if h.Body != "" {
		bodyReader = strings.NewReader(h.Body)
	}

	req, err := http.NewRequestWithContext(ctx, h.Method, h.URL, bodyReader)
	if err != nil {
		result.Error = fmt.Sprintf("failed to create request: %v", err)
		result.Latency = time.Since(start)
		return result
	}

	for k, v := range h.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Error = fmt.Sprintf("request failed: %v", err)
		result.Latency = time.Since(start)
		return result
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		result.Error = fmt.Sprintf("failed to read response body: %v", err)
		result.Latency = time.Since(start)
		return result
	}

	result.Latency = time.Since(start)
	result.Status = resp.StatusCode
	result.Body = string(bodyBytes)

	if h.ExpectStatus > 0 {
		if resp.StatusCode != h.ExpectStatus {
			result.Error = fmt.Sprintf("expected status %d, got %d", h.ExpectStatus, resp.StatusCode)
			return result
		}
	} else {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			result.Error = fmt.Sprintf("status code %d", resp.StatusCode)
			return result
		}
	}

	if h.ExpectBody != "" {
		if !strings.Contains(result.Body, h.ExpectBody) {
			result.Error = fmt.Sprintf("response body does not contain expected string")
			return result
		}
	}

	if h.ExpectBodyRe != nil {
		if !h.ExpectBodyRe.MatchString(result.Body) {
			result.Error = fmt.Sprintf("response body does not match expected pattern")
			return result
		}
	}

	result.Success = true
	return result
}
