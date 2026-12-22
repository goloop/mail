package mail

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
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

func TestTLSReportBytes(t *testing.T) {
	m := Message{From: Address{Email: "sender@one.test"}, To: []Address{{Email: "tlsrpt@two.test"}}, Text: "Report",
		Headers:     map[string]string{"tls-report-domain": "spoofed.test"},
		Attachments: []Attachment{{Filename: "one.json", ContentType: "application/tlsrpt+json", Data: []byte("{}")}}}
	data, e := m.TLSReportBytes("two.test", "one.test")
	if e != nil {
		t.Fatal(e)
	}
	msg, e := mail.ReadMessage(bytes.NewReader(data))
	if e != nil {
		t.Fatal(e)
	}
	typ, params, e := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if e != nil || typ != "multipart/report" || params["report-type"] != "tlsrpt" || msg.Header.Get("TLS-Report-Domain") != "two.test" || msg.Header.Get("TLS-Report-Submitter") != "one.test" {
		t.Fatal(e, msg.Header)
	}
	parts := multipart.NewReader(msg.Body, params["boundary"])
	for _, want := range []string{"text/plain", "application/tlsrpt+json"} {
		p, e := parts.NextPart()
		if e != nil {
			t.Fatal(e)
		}
		ct, _, e := mime.ParseMediaType(p.Header.Get("Content-Type"))
		if e != nil || ct != want {
			t.Fatal(ct, e)
		}
	}
	if _, e = parts.NextPart(); e != io.EOF {
		t.Fatal(e)
	}
	if m.Headers["tls-report-domain"] != "spoofed.test" {
		t.Fatal("mutated caller headers")
	}
	for _, bad := range []string{"", "a--.b", "..", "a.b\r\nX-Header: Test", "*.example.org"} {
		if _, e = m.TLSReportBytes(bad, "one.test"); e == nil {
			t.Fatal("invalid domain")
		}
	}
	m.HTML = "report"
	if _, e = m.TLSReportBytes("two.test", "one.test"); e == nil {
		t.Fatal("extra body")
	}
}
