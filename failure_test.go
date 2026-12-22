package mail

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"
)

func exampleFailure() FailureNotice {
	return FailureNotice{ReportingMTA: "mx.example.org", ReturnTo: "sender@example.org", Recipient: "absent@example.net", Subject: "Доставка", Text: "Адресата не знайдено.", Status: "5.1.1", Diagnostic: "550 5.1.1 No such user"}
}

func TestFailureNotice(t *testing.T) {
	for _, tc := range []struct{ name, returnTo, recipient, diagnostic, id, report, kind, headers, encoding string }{
		{"plain", "a@example.org", "b@example.net", "", "", "delivery-status", "rfc822", "", "7bit"},
		{"headers", "a@example.org", "b@example.net", "550 unknown", "a@b", "delivery-status", "rfc822", "text/rfc822-headers", "7bit"},
		{"reader", "лист@example.org", "b@example.net", "", "id@b", "global-delivery-status", "rfc822", "text/rfc822-headers", "8bit"},
		{"recipient", "a@example.org", "відділ@example.net", "550 unknown", "лист@b", "global-delivery-status", "utf-8", "message/global-headers", "8bit"},
		{"diagnostic", "a@example.org", "b@example.net", "550 Відмова", "", "global-delivery-status", "rfc822", "", "8bit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := exampleFailure()
			n.ReturnTo, n.Recipient, n.Diagnostic, n.OriginalID = tc.returnTo, tc.recipient, tc.diagnostic, tc.id
			b, err := n.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			if tc.encoding == "7bit" && containsUTF8(string(b)) {
				t.Fatal("non-ASCII wire data")
			}
			m, err := mail.ReadMessage(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
			if err != nil || subject != n.Subject || m.Header.Get("Auto-Submitted") != "auto-replied" || m.Header.Get("To") != "<"+n.ReturnTo+">" || m.Header.Get("Content-Transfer-Encoding") != tc.encoding {
				t.Fatal(m.Header)
			}
			kind, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
			if err != nil || kind != "multipart/report" || params["report-type"] != tc.report {
				t.Fatal(kind, params, err)
			}
			r := multipart.NewReader(m.Body, params["boundary"])
			read := func(kind string) string {
				t.Helper()
				p, err := r.NextPart()
				if err != nil {
					t.Fatal(err)
				}
				k, _, err := mime.ParseMediaType(p.Header.Get("Content-Type"))
				if k != kind || err != nil {
					t.Fatal(k, err)
				}
				body, err := io.ReadAll(p)
				if err != nil {
					t.Fatal(err)
				}
				return string(body)
			}
			if v := read("text/plain"); strings.TrimSpace(v) != n.Text {
				t.Fatal(v)
			}
			status := "Reporting-MTA: dns; mx.example.org\r\n\r\nFinal-Recipient: " + tc.kind + "; " + n.Recipient + "\r\nAction: failed\r\nStatus: 5.1.1\r\n"
			if n.Diagnostic != "" {
				status += "Diagnostic-Code: smtp; " + n.Diagnostic + "\r\n"
			}
			if v := read("message/" + tc.report); v != status {
				t.Fatal(v)
			}
			if tc.headers != "" {
				if v := read(tc.headers); v != "Message-ID: <"+n.OriginalID+">\r\n" {
					t.Fatal(v)
				}
			}
			if _, err := r.NextPart(); err != io.EOF {
				t.Fatal(err)
			}
		})
	}
}

func TestFailureNoticeInvalid(t *testing.T) {
	for _, bad := range []func(*FailureNotice){
		func(n *FailureNotice) { n.ReportingMTA = "mx.\norg" },
		func(n *FailureNotice) { n.ReturnTo = "<>" },
		func(n *FailureNotice) { n.ReturnTo = "team <b@x>" },
		func(n *FailureNotice) { n.Recipient = strings.Repeat("ю", 33) + "@example.org" },
		func(n *FailureNotice) { n.Recipient = "a@x,b@x" },
		func(n *FailureNotice) { n.Subject = "hello\r\nBcc: b@c" },
		func(n *FailureNotice) { n.Text = "\xff" },
		func(n *FailureNotice) { n.OriginalID = "x@y\n" },
		func(n *FailureNotice) { n.OriginalID = "<abc@d>" },
		func(n *FailureNotice) { n.Diagnostic = "550\r\nAction: delivered" },
		func(n *FailureNotice) { n.Status = "4.3.0" },
		func(n *FailureNotice) { n.Status = "5.02.10" },
		func(n *FailureNotice) { n.Status = "5.2.1 extra" },
	} {
		n := exampleFailure()
		bad(&n)
		if _, err := n.Bytes(); err == nil {
			t.Errorf("accepted %+v", n)
		}
	}
}

func TestInternationalReply(t *testing.T) {
	id := "<лист@example.org>"
	m := Message{From: Address{Email: "a@example.org"}, To: []Address{{Email: "b@example.net"}}, Text: "Hi", Headers: map[string]string{"In-Reply-To": id, "References": id}}
	b, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Header.Get("In-Reply-To") != id || msg.Header.Get("References") != id {
		t.Fatal(msg.Header)
	}
	for _, hidden := range []bool{false, true} {
		if hidden {
			m.Headers = nil
			m.Bcc = []Address{{Email: "друг@example.org"}}
		}
		var capture string
		host, ps, _ := net.SplitHostPort(mockSMTP(t, &capture))
		port, _ := strconv.Atoi(ps)
		sender := NewSMTP(SMTPConfig{Host: host, Port: port, TLS: TLSNone, Username: "test", AllowInsecureAuth: true})
		if err := sender.Send(context.Background(), m); !errors.Is(err, ErrSMTPUTF8Required) {
			t.Fatalf("blind=%t: %v", hidden, err)
		}
	}
}
