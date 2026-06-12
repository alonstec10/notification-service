package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/alonstec10/notification-service/internal/models"
	"github.com/google/uuid"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type Sender struct {
	cfg Config
}

func NewSender(cfg Config) *Sender {
	return &Sender{cfg: cfg}
}

func (s *Sender) Channel() models.Channel {
	return models.ChannelEmail
}

func (s *Sender) Send(ctx context.Context, req models.NotificationRequest) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	to, err := stringSlice(req.Recipient, "to")
	if err != nil {
		return "", err
	}
	if len(to) == 0 {
		return "", fmt.Errorf("recipient.to is required for email")
	}

	cc, _ := stringSliceOptional(req.Recipient, "cc")
	bcc, _ := stringSliceOptional(req.Recipient, "bcc")

	subject, err := requiredString(req.Content, "subject")
	if err != nil {
		return "", err
	}

	bodyText, _ := optionalString(req.Content, "body_text")
	bodyHTML, _ := optionalString(req.Content, "body_html")
	if bodyText == "" && bodyHTML == "" {
		return "", fmt.Errorf("content.body_text or content.body_html is required for email")
	}

	from := s.cfg.From
	if override, ok := optionalString(req.Recipient, "from"); ok && override != "" {
		from = override
	}
	if from == "" {
		return "", fmt.Errorf("sender from address is not configured")
	}

	recipients := uniqueStrings(append(append(to, cc...), bcc...))
	msg := buildMessage(from, to, cc, subject, bodyText, bodyHTML)

	if err := s.deliver(from, recipients, []byte(msg)); err != nil {
		return "", err
	}

	return fmt.Sprintf("email sent to %s", strings.Join(to, ", ")), nil
}

func (s *Sender) deliver(from string, to []string, msg []byte) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	var (
		conn net.Conn
		err  error
	)
	if s.cfg.Port == 465 {
		conn, err = tls.Dial("tcp", addr, &tls.Config{ServerName: s.cfg.Host})
	} else {
		conn, err = net.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("smtp connect failed: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("smtp client init failed: %w", err)
	}
	defer client.Close()

	if s.cfg.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err = client.StartTLS(&tls.Config{ServerName: s.cfg.Host}); err != nil {
				return fmt.Errorf("smtp starttls failed: %w", err)
			}
		}
	}

	if s.cfg.Username != "" {
		auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth failed (check SMTP_USERNAME and SMTP_PASSWORD): %w", err)
		}
	}

	if err = client.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM rejected for %q (SMTP_FROM must match your authenticated mailbox): %w", from, err)
	}

	for _, rcpt := range to {
		if err = client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp RCPT TO %q rejected: %w", rcpt, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA failed: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		return fmt.Errorf("smtp write failed: %w", err)
	}
	if err = w.Close(); err != nil {
		return hintSMTPError(err)
	}

	return client.Quit()
}

func hintSMTPError(err error) error {
	msg := err.Error()
	hint := "check SMTP_HOST, SMTP_PORT, SMTP_FROM, and credentials"

	switch {
	case strings.Contains(msg, "451 4.3.5"):
		hint = "server could not process the message; for Microsoft 365 use smtp.office365.com:587, set SMTP_FROM to your mailbox address, and ensure SMTP AUTH is enabled for the account"
	case strings.Contains(msg, "535") || strings.Contains(msg, "authentication"):
		hint = "authentication failed; verify SMTP_USERNAME and SMTP_PASSWORD (use an app password if MFA is enabled)"
	case strings.Contains(msg, "STARTTLS"):
		hint = "server requires TLS; use port 587 with STARTTLS or port 465 with implicit TLS"
	}

	return fmt.Errorf("smtp send failed: %w (%s)", err, hint)
}

func buildMessage(from string, to, cc []string, subject, bodyText, bodyHTML string) string {
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(to, ", ")),
		fmt.Sprintf("Subject: %s", subject),
		fmt.Sprintf("Date: %s", time.Now().UTC().Format(time.RFC1123Z)),
		fmt.Sprintf("Message-ID: <%s@%s>", uuid.NewString(), messageIDHost(from)),
		"MIME-Version: 1.0",
	}
	if len(cc) > 0 {
		headers = append(headers, fmt.Sprintf("Cc: %s", strings.Join(cc, ", ")))
	}

	if bodyHTML != "" && bodyText != "" {
		boundary := "notification-service-boundary"
		headers = append(headers, fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s", boundary))
		body := strings.Join([]string{
			"",
			fmt.Sprintf("--%s", boundary),
			"Content-Type: text/plain; charset=UTF-8",
			"Content-Transfer-Encoding: 8bit",
			"",
			bodyText,
			fmt.Sprintf("--%s", boundary),
			"Content-Type: text/html; charset=UTF-8",
			"Content-Transfer-Encoding: 8bit",
			"",
			bodyHTML,
			fmt.Sprintf("--%s--", boundary),
		}, "\r\n")
		return strings.Join(headers, "\r\n") + body
	}

	if bodyHTML != "" {
		headers = append(headers, "Content-Type: text/html; charset=UTF-8")
		return strings.Join(headers, "\r\n") + "\r\n\r\n" + bodyHTML
	}

	headers = append(headers, "Content-Type: text/plain; charset=UTF-8")
	return strings.Join(headers, "\r\n") + "\r\n\r\n" + bodyText
}

func messageIDHost(from string) string {
	parts := strings.Split(from, "@")
	if len(parts) == 2 && parts[1] != "" {
		return parts[1]
	}
	return "localhost"
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func stringSlice(m map[string]interface{}, key string) ([]string, error) {
	v, ok := m[key]
	if !ok {
		return nil, nil
	}

	switch val := v.(type) {
	case string:
		return []string{val}, nil
	case []interface{}:
		out := make([]string, 0, len(val))
		for _, item := range val {
			s, ok := item.(string)
			if !ok || s == "" {
				return nil, fmt.Errorf("recipient.%s must contain strings", key)
			}
			out = append(out, s)
		}
		return out, nil
	case []string:
		return val, nil
	default:
		return nil, fmt.Errorf("recipient.%s must be a string or array of strings", key)
	}
}

func stringSliceOptional(m map[string]interface{}, key string) ([]string, error) {
	sl, err := stringSlice(m, key)
	if err != nil {
		return nil, err
	}
	if sl == nil {
		return []string{}, nil
	}
	return sl, nil
}

func requiredString(m map[string]interface{}, key string) (string, error) {
	s, ok := optionalString(m, key)
	if !ok || s == "" {
		return "", fmt.Errorf("content.%s is required", key)
	}
	return s, nil
}

func optionalString(m map[string]interface{}, key string) (string, bool) {
	v, ok := m[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}
