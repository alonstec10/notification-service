package email

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/alonstec10/notification-service/internal/models"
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

	msg := buildMessage(from, to, cc, bcc, subject, bodyText, bodyHTML)
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	var auth smtp.Auth
	if s.cfg.Username != "" {
		auth = smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	}

	if err := smtp.SendMail(addr, auth, from, append(append(to, cc...), bcc...), []byte(msg)); err != nil {
		return "", fmt.Errorf("smtp send failed: %w", err)
	}

	return fmt.Sprintf("email sent to %s", strings.Join(to, ", ")), nil
}

func buildMessage(from string, to, cc, bcc []string, subject, bodyText, bodyHTML string) string {
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(to, ", ")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
	}
	if len(cc) > 0 {
		headers = append(headers, fmt.Sprintf("Cc: %s", strings.Join(cc, ", ")))
	}
	if len(bcc) > 0 {
		headers = append(headers, fmt.Sprintf("Bcc: %s", strings.Join(bcc, ", ")))
	}

	if bodyHTML != "" && bodyText != "" {
		boundary := "notification-service-boundary"
		headers = append(headers, fmt.Sprintf("Content-Type: multipart/alternative; boundary=%q", boundary))
		body := strings.Join([]string{
			"",
			fmt.Sprintf("--%s", boundary),
			"Content-Type: text/plain; charset=UTF-8",
			"",
			bodyText,
			fmt.Sprintf("--%s", boundary),
			"Content-Type: text/html; charset=UTF-8",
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
