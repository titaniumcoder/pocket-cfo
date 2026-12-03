package invoicemail

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
)

type signatureLine struct {
	Text string
	Link template.URL
}

type signatureCard struct {
	Name  string
	Lines []signatureLine
}

var htmlMail = template.Must(template.New("mail").Parse(`<!DOCTYPE html>
<html><body style="margin:0;padding:16px;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:1.5;color:#222">
{{range .Paragraphs}}<p style="margin:0 0 1em">{{range $i, $l := .}}{{if $i}}<br>{{end}}{{$l}}{{end}}</p>
{{end}}{{with .Signature}}<table role="presentation" cellpadding="0" cellspacing="0" style="border-collapse:collapse;margin-top:1.5em">
<tr><td style="border-left:4px solid #1f3a5f;padding:2px 0 2px 14px;font-size:13px;line-height:1.6;color:#444">
<div style="font-size:16px;font-weight:bold;color:#1f3a5f">{{.Name}}</div>
{{range .Lines}}<div>{{if .Link}}<a href="{{.Link}}" style="color:#1f3a5f;text-decoration:none">{{.Text}}</a>{{else}}{{.Text}}{{end}}</div>
{{end}}</td></tr></table>
{{end}}</body></html>
`))

func cardOf(sig *issuer.MailSignature) *signatureCard {
	if sig == nil {
		return nil
	}
	card := &signatureCard{Name: sig.Name}
	add := func(text *string, link func(string) string) {
		if text == nil || strings.TrimSpace(*text) == "" {
			return
		}
		l := signatureLine{Text: strings.TrimSpace(*text)}
		if link != nil {
			l.Link = template.URL(link(l.Text))
		}
		card.Lines = append(card.Lines, l)
	}
	add(sig.Title, nil)
	add(sig.Website, websiteLink)
	add(sig.Phone, func(p string) string { return "tel:" + strings.Join(strings.Fields(p), "") })
	add(sig.Email, func(e string) string { return "mailto:" + e })
	return card
}

func websiteLink(site string) string {
	if strings.HasPrefix(site, "http://") || strings.HasPrefix(site, "https://") {
		return site
	}
	return "https://" + site
}

func textSignature(card *signatureCard) string {
	if card == nil {
		return ""
	}
	lines := []string{"-- ", card.Name}
	for _, l := range card.Lines {
		lines = append(lines, l.Text)
	}
	return strings.Join(lines, "\n")
}

func paragraphsOf(body string) [][]string {
	var paragraphs [][]string
	for _, p := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n\n") {
		if p = strings.Trim(p, "\n"); p != "" {
			paragraphs = append(paragraphs, strings.Split(p, "\n"))
		}
	}
	return paragraphs
}

func withSignature(body string, sig *issuer.MailSignature) (text, html string, err error) {
	card := cardOf(sig)
	text = strings.TrimRight(body, "\n")
	if card != nil {
		text += "\n\n" + textSignature(card)
	}
	var b bytes.Buffer
	err = htmlMail.Execute(&b, struct {
		Paragraphs [][]string
		Signature  *signatureCard
	}{paragraphsOf(body), card})
	return text, b.String(), err
}
