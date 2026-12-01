package message

import (
	"strings"
	"testing"
)

func TestRewriteForwardHeadersReplacesAddressingOnly(t *testing.T) {
	raw := []byte(
		"From: Alice <alice@external.example>\r\n" +
			"To: user@ourdomain.example\r\n" +
			"Cc: other@external.example\r\n" +
			"Subject: hello\r\n" +
			"Message-ID: <abc@external.example>\r\n" +
			"Content-Type: text/plain; charset=utf-8\r\n" +
			"\r\n" +
			"body line 1\r\n" +
			"body line 2\r\n")

	out := RewriteForwardHeaders(raw, "user@ourdomain.example", "forward-dest@example.net", "alice@external.example")
	s := string(out)

	if !strings.HasPrefix(s, "From: user@ourdomain.example\r\n") {
		t.Fatalf("From not rewritten first: %q", s)
	}
	if !strings.Contains(s, "To: forward-dest@example.net\r\n") {
		t.Fatalf("To not rewritten: %q", s)
	}
	if !strings.Contains(s, "Reply-To: alice@external.example\r\n") {
		t.Fatalf("Reply-To missing: %q", s)
	}
	if strings.Contains(s, "Cc: other@external.example") {
		t.Fatalf("original Cc should have been dropped: %q", s)
	}
	if !strings.Contains(s, "Subject: hello\r\n") {
		t.Fatalf("Subject should pass through unmodified: %q", s)
	}
	if !strings.Contains(s, "Message-ID: <abc@external.example>\r\n") {
		t.Fatalf("Message-ID should pass through unmodified: %q", s)
	}
	if !strings.HasSuffix(s, "body line 1\r\nbody line 2\r\n") {
		t.Fatalf("body must pass through byte-exact: %q", s)
	}
}

func TestRewriteForwardHeadersNoReplyToWhenSenderUnknown(t *testing.T) {
	raw := []byte("From: a@b.example\r\nTo: c@d.example\r\nSubject: x\r\n\r\nbody\r\n")
	out := RewriteForwardHeaders(raw, "user@ourdomain.example", "forward-dest@example.net", "")
	if strings.Contains(string(out), "Reply-To:") {
		t.Fatalf("Reply-To should be omitted when the original sender is unknown: %q", out)
	}
}

func TestRewriteForwardHeadersPreservesFoldedHeader(t *testing.T) {
	raw := []byte(
		"From: a@b.example\r\n" +
			"To: c@d.example\r\n" +
			"Subject: a very long subject\r\n" +
			" that folds onto a continuation line\r\n" +
			"\r\n" +
			"body\r\n")

	out := RewriteForwardHeaders(raw, "user@ourdomain.example", "forward-dest@example.net", "")
	if !strings.Contains(string(out), "Subject: a very long subject\r\n that folds onto a continuation line\r\n") {
		t.Fatalf("folded Subject not preserved intact: %q", out)
	}
}

func TestFindHeaderEndLFOnly(t *testing.T) {
	raw := []byte("From: a@b\nTo: c@d\n\nbody\n")
	if got, want := findHeaderEnd(raw), len("From: a@b\nTo: c@d\n\n"); got != want {
		t.Fatalf("findHeaderEnd = %d, want %d", got, want)
	}
}
