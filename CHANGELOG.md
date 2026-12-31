# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.2.1] - 2026-12-31

- Reject an email address with a space or an angle bracket. Such an address passed `Validate`, and in the SMTP envelope `a@example.org> <b@example.com` named another recipient.
- `Send` keeps the context error in the chain when a canceled context stops the exchange, so `errors.Is(err, context.Canceled)` works.

## [1.2.0] - 2026-12-31

- Add `Message.MessageID` to keep the same `Message-ID` when a retry builds the message again. An invalid value returns `ErrInvalidMessageID`. Without it the ID stays random.

## [1.1.1] - 2026-12-29

- `AllowInsecureAuth` now authenticates against any host over `TLSNone`. It used to work for localhost only and fail with "unencrypted connection" elsewhere.
- The `Message-ID` uses the domain of the From address instead of the host name of the machine.

## [1.1.0] - 2026-12-23

- Render RFC 3464 and RFC 6533 failure notifications for one recipient.
- Preserve international reply identifiers. Check SMTPUTF8 before authentication.
- Add `Message.TLSReportBytes` for RFC 8460 report delivery.
- Add `Message.Bytes` for signing and persisting complete messages.

## [1.0.0] - 2026-10-18

Encode attachments in one buffer and interrupt SMTP setup on cancellation. The v1 release keeps the existing import path and public API. Future incompatible changes require a new major version.

## [0.3.0] - 2026-07-12

### Added
- `Text(to, subject, body)` and `HTML(to, subject, html, text)` build a
  single-recipient message in one call, filling the gap between a raw `Message`
  struct literal and the fire-and-forget `Send` helper: the result is a normal
  `Message` you can enrich with Cc, Bcc or attachments before sending.

## [0.2.0] - 2026-07-12

### Security
- SMTP credentials are no longer sent over an unencrypted connection by
  default. When `TLS` is `TLSNone` and `Username` is set, `Send` returns
  `ErrInsecureAuth` unless the new `SMTPConfig.AllowInsecureAuth` is set, which
  is intended only for local testing. This can break a configuration that
  relied on cleartext auth; move it to `TLSStartTLS`/`TLSImplicit` or opt in.

### Fixed
- A failed `QUIT` after the server accepted the message (context cancel, dirty
  close) is no longer reported as a delivery failure, so a retrying caller does
  not send a duplicate.
- A `RCPT` error for a `Bcc` recipient no longer includes the address, so a
  caller that logs or shows the error cannot leak a blind recipient.
- `crypto/rand` failure when generating a MIME boundary or `Message-Id` is now
  returned from `build` instead of being ignored, so a body can never be
  framed with a deterministic (all-zero) boundary.
- An attachment filename is bounded to 200 bytes (keeping a short extension),
  so a very long name cannot produce a `Content-Type`/`Content-Disposition`
  line a MIME parser rejects.
- `CaptureSender.Messages` and `Last` now return a deep copy, so a caller that
  mutates the returned messages cannot corrupt the captured state.

## [0.1.0]

First release: RFC 5322/MIME message building and SMTP delivery on the standard
library, with logger and capture transports for development and tests.
