package mail

import (
	"bytes"
	"errors"
	netmail "net/mail"
	"strings"
	"testing"
)

func identified(id string) Message {
	m := Text(Address{Email: "to@example.com"}, "Hi", "Body")
	m.From = Address{Email: "from@example.com"}
	m.MessageID = id
	return m
}

func TestMessageID(t *testing.T) {
	for _, id := range []string{"welcome.42@example.com", "a+b=c/d_e@mail-1.example", strings.Repeat("x", 898) + "@h"} {
		var last string
		for range 2 {
			raw, err := identified(id).Bytes()
			if err != nil {
				t.Fatal(id, err)
			}
			parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			last = parsed.Header.Get("Message-Id")
			if last != "<"+id+">" || len(parsed.Header["Message-Id"]) != 1 {
				t.Fatalf("got %q, want %q", last, id)
			}
		}
	}
}

func TestMessageIDInvalid(t *testing.T) {
	for _, id := range []string{
		"plain", "@", "a@", "@b", "a@b@c", "<a@b>", "a b@c", ".a@b", "a.@b", "a..b@c", "a@b.",
		"a@b\r\nBcc: x@example.com", "a\x00@b", "é@b", strings.Repeat("x", 899) + "@h",
	} {
		if raw, err := identified(id).Bytes(); !errors.Is(err, ErrInvalidMessageID) || raw != nil {
			t.Fatalf("accepted %q: %v", id, err)
		}
	}
}

func TestMessageIDRandomByDefault(t *testing.T) {
	m := identified("")
	// A header entry still cannot replace the structural field.
	m.Headers = map[string]string{"Message-ID": "<mine@example.com>"}
	seen := map[string]bool{}
	for range 2 {
		raw, err := m.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		seen[parsed.Header.Get("Message-Id")] = true
	}
	if len(seen) != 2 || seen["<mine@example.com>"] {
		t.Fatal(seen)
	}
}
