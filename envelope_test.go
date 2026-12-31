package mail

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

// An address goes into MAIL FROM and RCPT TO as is, so it must not be able to
// close the angle bracket and name another recipient.
func TestAddressCannotLeaveEnvelope(t *testing.T) {
	for _, email := range []string{
		"other@example.org> <x@example.com",
		"a> SIZE=1 <x@example.com",
		"a b@example.com",
	} {
		if err := (Address{Email: email}).Validate(); err == nil {
			t.Errorf("Validate(%q) = nil", email)
		}
		capture := NewCapture()
		if err := capture.Send(context.Background(), Text(Address{Email: email}, "s", "b")); err == nil {
			t.Errorf("Send to %q succeeded", email)
		}
	}
	for _, email := range []string{"a.b+c@example.com", "o'neil@example.com"} {
		if err := (Address{Email: email}).Validate(); err != nil {
			t.Errorf("Validate(%q) = %v", email, err)
		}
	}
}

// A send stopped by its context reports the context error.
func TestSendCanceled(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		conn, err := l.Accept() // the server never greets
		if err != nil {
			return
		}
		defer conn.Close()
		time.Sleep(20 * time.Millisecond)
		cancel()
		_, _ = conn.Read(make([]byte, 1))
	}()

	sender := NewSMTP(SMTPConfig{
		Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, TLS: TLSNone,
		From: Address{Email: "from@example.com"},
	})
	err = sender.Send(ctx, Text(Address{Email: "to@example.com"}, "s", "b"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled in the chain", err)
	}
}
