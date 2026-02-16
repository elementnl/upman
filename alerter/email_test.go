package alerter

import (
	"testing"
	"time"
)

func TestFormatEmail_Down(t *testing.T) {
	alert := Alert{
		Type:      AlertDown,
		CheckName: "Test Service",
		URL:       "http://example.com",
		Error:     "connection timeout",
		Timestamp: time.Now(),
	}

	subject, body := FormatEmail(alert)

	if subject != "[upman] DOWN: Test Service" {
		t.Errorf("unexpected subject: %s", subject)
	}

	if body == "" {
		t.Error("body should not be empty")
	}
}

func TestFormatEmail_Recovery(t *testing.T) {
	alert := Alert{
		Type:      AlertRecovery,
		CheckName: "Test Service",
		URL:       "http://example.com",
		Timestamp: time.Now(),
		Downtime:  5 * time.Minute,
	}

	subject, body := FormatEmail(alert)

	if subject != "[upman] RECOVERED: Test Service" {
		t.Errorf("unexpected subject: %s", subject)
	}

	if body == "" {
		t.Error("body should not be empty")
	}
}
