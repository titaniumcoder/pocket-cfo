package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withRenderedPDF(t *testing.T, number string) {
	t.Helper()
	mustMkdirAll(t, "build")
	if err := os.WriteFile(filepath.Join("build", number+".pdf"), []byte("%PDF"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setInvoiceMail(t *testing.T, tmpl map[string]any) {
	t.Helper()
	path := filepath.Join("data", "recipients", "0002.json")
	var doc map[string]any
	raw, _ := os.ReadFile(path)
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["invoice_mail"] = tmpl
	writeJSON(t, path, doc)
}

func TestMailGoesToTheBillingAddressWithTheClientsOwnSubject(t *testing.T) {
	withRepoDataCopy(t)
	withRenderedPDF(t, "INV-0000000002")
	setInvoiceMail(t, map[string]any{
		"subject": "Rechnung {number} – PO 4711 – {title}", "body": "Betrag {total} {currency}, fällig {due_date}, {hours} h.", "cc": []string{"ap@musterfirma.example"},
	})
	m, err := composeMail("INV-0000000002")
	if err != nil {
		t.Fatal(err)
	}
	if m.To != "rechnungen@musterfirma.example" || len(m.Cc) != 1 || m.PDF != filepath.Join("build", "INV-0000000002.pdf") {
		t.Errorf("mail = %+v", m)
	}
	if !strings.HasPrefix(m.Subject, "Rechnung INV-0000000002 – PO 4711 – ") || strings.Contains(m.Subject, "{") {
		t.Errorf("subject = %q", m.Subject)
	}
	if strings.Contains(m.Body, "{") || !strings.Contains(m.Body, "EUR") || !strings.Contains(m.Body, " h.") {
		t.Errorf("body = %q", m.Body)
	}
}

func TestMailWithoutATemplateUsesTheInvoiceLanguagesDefault(t *testing.T) {
	withRepoDataCopy(t)
	withRenderedPDF(t, "INV-0000000002")
	m, err := composeMail("INV-0000000002")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(m.Subject, "Rechnung INV-0000000002 – ") || m.Cc == nil {
		t.Errorf("mail = %+v", m)
	}
}

func TestMailWaitsForThePDF(t *testing.T) {
	withRepoDataCopy(t)
	_, err := composeMail("INV-0000000002")
	if !errors.Is(err, errPDFNotRendered) {
		t.Errorf("err = %v, want the PDF reported as not rendered yet", err)
	}
	if code := runMail([]string{"INV-0000000002"}); code != pdfNotRenderedYet {
		t.Errorf("exit = %d, want %d", code, pdfNotRenderedYet)
	}
}

func TestADraftIsNeverMailed(t *testing.T) {
	withRepoDataCopy(t)
	setInvoiceMail(t, map[string]any{"subject": "Rechnung {number}", "body": "Anbei."})
	path, err := writeNextDraft(2, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if code := runValidate([]string{"data"}); code != 0 {
		t.Fatalf("validate = %d: a template on the client must not leak into the invoice's snapshot", code)
	}
	number := strings.TrimSuffix(filepath.Base(path), ".json")
	withRenderedPDF(t, number)
	if _, err := composeMail(number); err == nil || !strings.Contains(err.Error(), "only an issued invoice") {
		t.Errorf("err = %v, want the draft refused", err)
	}
}
