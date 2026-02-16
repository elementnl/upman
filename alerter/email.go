package alerter

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
)

type EmailChannel struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
	From     string
	To       []string
}

func NewEmailChannel(smtpHost string, smtpPort int, username, password, from string, to []string) *EmailChannel {
	return &EmailChannel{
		SMTPHost: smtpHost,
		SMTPPort: smtpPort,
		Username: username,
		Password: password,
		From:     from,
		To:       to,
	}
}

func (e *EmailChannel) Send(ctx context.Context, alert Alert) error {
	subject, body := FormatEmail(alert)

	msg := fmt.Sprintf("From: %s\r\n", e.From)
	msg += fmt.Sprintf("To: %s\r\n", strings.Join(e.To, ", "))
	msg += fmt.Sprintf("Subject: %s\r\n", subject)
	msg += "\r\n"
	msg += body

	addr := fmt.Sprintf("%s:%d", e.SMTPHost, e.SMTPPort)

	var auth smtp.Auth
	if e.Username != "" && e.Password != "" {
		auth = smtp.PlainAuth("", e.Username, e.Password, e.SMTPHost)
	}

	err := smtp.SendMail(addr, auth, e.From, e.To, []byte(msg))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
