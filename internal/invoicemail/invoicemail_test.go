package invoicemail

import (
	"reflect"
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
)

func TestUnknownPlaceholdersNamesEachTypoOnce(t *testing.T) {
	got := UnknownPlaceholders("{number} {nummer} {due} {nummer} {total} { not one }")
	if want := []string{"{due}", "{nummer}"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFillLeavesTextAroundPlaceholdersAlone(t *testing.T) {
	got := fill("Rechnung {number} – PO {4711} – {title}", map[string]string{"number": "INV-1", "title": "Nov"})
	if got != "Rechnung INV-1 – PO {4711} – Nov" {
		t.Errorf("got %q", got)
	}
}

func signature() *issuer.MailSignature {
	title, site, phone, mail := "Senior Software Engineer, Titanium Coder EOOD", "titaniumcoder.com", "+359 888 861617", "rico@example.com"
	return &issuer.MailSignature{Name: "Rico Metzger", Title: &title, Website: &site, Phone: &phone, Email: &mail}
}

func TestThePlainTextMailEndsWithTheSignatureAfterTheDashDashLine(t *testing.T) {
	text, _, err := withSignature("Guten Tag,\n\nanbei die Rechnung.\n", signature())
	if err != nil {
		t.Fatal(err)
	}
	want := "Guten Tag,\n\nanbei die Rechnung.\n\n-- \nRico Metzger\nSenior Software Engineer, Titanium Coder EOOD\ntitaniumcoder.com\n+359 888 861617\nrico@example.com"
	if text != want {
		t.Errorf("got %q", text)
	}
}

func TestTheHTMLMailLinksTheSignatureAndEscapesTheBody(t *testing.T) {
	_, html, err := withSignature("Hello <team>,\nline two\n\nBye", signature())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Hello &lt;team&gt;,<br>line two</p>",
		">Bye</p>",
		`href="https://titaniumcoder.com"`,
		`href="tel:&#43;359888861617"`,
		`href="mailto:rico@example.com"`,
		"border-left:4px solid #1f3a5f",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
}

func TestAnIssuerWithoutASignatureSendsTheBodyAlone(t *testing.T) {
	text, html, err := withSignature("Hi\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if text != "Hi" || strings.Contains(html, "<table") {
		t.Errorf("text %q html %q", text, html)
	}
}

func TestTitleWordsDropsTheSlashBetweenClientAndMonth(t *testing.T) {
	if got := titleWords("ORF / Dezember 2026"); got != "ORF Dezember 2026" {
		t.Errorf("got %q", got)
	}
}

func TestHoursCountOnlyLinesBilledInHours(t *testing.T) {
	hrs, std, pcs, eight, one := "hrs", "Std.", "Stk.", 800, 100
	inv := &invoice.InvoiceJson{Lines: []invoice.Line{
		{Quantity: &eight, Unit: &hrs}, {Quantity: &eight, Unit: &std}, {Quantity: &one, Unit: &pcs}, {Quantity: &one},
	}}
	if got := billedHours(inv); got != "16.00" {
		t.Errorf("billedHours = %s, want 16.00", got)
	}
}
