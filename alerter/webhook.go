package alerter

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
)

type WebhookChannel struct {
	URL      string
	Method   string
	Headers  map[string]string
	Template string
}

func NewWebhookChannel(url, method string, headers map[string]string, template string) *WebhookChannel {
	if method == "" {
		method = "POST"
	}
	return &WebhookChannel{
		URL:      url,
		Method:   method,
		Headers:  headers,
		Template: template,
	}
}

func (w *WebhookChannel) Send(ctx context.Context, alert Alert) error {
	payload, err := FormatWebhookPayload(alert, w.URL, w.Template)
	if err != nil {
		return fmt.Errorf("failed to format webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, w.Method, w.URL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range w.Headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}
