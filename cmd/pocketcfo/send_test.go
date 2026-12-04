package main

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
)

const invoiceSender = "Rico <rico@example.com>"

type outbox struct {
	mu   sync.Mutex
	sent []mail.Message
}

func sendServer(t *testing.T) (*server, *outbox) {
	t.Helper()
	s := timesheetServer(t, "", nil)
	copyDir(t, filepath.Join(repoRoot(t), "build"), "build")
	s.cfg.invoiceFromEmail = invoiceSender
	s.sendTmpl = mustPageTemplate(filepath.Join(repoRoot(t), "templates", "send.html"))
	s.indexTmpl = mustPageTemplate(filepath.Join(repoRoot(t), "templates", "index.html"))
	s.sent = &sentStore{dir: t.TempDir()}
	box := &outbox{}
	s.sendMail = func(_ context.Context, m mail.Message) error {
		box.mu.Lock()
		defer box.mu.Unlock()
		box.sent = append(box.sent, m)
		return nil
	}
	return s, box
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join(testSourceDir, "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

var testSourceDir, _ = os.Getwd()

func sendForm(t *testing.T, s *server, number string, form url.Values) int {
	t.Helper()
	return postForm(t, s, "/invoicing/send/"+number, form).Code
}

func previewSubject(t *testing.T, s *server, number string) (string, string) {
	t.Helper()
	w := uploadsRequest(t, s, http.MethodGet, "/invoicing/send/"+number, "admin", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /invoicing/send/%s = %d %s", number, w.Code, w.Body)
	}
	out, err := s.composeOutgoing(number)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	return out.mail.Subject, w.Body.String()
}

func TestSendingAnIssuedInvoiceMailsTheBillingAddressWithTheOwnerInBcc(t *testing.T) {
	s, box := sendServer(t)
	subject, page := previewSubject(t, s, "INV-0000000002")
	for _, want := range []string{"rechnungen@musterfirma.example", "INV-0000000002.pdf", "Send to rechnungen@musterfirma.example"} {
		if !strings.Contains(page, want) {
			t.Errorf("the preview misses %q", want)
		}
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}}); code != http.StatusSeeOther {
		t.Fatalf("send = %d", code)
	}
	if len(box.sent) != 1 {
		t.Fatalf("sent %d mails", len(box.sent))
	}
	m := box.sent[0]
	if m.From != invoiceSender || m.To[0] != "rechnungen@musterfirma.example" || m.Bcc[0] != invoiceSender || m.ReplyTo != invoiceSender {
		t.Errorf("addressed %+v", m)
	}
	if m.Subject != subject || len(m.Attachments) != 1 || m.Attachments[0].Name != "INV-0000000002.pdf" || len(m.Attachments[0].Data) == 0 {
		t.Errorf("subject %q, attachments %d", m.Subject, len(m.Attachments))
	}
	rec, _ := s.sent.load("INV-0000000002")
	if rec == nil || rec.To != "rechnungen@musterfirma.example" || rec.SentBy != "octocat" {
		t.Errorf("record %+v", rec)
	}
}

func TestASentInvoiceGoesAgainOnlyWhenAskedTo(t *testing.T) {
	s, box := sendServer(t)
	subject, _ := previewSubject(t, s, "INV-0000000002")
	sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}})
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}}); code != http.StatusConflict {
		t.Errorf("a second send without asking = %d, want 409", code)
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}, "again": {"yes"}}); code != http.StatusSeeOther {
		t.Errorf("send again = %d", code)
	}
	if len(box.sent) != 2 {
		t.Errorf("sent %d mails, want 2", len(box.sent))
	}
}

func TestTheSentRecordRemembersWhichPDFWentOut(t *testing.T) {
	s, _ := sendServer(t)
	subject, _ := previewSubject(t, s, "INV-0000000002")
	sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}})
	rec, _ := s.sent.load("INV-0000000002")
	want, err := render.HashPDFFile(filepath.Join("build", "INV-0000000002.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if rec == nil || rec.PDFHash != want {
		t.Errorf("record %+v, want the PDF hash %s", rec, want)
	}
}

