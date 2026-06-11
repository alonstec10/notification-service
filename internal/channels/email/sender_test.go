package email

import (
	"strings"
	"testing"
)

func TestBuildMessagePlainText(t *testing.T) {
	msg := buildMessage("from@example.com", []string{"to@example.com"}, nil, nil, "Hello", "plain body", "")

	if !strings.Contains(msg, "Subject: Hello") {
		t.Fatalf("expected subject in message, got: %s", msg)
	}
	if !strings.Contains(msg, "plain body") {
		t.Fatalf("expected plain body in message, got: %s", msg)
	}
}

func TestBuildMessageMultipart(t *testing.T) {
	msg := buildMessage("from@example.com", []string{"to@example.com"}, nil, nil, "Hello", "plain", "<p>html</p>")

	if !strings.Contains(msg, "multipart/alternative") {
		t.Fatalf("expected multipart message, got: %s", msg)
	}
	if !strings.Contains(msg, "plain") || !strings.Contains(msg, "<p>html</p>") {
		t.Fatalf("expected both parts in message, got: %s", msg)
	}
}
