package mail

import (
	"bytes"
	"errors"
	"net/mail"
	"testing"
)

func TestMessageBytes(t *testing.T) {
	m := Message{From: Address{Email: "one@example.org"}, Bcc: []Address{{Email: "blind@example.org"}}, Text: "line", Subject: "Hello"}
	raw, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(raw, []byte("line\r\n")) || bytes.Contains(raw, []byte("blind@example.org")) {
		t.Fatalf("wire content %q", raw)
	}
	parsed, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil || parsed.Header.Get("Message-Id") == "" || parsed.Header.Get("Date") == "" {
		t.Fatalf("message headers: %v", err)
	}
	m.Bcc = nil
	if _, err = m.Bytes(); !errors.Is(err, ErrNoRecipients) {
		t.Fatal(err)
	}
	m.From = Address{}
	if _, err = m.Bytes(); !errors.Is(err, ErrEmptyAddress) {
		t.Fatal(err)
	}
}
