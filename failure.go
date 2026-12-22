package mail

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"net/textproto"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// FailureNotice is a single-recipient delivery failure. ReturnTo is the
// original sender, Recipient the failed destination and OriginalID an
// optional Message-ID without angle brackets. Set Subject and Text for the
// reader. Diagnostic, if present, is one line of SMTP reply text.
type FailureNotice struct {
	ReportingMTA, ReturnTo, Recipient string
	Subject, Text                     string
	Status, Diagnostic, OriginalID    string
}

var permanentStatus = regexp.MustCompile(`^5\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})$`)

func containsUTF8(v string) bool {
	return strings.IndexFunc(v, func(r rune) bool { return r >= utf8.RuneSelf }) >= 0
}

func noticeAddress(s string) bool {
	local, domain, ok := strings.Cut(s, "@")
	if !ok || len(s) > 254 || len(local) > 64 || local == "" || domain == "" || !utf8.ValidString(s) ||
		strings.ContainsAny(s, "<>\"[]\\") || strings.ContainsFunc(s, unicode.IsSpace) || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	a, e := mail.ParseAddress(s)
	return e == nil && a.Address == s && a.Name == ""
}

// Bytes renders a multipart/report under RFC 3464 or RFC 6533. It includes
// no original content beyond OriginalID. Use a null reverse path for SMTP.
// Only generate notices for trusted senders. This method does not determine
// whether a sender is authorized or a failure should trigger a notification.
func (n FailureNotice) Bytes() ([]byte, error) {
	if !validReportHost(n.ReportingMTA) || !noticeAddress(n.ReturnTo) || !noticeAddress(n.Recipient) ||
		!permanentStatus.MatchString(n.Status) || n.Subject == "" || n.Text == "" || !utf8.ValidString(n.Text) ||
		strings.ContainsRune(n.Text, 0) || len(n.Subject) > 512 || len(n.Diagnostic) > 850 || len(n.OriginalID) > 512 {
		return nil, errors.New("mail: invalid delivery failure")
	}
	for _, s := range []string{n.Subject, n.Diagnostic, n.OriginalID} {
		if !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
			return nil, errors.New("mail: invalid failure field")
		}
	}
	if n.OriginalID != "" && (!strings.Contains(n.OriginalID, "@") || strings.ContainsAny(n.OriginalID, "<>") ||
		strings.ContainsFunc(n.OriginalID, unicode.IsSpace)) {
		return nil, errors.New("mail: invalid original message ID")
	}
	report, addressType, encoding := "delivery-status", "rfc822", "7bit"
	if containsUTF8(n.Recipient) || containsUTF8(n.ReturnTo) || containsUTF8(n.Diagnostic) || containsUTF8(n.OriginalID) {
		report, encoding = "global-delivery-status", "8bit"
		if containsUTF8(n.Recipient) {
			addressType = "utf-8"
		}
	}
	h := textproto.MIMEHeader{}
	h.Set("From", "Mail Delivery System <postmaster@"+n.ReportingMTA+">")
	h.Set("To", "<"+n.ReturnTo+">")
	h.Set("Auto-Submitted", "auto-replied")
	h.Set("Date", time.Now().Format(dateLayout))
	h.Set("Message-ID", "<"+rand.Text()+"@"+n.ReportingMTA+">")
	h.Set("Subject", mime.QEncoding.Encode("utf-8", n.Subject))
	h.Set("MIME-Version", "1.0")
	h.Set("Content-Transfer-Encoding", encoding)
	var status strings.Builder
	fmt.Fprintf(&status, "Reporting-MTA: dns; %s\r\n\r\nFinal-Recipient: %s; %s\r\nAction: failed\r\nStatus: %s\r\n", n.ReportingMTA, addressType, n.Recipient, n.Status)
	if n.Diagnostic != "" {
		fmt.Fprintf(&status, "Diagnostic-Code: smtp; %s\r\n", n.Diagnostic)
	}
	root := entity{header: h, mediaType: "multipart/report; report-type=" + report, parts: []entity{
		textLeaf("text/plain", n.Text),
		{header: textproto.MIMEHeader{"Content-Type": {"message/" + report}, "Content-Transfer-Encoding": {encoding}}, body: []byte(status.String())},
	}}
	if n.OriginalID != "" {
		kind := "text/rfc822-headers"
		if containsUTF8(n.OriginalID) {
			kind = "message/global-headers"
		}
		root.parts = append(root.parts, entity{header: textproto.MIMEHeader{"Content-Type": {kind}, "Content-Transfer-Encoding": {encoding}}, body: []byte("Message-ID: <" + n.OriginalID + ">\r\n")})
	}
	var buf bytes.Buffer
	if e := render(&buf, root); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
