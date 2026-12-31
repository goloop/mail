# mail - reference

`mail` builds RFC 5322/MIME messages and delivers them over SMTP. Full English
reference; Ukrainian in [DOC.UK.md](DOC.UK.md).

## Contents

- [Addresses](#addresses)
- [Messages](#messages)
- [MIME structure](#mime-structure)
- [Senders](#senders)
- [SMTP configuration](#smtp-configuration)
- [Context and timeouts](#context-and-timeouts)
- [Scope](#scope)

## Rendering a message

Use `FailureNotice.Bytes` to render a permanent failure for one recipient.
Provide the original sender in `ReturnTo`, the failed address in `Recipient`
and an enhanced status like `5.1.1`. Only notify trusted senders, with a
null SMTP reverse path. The report includes the optional `OriginalID`,
without the original body. International addresses use RFC 6533.
`NewSMTP` returns `ErrSMTPUTF8Required` before authentication if the server
lacks SMTPUTF8 and an address or header needs it.

For SMTP TLS reporting, use `msg.TLSReportBytes(policy, submitter)` with a
plain text explanation and one JSON or gzip TLS report. It sets both
report domain headers and the multipart/report type. Sign the result.

Use `raw, err := msg.Bytes()` to obtain RFC 5322/MIME bytes for signing
or storage. Set From and at least one recipient. Keep Bcc in the envelope.
Each call creates a new Message-ID, so store the result once for retries,
or set [`MessageID`](#messages) if the message is built again.

## Addresses

```go
type Address struct {
	Name  string
	Email string
}
```

`String` formats the address per RFC 5322, encoding a non-ASCII display name as
an RFC 2047 encoded-word. `Validate` reports whether the email is non-empty and
parseable. Building a message validates every non-empty address (failing on the
first invalid one), skips empty entries, and requires at least one recipient
(`ErrNoRecipients`).

## Messages

```go
type Message struct {
	From        Address
	To, Cc, Bcc []Address
	ReplyTo     []Address
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
	Headers     map[string]string
	MessageID   string
}
```

`Headers` adds extra headers; structural and envelope headers (From, To, Cc,
Bcc, Reply-To, Subject, Date, Message-ID, MIME-Version, Content-*) cannot be
overridden. `Bcc` recipients receive the message but do not appear in the
headers.

`MessageID` sets the `Message-ID`, written as `local@domain` without angle
brackets. If a worker stops after the server accepts a message but before
the result is saved, the retry sends it again. A stable ID lets the
receiving side recognize the copy, although not every mailbox hides it.
Derive the ID from the event that caused the message:

```go
msg.MessageID = fmt.Sprintf("welcome.%d@example.com", userID)
```

Use a different ID for every message a person should receive separately.
The parts may contain ASCII letters, digits, dots and the symbols RFC 5322
allows in an atom. Anything else returns `ErrInvalidMessageID`.

## MIME structure

The body is chosen from `Text`/`HTML`:

| Content | Structure |
|---------|-----------|
| text only | `text/plain; charset=utf-8` |
| HTML only | `text/html; charset=utf-8` |
| both | `multipart/alternative` (plain then HTML) |
| any attachments | `multipart/mixed` wrapping the above |

Text parts are quoted-printable; attachments are base64 wrapped at 76 columns
with a sanitized filename. The subject is RFC 2047 encoded when it contains
non-ASCII characters. The current `Date` and a
`Message-ID` are always set. Both change on every build unless `MessageID` is
given, which fixes the identifier. The right side of a random `Message-ID` is the
domain of the From address when it is a plain host name, and the host name of
the machine otherwise.

## Senders

```go
type Sender interface {
	Send(ctx context.Context, msg Message) error
}
```

- `NewSMTP(SMTPConfig)` delivers over SMTP.
- `NewLogger(io.Writer)` writes the built message (development).
- `NewCapture()` records messages (tests): `Messages`, `Last`, `Reset`.

The `Send(ctx, sender, to, subject, text)` helper covers the fire-and-forget
plain-text case. To build a message you then customize (a named recipient, Cc,
attachments, an HTML part), use the `Text(to, subject, body)` or
`HTML(to, subject, html, text)` constructors instead of a struct literal:

```go
msg := mail.Text(mail.Address{Name: "Ada", Email: "ada@example.com"},
	"Welcome", "Your account is ready.")
msg.Cc = []mail.Address{{Email: "team@example.com"}}
err := sender.Send(ctx, msg)
```

## SMTP configuration

```go
type SMTPConfig struct {
	Host     string
	Port     int     // default 587
	Username string
	Password string
	From     Address // default From when a message has none
	TLS      TLSMode
	Timeout  time.Duration // default 10s

	AllowInsecureAuth bool // permit credentials over TLSNone (testing only)
}
```

`TLSMode` is `TLSStartTLS` (default), `TLSImplicit` (SMTPS, usually port 465) or
`TLSNone` (development only). When `Username` is set, `PLAIN` auth is attempted;
`net/smtp` only permits it over a TLS connection or to localhost, so pair auth
with `TLSImplicit`/`TLSStartTLS` in production - never send credentials over
`TLSNone` to a remote host. Credentials over `TLSNone` are refused with
`ErrInsecureAuth` unless you set `AllowInsecureAuth`, which is intended only for
local testing. With it set, AUTH PLAIN is sent to any host, including a test
server in another container.

The send sequence: validate sender/recipients, build the message, dial with the
timeout, upgrade to TLS if configured, authenticate, then `MAIL`/`RCPT`/`DATA`
and `QUIT`.

## Context and timeouts

The connection deadline is taken from the context deadline, or the configured
timeout when the context has none. Cancelling the context closes the connection
and aborts the exchange.

## Scope

`mail` does one send per call and returns the error. Retries, queues,
templating, bounce handling, inbound email and vendor APIs are out of scope.

## Release v1.1.0

Expose complete MIME bytes for signing and storage. Render SMTP TLS reports and delivery failure notifications.
