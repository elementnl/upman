package alerter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWebhookChannel_Send(t *testing.T) {
	received := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	channel := NewWebhookChannel(server.URL, "POST", nil, "")
	alert := Alert{
		Type:      AlertDown,
		CheckName: "test",
		URL:       "http://example.com",
		Error:     "test error",
		Timestamp: time.Now(),
	}

	err := channel.Send(context.Background(), alert)
	if err != nil {
		t.Errorf("send failed: %v", err)
	}

	if !received {
		t.Error("webhook was not called")
	}
}

func TestWebhookChannel_CustomTemplate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	customTemplate := `{"alert": "{{ .Type }}", "name": "{{ .CheckName }}"}`
	channel := NewWebhookChannel(server.URL, "POST", nil, customTemplate)
	alert := Alert{
		Type:      AlertDown,
		CheckName: "test",
		URL:       "http://example.com",
		Error:     "test error",
		Timestamp: time.Now(),
	}

	err := channel.Send(context.Background(), alert)
	if err != nil {
		t.Errorf("send failed: %v", err)
	}
}
