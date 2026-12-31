package mail

// Attachment is a file attached to a message.
type Attachment struct {
	Filename    string
	ContentType string // defaults to application/octet-stream
	Data        []byte
}

// Message is an email to be built and sent. Text and/or HTML set the body;
// providing both yields a multipart/alternative message. Any attachments wrap
// the body in multipart/mixed.
type Message struct {
	From        Address
	To          []Address
	Cc          []Address
	Bcc         []Address
	ReplyTo     []Address
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
	Headers     map[string]string // extra headers (structural headers win)

	// MessageID sets the Message-ID, written as "local@domain" without
	// angle brackets. Derive it from the event that caused the message to
	// keep it the same when a retry builds the message again. An empty
	// value selects a random one for every build.
	MessageID string
}

// Text builds a plain-text message to one recipient. It covers the common
// case in one call; set Cc, Bcc, attachments or an HTML part on the returned
// value for anything more.
//
//	msg := mail.Text(
//	    mail.Address{Name: "Ada", Email: "ada@example.com"},
//	    "Welcome", "Your account is ready.")
func Text(to Address, subject, body string) Message {
	return Message{To: []Address{to}, Subject: subject, Text: body}
}

// HTML builds an HTML message to one recipient. Pass a plain-text alternative
// in text (empty for none); when set, the message is multipart/alternative.
func HTML(to Address, subject, html, text string) Message {
	return Message{To: []Address{to}, Subject: subject, HTML: html, Text: text}
}

// clone returns a deep copy: the address slices, the headers map and each
// attachment's bytes are copied, so mutating the original after cloning cannot
// change the copy.
func (m Message) clone() Message {
	cp := m
	cp.To = append([]Address(nil), m.To...)
	cp.Cc = append([]Address(nil), m.Cc...)
	cp.Bcc = append([]Address(nil), m.Bcc...)
	cp.ReplyTo = append([]Address(nil), m.ReplyTo...)
	if m.Attachments != nil {
		cp.Attachments = make([]Attachment, len(m.Attachments))
		for i, a := range m.Attachments {
			a.Data = append([]byte(nil), a.Data...)
			cp.Attachments[i] = a
		}
	}
	if m.Headers != nil {
		cp.Headers = make(map[string]string, len(m.Headers))
		for k, v := range m.Headers {
			cp.Headers[k] = v
		}
	}
	return cp
}

// recipients returns the envelope recipient emails (To + Cc + Bcc).
func (m Message) recipients() []string {
	out := make([]string, 0, len(m.To)+len(m.Cc)+len(m.Bcc))
	for _, grp := range [][]Address{m.To, m.Cc, m.Bcc} {
		for _, a := range grp {
			if a.Email != "" {
				out = append(out, a.Email)
			}
		}
	}
	return out
}

// Bytes renders one RFC 5322/MIME message for signing or storage. It requires
// an explicit From address and at least one recipient. Bcc recipients belong
// to the transport envelope and are omitted from the output. Each invocation
// creates a new Message-ID unless m.MessageID is set. Reuse the returned
// bytes for delivery retries.
func (m Message) Bytes() ([]byte, error) {
	if m.From.Email == "" {
		return nil, ErrEmptyAddress
	}
	data, err := m.build()
	if err != nil {
		return nil, err
	}
	if len(data) < 2 || data[len(data)-2] != '\r' || data[len(data)-1] != '\n' {
		data = append(data, '\r', '\n')
	}
	return data, nil
}