func TestASendOfAnEarlierInvoiceWithTheSameNumberDoesNotCount(t *testing.T) {
	for name, earlier := range map[string]sentRecord{
		"recorded with its PDF":    {To: "rechnungen@musterfirma.example", PDFHash: "the hash of a PDF since deleted"},
		"recorded before the hash": {To: "billing@another-client.example", Subject: "Invoice INV-0000000002 for someone else"},
	} {
		t.Run(name, func(t *testing.T) {
			s, box := sendServer(t)
			if err := s.sent.save("INV-0000000002", earlier); err != nil {
				t.Fatal(err)
			}
			subject, page := previewSubject(t, s, "INV-0000000002")
			if strings.Contains(page, "send it again") || strings.Contains(page, "Last sent") {
				t.Errorf("the page treats the invoice as sent before")
			}
			if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}}); code != http.StatusSeeOther {
				t.Fatalf("send = %d, want it to go out without asking again", code)
			}
			if len(box.sent) != 1 {
				t.Errorf("sent %d mails", len(box.sent))
			}
		})
	}
}

func TestASendRecordedBeforeTheHashStillCountsForTheSameMail(t *testing.T) {
	s, _ := sendServer(t)
	subject, _ := previewSubject(t, s, "INV-0000000002")
	if err := s.sent.save("INV-0000000002", sentRecord{To: "rechnungen@musterfirma.example", Subject: subject}); err != nil {
		t.Fatal(err)
	}
	_, page := previewSubject(t, s, "INV-0000000002")
	if !strings.Contains(page, "send it again") {
		t.Error("the page does not ask before sending again")
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}}); code != http.StatusConflict {
		t.Errorf("send without asking = %d, want 409", code)
	}
}

func TestNothingIsSentWhenTheMailChangedSinceThePreview(t *testing.T) {
	s, box := sendServer(t)
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {"an older subject"}}); code != http.StatusConflict {
		t.Errorf("send = %d, want 409", code)
	}
	if len(box.sent) != 0 {
		t.Error("a mail went out")
	}
}

func TestADraftOrAStalePDFIsNeverSent(t *testing.T) {
	s, box := sendServer(t)
	pdf := filepath.Join(buildDir, "INV-0000000002.pdf")
	rendered, _ := os.ReadFile(pdf)
	os.WriteFile(pdf, append(rendered, []byte("\n% changed by hand\n")...), 0o600)
	_, page := previewPage(t, s, "INV-0000000002")
	if !strings.Contains(page, "rendered last") || strings.Contains(page, "Send to") {
		t.Error("a stale PDF is offered for sending")
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {"x"}}); code != http.StatusConflict {
		t.Errorf("send stale = %d, want 409", code)
	}
	os.WriteFile(pdf, rendered, 0o600)
	raw, _ := os.ReadFile(filepath.Join(invoicesDir, "INV-0000000002.json"))
	os.WriteFile(filepath.Join(invoicesDir, "INV-0000000002.json"), []byte(strings.Replace(string(raw), `"status": "issued"`, `"status": "draft"`, 1)), 0o600)
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {"x"}}); code != http.StatusConflict {
		t.Errorf("send draft = %d, want 409", code)
	}
	if len(box.sent) != 0 {
		t.Error("a mail went out")
	}
}

func previewPage(t *testing.T, s *server, number string) (int, string) {
	t.Helper()
	w := uploadsRequest(t, s, http.MethodGet, "/invoicing/send/"+number, "admin", nil, "")
	return w.Code, w.Body.String()
}

func TestOnlyAnAdminWithASenderConfiguredCanSend(t *testing.T) {
	s, box := sendServer(t)
	for _, permission := range []string{"readonly"} {
		if w := uploadsRequest(t, s, http.MethodGet, "/invoicing/send/INV-0000000002", permission, nil, ""); w.Code != http.StatusForbidden {
			t.Errorf("%s preview = %d, want 403", permission, w.Code)
		}
		if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/send/INV-0000000002", permission, strings.NewReader("subject=x"), "application/x-www-form-urlencoded"); w.Code != http.StatusForbidden {
			t.Errorf("%s send = %d, want 403", permission, w.Code)
		}
	}
	index := uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "")
	if !strings.Contains(index.Body.String(), `href="/invoicing/send/INV-0000000002"`) {
		t.Error("the invoice list has no send link for an admin")
	}
	s.cfg.invoiceFromEmail = ""
	if w := uploadsRequest(t, s, http.MethodGet, "/invoicing/send/INV-0000000002", "admin", nil, ""); w.Code != http.StatusForbidden {
		t.Errorf("preview without INVOICE_FROM_EMAIL = %d, want 403", w.Code)
	}
	index = uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "")
	if strings.Contains(index.Body.String(), "/invoicing/send/") {
		t.Error("a send link shows without INVOICE_FROM_EMAIL")
	}
	if w := uploadsRequest(t, s, http.MethodGet, "/invoicing/send/..%2Fetc", "admin", nil, ""); w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
		t.Errorf("a path in the number = %d", w.Code)
	}
	if len(box.sent) != 0 {
		t.Error("a mail went out")
	}
}
