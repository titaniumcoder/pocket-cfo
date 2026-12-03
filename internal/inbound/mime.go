package inbound

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
)

type Attachment struct {
	Name        string
	ContentType string
	Data        []byte
}

type Contents struct {
	Text        string
	Attachments []Attachment
}

const maxNesting = 8

func Read(raw []byte) (Contents, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Contents{}, fmt.Errorf("the mail does not parse: %v", err)
	}
	var c Contents
	err = c.walk(textproto.MIMEHeader(msg.Header), msg.Body, 0)
	return c, err
}

func (c *Contents) walk(header textproto.MIMEHeader, body io.Reader, depth int) error {
	if depth > maxNesting {
		return errors.New("the mail nests deeper than pocket-cfo reads")
	}
	mediaType, params, err := mime.ParseMediaType(header.Get("Content-Type"))
	if err != nil {
		mediaType, params = "text/plain", map[string]string{}
	}
	switch {
	case strings.HasPrefix(mediaType, "multipart/"):
		reader := multipart.NewReader(body, params["boundary"])
		for {
			part, err := reader.NextRawPart()
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("reading a %s part: %v", mediaType, err)
			}
			if err := c.walk(part.Header, part, depth+1); err != nil {
				return err
			}
		}
	case mediaType == "message/rfc822":
		inner, err := mail.ReadMessage(decoded(header, body))
		if err != nil {
			return fmt.Errorf("reading a forwarded mail: %v", err)
		}
		return c.walk(textproto.MIMEHeader(inner.Header), inner.Body, depth+1)
	}
	data, err := io.ReadAll(decoded(header, body))
	if err != nil {
		return fmt.Errorf("decoding a %s part: %v", mediaType, err)
	}
	if name := fileName(header, params); name != "" {
		c.Attachments = append(c.Attachments, Attachment{Name: name, ContentType: mediaType, Data: data})
		return nil
	}
	if mediaType == "text/plain" && c.Text == "" {
		c.Text = strings.TrimSpace(string(data))
	}
	return nil
}

func decoded(header textproto.MIMEHeader, body io.Reader) io.Reader {
	switch strings.ToLower(strings.TrimSpace(header.Get("Content-Transfer-Encoding"))) {
	case "base64":
		return base64.NewDecoder(base64.StdEncoding, body)
	case "quoted-printable":
		return quotedprintable.NewReader(body)
	}
	return body
}

var wordDecoder = mime.WordDecoder{}

func fileName(header textproto.MIMEHeader, typeParams map[string]string) string {
	name := ""
	if _, params, err := mime.ParseMediaType(header.Get("Content-Disposition")); err == nil {
		name = params["filename"]
	}
	if name == "" {
		name = typeParams["name"]
	}
	if decodedName, err := wordDecoder.DecodeHeader(name); err == nil {
		name = decodedName
	}
	return strings.TrimSpace(name)
}
