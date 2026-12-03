package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net/http"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

type Attachment struct {
	Name        string
	ContentType string
	Data        []byte
}

type Message struct {
	From        string
	To          []string
	Cc          []string
	Bcc         []string
	ReplyTo     string
	Subject     string
	Body        string
	HTML        string
	Attachments []Attachment
}

func (m Message) Recipients() []string {
	var all []string
	all = append(all, m.To...)
	all = append(all, m.Cc...)
	return append(all, m.Bcc...)
}

func Compose(m Message, now time.Time) ([]byte, error) {
	if m.From == "" || len(m.To) == 0 {
		return nil, errors.New("a mail needs a sender and at least one recipient")
	}
	if strings.ContainsAny(m.Subject, "\r\n") {
		return nil, errors.New("the subject spans more than one line")
	}
	for _, a := range append(append(append([]string{m.From, m.ReplyTo}, m.To...), m.Cc...), m.Bcc...) {
		if a == "" {
			continue
		}
		if _, err := netmail.ParseAddress(a); err != nil {
			return nil, fmt.Errorf("%q is not a mail address: %v", a, err)
		}
	}
	var b bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&b, "%s: %s\r\n", name, value) }
	header("From", m.From)
	header("To", strings.Join(m.To, ", "))
	if len(m.Cc) > 0 {
		header("Cc", strings.Join(m.Cc, ", "))
	}
	if m.ReplyTo != "" {
		header("Reply-To", m.ReplyTo)
	}
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", now.Format(time.RFC1123Z))
	header("MIME-Version", "1.0")
	if len(m.Attachments) == 0 {
		writeBody(&b, m)
		return b.Bytes(), nil
	}
	boundary := newBoundary()
	header("Content-Type", fmt.Sprintf("multipart/mixed; boundary=%q", boundary))
	b.WriteString("\r\n--" + boundary + "\r\n")
	writeBody(&b, m)
	for _, a := range m.Attachments {
		b.WriteString("\r\n--" + boundary + "\r\n")
		contentType := a.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		fmt.Fprintf(&b, "Content-Type: %s\r\n", mime.FormatMediaType(contentType, map[string]string{"name": a.Name}))
		fmt.Fprintf(&b, "Content-Disposition: %s\r\n", mime.FormatMediaType("attachment", map[string]string{"filename": a.Name}))
		b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		writeBase64Lines(&b, a.Data)
	}
	b.WriteString("\r\n--" + boundary + "--\r\n")
	return b.Bytes(), nil
}

func writeBody(b *bytes.Buffer, m Message) {
	if m.HTML == "" {
		writeTextPart(b, "text/plain", m.Body)
		return
	}
	boundary := newBoundary()
	fmt.Fprintf(b, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)
	b.WriteString("--" + boundary + "\r\n")
	writeTextPart(b, "text/plain", m.Body)
	b.WriteString("\r\n--" + boundary + "\r\n")
	writeTextPart(b, "text/html", m.HTML)
	b.WriteString("\r\n--" + boundary + "--\r\n")
}

func writeTextPart(b *bytes.Buffer, contentType, body string) {
	fmt.Fprintf(b, "Content-Type: %s; charset=utf-8\r\n", contentType)
	b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	w := quotedprintable.NewWriter(b)
	w.Write([]byte(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")))
	w.Close()
	b.WriteString("\r\n")
}

func writeBase64Lines(b *bytes.Buffer, data []byte) {
	encoded := base64.StdEncoding.EncodeToString(data)
	for len(encoded) > 76 {
		b.WriteString(encoded[:76] + "\r\n")
		encoded = encoded[76:]
	}
	b.WriteString(encoded + "\r\n")
}

func newBoundary() string {
	var r [12]byte
	rand.Read(r[:])
	return "pocketcfo-" + hex.EncodeToString(r[:])
}

func Send(ctx context.Context, httpClient *http.Client, region string, m Message) error {
	raw, err := Compose(m, time.Now())
	if err != nil {
		return err
	}
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region), config.WithHTTPClient(httpClient))
	if err != nil {
		return fmt.Errorf("load aws config: %w", err)
	}
	_, err = ses.NewFromConfig(awsCfg).SendRawEmail(ctx, &ses.SendRawEmailInput{
		Source:       aws.String(m.From),
		Destinations: m.Recipients(),
		RawMessage:   &types.RawMessage{Data: raw},
	})
	if err != nil {
		return fmt.Errorf("ses SendRawEmail: %w", err)
	}
	return nil
}
