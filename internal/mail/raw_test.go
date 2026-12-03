package mail

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"strings"
	"testing"
	"time"
)

var when = time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC)

func TestTheComposedMailReadsBackWithItsAttachmentAndWithoutTheBcc(t *testing.T) {
	pdf := bytes.Repeat([]byte("%PDF-1.4 binary \x00\xff"), 40)
	raw, err := Compose(Message{
		From: "Rico <rico@example.com>", To: []string{"billing@client.example"}, Cc: []string{"acct@client.example"},
		Bcc: []string{"rico@example.com"}, ReplyTo: "rico@example.com",
		Subject: "Rechnung INV-0000000011 – ORF / Dezember 2026", Body: "Guten Tag\n\nAnbei die Rechnung.",
		Attachments: []Attachment{{Name: "INV-0000000011.pdf", ContentType: "application/pdf", Data: pdf}},
	}, when)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Header.Get("Bcc") != "" || bytes.Contains(raw, []byte("Bcc")) {
		t.Error("the Bcc shows in the mail")
	}
	subject, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if subject != "Rechnung INV-0000000011 – ORF / Dezember 2026" {
		t.Errorf("subject %q", subject)
	}
	if msg.Header.Get("Cc") != "acct@client.example" || msg.Header.Get("Reply-To") != "rico@example.com" {
		t.Errorf("headers %v", msg.Header)
	}
	_, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	parts := multipart.NewReader(msg.Body, params["boundary"])
	text, err := parts.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(text)
	if !strings.Contains(string(body), "Anbei die Rechnung.") {
		t.Errorf("body %q", body)
	}
	attachment, err := parts.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if attachment.FileName() != "INV-0000000011.pdf" {
		t.Errorf("file name %q", attachment.FileName())
	}
	got, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, attachment))
	if !bytes.Equal(got, pdf) {
		t.Error("the attachment does not survive the round trip")
	}
}

func TestEveryRecipientIsAddressedIncludingTheBcc(t *testing.T) {
	m := Message{To: []string{"a@x.example"}, Cc: []string{"b@x.example"}, Bcc: []string{"c@x.example"}}
	if got := strings.Join(m.Recipients(), ","); got != "a@x.example,b@x.example,c@x.example" {
		t.Errorf("recipients %s", got)
	}
}

func TestAMailWithAnInjectedHeaderOrABadAddressIsRefused(t *testing.T) {
	for name, m := range map[string]Message{
		"subject":    {From: "a@x.example", To: []string{"b@x.example"}, Subject: "hi\r\nBcc: evil@x.example"},
		"to":         {From: "a@x.example", To: []string{"b@x.example\r\nBcc: evil@x.example"}},
		"no to":      {From: "a@x.example"},
		"no from":    {To: []string{"b@x.example"}},
		"bad cc":     {From: "a@x.example", To: []string{"b@x.example"}, Cc: []string{"not an address"}},
		"bad replyt": {From: "a@x.example", To: []string{"b@x.example"}, ReplyTo: "nope"},
	} {
		if _, err := Compose(m, when); err == nil {
			t.Errorf("%s: composed", name)
		}
	}
}
