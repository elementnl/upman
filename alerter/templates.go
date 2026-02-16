package alerter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
	"time"
)

func FormatWebhookPayload(alert Alert, webhookURL string, customTemplate string) ([]byte, error) {
	if customTemplate != "" {
		return formatCustomTemplate(alert, customTemplate)
	}

	if strings.Contains(webhookURL, "discord.com/api/webhooks") {
		return formatDiscord(alert)
	}

	if strings.Contains(webhookURL, "hooks.slack.com") {
		return formatSlack(alert)
	}

	return formatGeneric(alert)
}

func formatCustomTemplate(alert Alert, tmplStr string) ([]byte, error) {
	tmpl, err := template.New("custom").Parse(tmplStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, alert); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

func formatDiscord(alert Alert) ([]byte, error) {
	var color int
	var emoji string
	var title string

	if alert.Type == AlertDown {
		color = 15158332
		emoji = "🔴"
		title = "DOWN"
	} else {
		color = 3066993
		emoji = "🟢"
		title = "RECOVERED"
	}

	fields := []map[string]interface{}{
		{"name": "URL", "value": alert.URL, "inline": false},
	}

	if alert.Type == AlertDown {
		fields = append(fields, map[string]interface{}{
			"name":   "Error",
			"value":  alert.Error,
			"inline": false,
		})
	} else {
		fields = append(fields, map[string]interface{}{
			"name":   "Downtime",
			"value":  formatDuration(alert.Downtime),
			"inline": false,
		})
	}

	fields = append(fields, map[string]interface{}{
		"name":   "Time",
		"value":  alert.Timestamp.UTC().Format("2006-01-02 15:04 UTC"),
		"inline": false,
	})

	payload := map[string]interface{}{
		"content": fmt.Sprintf("%s **%s**: %s", emoji, title, alert.CheckName),
		"embeds": []map[string]interface{}{
			{
				"color":  color,
				"fields": fields,
			},
		},
	}

	return json.Marshal(payload)
}

func formatSlack(alert Alert) ([]byte, error) {
	var emoji string
	var title string

	if alert.Type == AlertDown {
		emoji = "🔴"
		title = "DOWN"
	} else {
		emoji = "🟢"
		title = "RECOVERED"
	}

	text := fmt.Sprintf("%s *%s*: %s\n*URL:* %s", emoji, title, alert.CheckName, alert.URL)

	if alert.Type == AlertDown {
		text += fmt.Sprintf("\n*Error:* %s", alert.Error)
	} else {
		text += fmt.Sprintf("\n*Downtime:* %s", formatDuration(alert.Downtime))
	}

	payload := map[string]interface{}{
		"text": text,
		"blocks": []map[string]interface{}{
			{
				"type": "section",
				"text": map[string]string{
					"type": "mrkdwn",
					"text": text,
				},
			},
		},
	}

	return json.Marshal(payload)
}

func formatGeneric(alert Alert) ([]byte, error) {
	payload := map[string]interface{}{
		"type":      string(alert.Type),
		"check":     map[string]string{"name": alert.CheckName, "url": alert.URL},
		"timestamp": alert.Timestamp.UTC().Format("2006-01-02T15:04:05Z"),
	}

	if alert.Type == AlertDown {
		payload["error"] = alert.Error
	} else {
		payload["downtime_seconds"] = int(alert.Downtime.Seconds())
	}

	return json.Marshal(payload)
}

func FormatEmail(alert Alert) (subject string, body string) {
	if alert.Type == AlertDown {
		subject = fmt.Sprintf("[upman] DOWN: %s", alert.CheckName)
		body = fmt.Sprintf(`Status: DOWN
Check: %s
URL: %s
Error: %s
Time: %s

---
Sent by upman`, alert.CheckName, alert.URL, alert.Error, alert.Timestamp.UTC().Format("2006-01-02 15:04:05 UTC"))
	} else {
		subject = fmt.Sprintf("[upman] RECOVERED: %s", alert.CheckName)
		body = fmt.Sprintf(`Status: RECOVERED
Check: %s
URL: %s
Downtime: %s
Recovered: %s

---
Sent by upman`, alert.CheckName, alert.URL, formatDuration(alert.Downtime), alert.Timestamp.UTC().Format("2006-01-02 15:04:05 UTC"))
	}

	return subject, body
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	if minutes == 0 {
		return fmt.Sprintf("%d hours", hours)
	}
	return fmt.Sprintf("%d hours %d minutes", hours, minutes)
}
