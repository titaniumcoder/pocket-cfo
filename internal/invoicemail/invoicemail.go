package invoicemail

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/recipient"
)

type Template struct {
	Subject         string
	Body            string
	Cc              []string
	AttachTimesheet bool
}

type Mail struct {
	Invoice string   `json:"invoice"`
	To      string   `json:"to"`
	Cc      []string `json:"cc"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	HTML    string   `json:"html"`
	PDF     string   `json:"pdf"`

	AttachTimesheet bool `json:"attach_timesheet"`
}

var Placeholders = []string{"number", "title", "title_words", "issue_date", "due_date", "total", "currency", "hours"}

var placeholderPattern = regexp.MustCompile(`\{[^{}\s]*\}`)

func UnknownPlaceholders(text string) []string {
	known := map[string]bool{}
	for _, p := range Placeholders {
		known[p] = true
	}
	seen := map[string]bool{}
	var unknown []string
	for _, m := range placeholderPattern.FindAllString(text, -1) {
		name := strings.Trim(m, "{}")
		if !known[name] && !seen[name] {
			seen[name] = true
			unknown = append(unknown, m)
		}
	}
	sort.Strings(unknown)
	return unknown
}

func CheckTemplate(t recipient.RecipientJsonInvoiceMail) error {
	unknown := append(UnknownPlaceholders(t.Subject), UnknownPlaceholders(t.Body)...)
	if len(unknown) > 0 {
		return fmt.Errorf("invoice_mail uses %s; the known placeholders are {%s}", strings.Join(unknown, ", "), strings.Join(Placeholders, "}, {"))
	}
	if strings.ContainsAny(t.Subject, "\r\n") {
		return fmt.Errorf("invoice_mail's subject spans more than one line")
	}
	return nil
}

func TemplateFor(r recipient.RecipientJson, lang invoice.InvoiceJsonLanguage) Template {
	if r.InvoiceMail != nil {
		return Template{Subject: r.InvoiceMail.Subject, Body: r.InvoiceMail.Body, Cc: r.InvoiceMail.Cc, AttachTimesheet: r.InvoiceMail.AttachTimesheet != nil && *r.InvoiceMail.AttachTimesheet}
	}
	if t, ok := defaults[lang]; ok {
		return t
	}
	return defaults[invoice.InvoiceJsonLanguageEn]
}

var defaults = map[invoice.InvoiceJsonLanguage]Template{
	invoice.InvoiceJsonLanguageDe: {
		Subject: "Rechnung {number} – {title}",
		Body:    "Guten Tag\n\nAnbei die Rechnung {number} über {total} {currency}, zahlbar bis {due_date}.\n\nFreundliche Grüsse",
	},
	invoice.InvoiceJsonLanguageEn: {
		Subject: "Invoice {number} – {title}",
		Body:    "Hello\n\nPlease find attached invoice {number} for {total} {currency}, due on {due_date}.\n\nKind regards",
	},
	invoice.InvoiceJsonLanguageFr: {
		Subject: "Facture {number} – {title}",
		Body:    "Bonjour\n\nVeuillez trouver ci-joint la facture {number} de {total} {currency}, payable au {due_date}.\n\nMeilleures salutations",
	},
	invoice.InvoiceJsonLanguageBg: {
		Subject: "Фактура {number} – {title}",
		Body:    "Здравейте,\n\nПрилагам фактура {number} на стойност {total} {currency} с падеж {due_date}.\n\nПоздрави",
	},
}

func Compose(inv *invoice.InvoiceJson, r recipient.RecipientJson, sig *issuer.MailSignature, pdf string) (Mail, error) {
	if inv.Status != invoice.InvoiceJsonStatusIssued {
		return Mail{}, fmt.Errorf("%s is a %s, and only an issued invoice is mailed", inv.Number, inv.Status)
	}
	if inv.Recipient.Number != r.Number {
		return Mail{}, fmt.Errorf("%s is for recipient %d, not %d", inv.Number, inv.Recipient.Number, r.Number)
	}
	totals, err := money.Compute(inv)
	if err != nil {
		return Mail{}, err
	}
	values := map[string]string{
		"number":      inv.Number,
		"title":       inv.Title,
		"title_words": titleWords(inv.Title),
		"issue_date":  render.FormatDate(inv.IssueDate),
		"due_date":    render.FormatDate(inv.DueDate),
		"total":       render.FormatAmount(totals.GrandTotal),
		"currency":    string(inv.Currency),
		"hours":       billedHours(inv),
	}
	t := TemplateFor(r, inv.Language)
	cc := t.Cc
	if cc == nil {
		cc = []string{}
	}
	text, html, err := withSignature(fill(t.Body, values), sig)
	if err != nil {
		return Mail{}, err
	}
	return Mail{
		Invoice: inv.Number,
		To:      r.BillingAddress(),
		Cc:      cc,
		Subject: fill(t.Subject, values),
		Body:    text,
		HTML:    html,
		PDF:     pdf,

		AttachTimesheet: t.AttachTimesheet,
	}, nil
}

func fill(text string, values map[string]string) string {
	return placeholderPattern.ReplaceAllStringFunc(text, func(m string) string {
		if v, ok := values[strings.Trim(m, "{}")]; ok {
			return v
		}
		return m
	})
}

func billedHours(inv *invoice.InvoiceJson) string {
	sum := 0
	for _, l := range inv.Lines {
		if l.Type != invoice.LineTypeText && l.Quantity != nil && isHourUnit(l.Unit) {
			sum += *l.Quantity
		}
	}
	return fmt.Sprintf("%d.%02d", sum/100, sum%100)
}

func titleWords(title string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(title, "/", " ")), " ")
}

var hourUnits = map[string]bool{
	"h": true, "hr": true, "hrs": true, "hour": true, "hours": true,
	"std": true, "std.": true, "stunde": true, "stunden": true,
	"heure": true, "heures": true, "ч": true, "ч.": true, "час": true, "часа": true,
}

func isHourUnit(unit *string) bool {
	return unit != nil && hourUnits[strings.ToLower(strings.TrimSpace(*unit))]
}
