package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
)

type previewDesk struct {
	t    *testing.T
	s    *server
	sent []mail.Message
	fail bool
}

func previewServer(t *testing.T) *previewDesk {
	t.Helper()
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	s := timesheetServer(t, "", nil)
	for _, dir := range []string{"templates", "static"} {
		copyDir(t, filepath.Join(repo, dir), dir)
	}
	d := &previewDesk{t: t, s: s}
	s.cfg.sesFromEmail = "noreply@example.com"
	s.cfg.inboundNotify = ownerAddress
	s.cfg.baseURL = "https://cfo.example.com"
	s.previews = &previewLedger{path: filepath.Join(t.TempDir(), "state", "previews.json")}
	s.sent = &sentStore{dir: t.TempDir()}
	s.sendMail = func(_ context.Context, m mail.Message) error {
		if d.fail {
			return errors.New("SES is down")
		}
		d.sent = append(d.sent, m)
		return nil
	}
	mustMkdirAll(t, buildDir)
	return d
}

func (d *previewDesk) start() []mail.Message {
	d.t.Helper()
	before := len(d.sent)
	d.s.announceNewPreviews(context.Background())
	return d.sent[before:]
}

func (d *previewDesk) draft(number, title string, doubts ...string) {
	d.t.Helper()
	raw, err := os.ReadFile(filepath.Join(invoicesDir, "INV-0000000002.json"))
	if err != nil {
		d.t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		d.t.Fatal(err)
	}
	doc["number"], doc["status"], doc["title"] = number, "draft", title
	if len(doubts) > 0 {
		doc["doubts"] = doubts
	}
	body, _ := json.MarshalIndent(doc, "", "  ")
	mustWriteFile(d.t, filepath.Join(invoicesDir, number+".json"), string(body))
}

func (d *previewDesk) edit(number, from, to string) {
	d.t.Helper()
	path := filepath.Join(invoicesDir, number+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		d.t.Fatal(err)
	}
	if !strings.Contains(string(raw), from) {
		d.t.Fatalf("%s has no %s", number, from)
	}
	mustWriteFile(d.t, path, strings.Replace(string(raw), from, to, 1))
}

func (d *previewDesk) render(number string) {
	d.t.Helper()
	invoices, err := stats.LoadInvoices(invoicesDir)
	if err != nil {
		d.t.Fatal(err)
	}
	manifest, err := render.LoadManifest(renderManifestPath)
	if err != nil {
		d.t.Fatal(err)
	}
	for _, inv := range invoices {
		if inv.Number != number {
			continue
		}
		totals, err := money.Compute(inv)
		if err != nil {
			d.t.Fatal(err)
		}
		html, err := render.HTML(inv, totals, nil)
		if err != nil {
			d.t.Fatal(err)
		}
		if inv.Status == invoice.InvoiceJsonStatusIssued {
			final := filepath.Join(buildDir, finalPDFName(number))
			mustWriteFile(d.t, final, "%PDF-1.4 final "+number)
			hash, err := render.HashPDFFile(final)
			if err != nil {
				d.t.Fatal(err)
			}
			manifest[finalPDFName(number)] = render.ManifestEntry{PDFHash: hash}
			continue
		}
		manifest[draftPDFName(number)] = render.ManifestEntry{HTMLHash: render.HashHTML(html)}
		mustWriteFile(d.t, filepath.Join(buildDir, draftPDFName(number)), "%PDF-1.4 "+number+" "+inv.Title)
	}
	if err := manifest.Save(renderManifestPath); err != nil {
		d.t.Fatal(err)
	}
}

func TestTheFirstStartRemembersTheDraftsThereAreWithoutMailingThem(t *testing.T) {
	d := previewServer(t)
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("the first start mailed %d previews", len(sent))
	}
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("an unchanged draft was mailed again: %d", len(sent))
	}
}

func TestANewDraftsPreviewIsMailedOnceWithItsPDFToTheOwnerOnly(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November", "The 14th could be an 8.")
	d.render("INV-0000000003")

	sent := d.start()
	if len(sent) != 1 {
		t.Fatalf("mailed %d previews, want 1", len(sent))
	}
	m := sent[0]
	if len(m.To) != 1 || m.To[0] != ownerAddress || len(m.Cc)+len(m.Bcc) != 0 || m.From != "noreply@example.com" {
		t.Errorf("the preview went to %v from %s", m.Recipients(), m.From)
	}
	if !strings.Contains(m.Subject, "INV-0000000003 preview ready") {
		t.Errorf("subject %q", m.Subject)
	}
	for _, want := range []string{"Title: November", "Check these", "could be an 8", "https://cfo.example.com/invoicing/drafts/INV-0000000003"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body misses %q:\n%s", want, m.Body)
		}
	}
	if len(m.Attachments) != 1 || m.Attachments[0].Name != "INV-0000000003-DRAFT.pdf" || !strings.HasPrefix(string(m.Attachments[0].Data), "%PDF") {
		t.Errorf("attachments = %+v", m.Attachments)
	}
	if again := d.start(); len(again) != 0 {
		t.Errorf("the same preview was mailed again on the next start")
	}
}

func TestAChangedDraftIsMailedAgainOnceItsNewPreviewIsLive(t *testing.T) {
	d := previewServer(t)
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.start()

	d.edit("INV-0000000003", `"due_date": "2026-01-22"`, `"due_date": "2026-01-29"`)
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("mailed %d previews before the changed draft was rendered", len(sent))
	}
	d.render("INV-0000000003")
	sent := d.start()
	if len(sent) != 1 || !strings.Contains(sent[0].Subject, "INV-0000000003 preview ready") {
		t.Fatalf("sent = %+v", sent)
	}
}

func TestAChangeThePDFDoesNotShowSendsNoNewPreview(t *testing.T) {
	d := previewServer(t)
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.start()

	d.draft("INV-0000000003", "November", "A doubt the PDF does not print.")
	d.render("INV-0000000003")
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("mailed %d previews for an unchanged PDF", len(sent))
	}
}

func TestAnInvoiceIssuedWithoutAPreviewMailIsNeverAnnouncedForSending(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.edit("INV-0000000003", `"status": "draft"`, `"status": "issued"`)
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("an issued invoice was mailed as a preview: %+v", sent[0].Subject)
	}
}

func TestAPreviewThatCouldNotBeMailedIsTriedAgainOnTheNextStart(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.fail = true
	d.start()
	d.fail = false
	if sent := d.start(); len(sent) != 1 {
		t.Fatalf("mailed %d previews after the failure, want 1", len(sent))
	}
}

func TestNoPreviewMailsWithoutTheOwnersAddress(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.s.cfg.inboundNotify = ""
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("mailed %d previews with no owner address", len(sent))
	}
}

func (d *previewDesk) issue(number string) {
	d.t.Helper()
	d.edit(number, `"status": "draft"`, `"status": "issued"`)
}

func TestAnIssuedDraftIsMailedAsReadyToSendOnceItsFinalPDFIsLive(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.start()

	d.issue("INV-0000000003")
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("mailed %d before the final PDF was rendered", len(sent))
	}
	d.render("INV-0000000003")
	sent := d.start()
	if len(sent) != 1 {
		t.Fatalf("mailed %d, want the one ready-to-send mail", len(sent))
	}
	m := sent[0]
	if len(m.To) != 1 || m.To[0] != ownerAddress || len(m.Cc)+len(m.Bcc) != 0 {
		t.Errorf("the ready-to-send mail went to %v", m.Recipients())
	}
	if !strings.Contains(m.Subject, "INV-0000000003 ready to send") {
		t.Errorf("subject %q", m.Subject)
	}
	for _, want := range []string{"Nothing has gone to the client", "https://cfo.example.com/invoicing/send/INV-0000000003"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body misses %q:\n%s", want, m.Body)
		}
	}
	if len(m.Attachments) != 1 || m.Attachments[0].Name != "INV-0000000003.pdf" || !strings.Contains(string(m.Attachments[0].Data), "final") {
		t.Errorf("attachments = %+v", m.Attachments)
	}
	if again := d.start(); len(again) != 0 {
		t.Errorf("the ready-to-send mail went out again on the next start")
	}
}

func TestAnIssuedInvoiceAlreadySentIsNotAnnouncedAsReadyToSend(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.start()

	d.issue("INV-0000000003")
	d.render("INV-0000000003")
	hash, err := render.HashPDFFile(filepath.Join(buildDir, finalPDFName("INV-0000000003")))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.s.sent.save("INV-0000000003", sentRecord{To: "client@example.com", PDFHash: hash}); err != nil {
		t.Fatal(err)
	}
	if sent := d.start(); len(sent) != 0 {
		t.Fatalf("mailed %d for an invoice already sent", len(sent))
	}
}

func TestAnIssuedInvoiceWhoseNumberWasSentBeforeIsStillAnnouncedAsReadyToSend(t *testing.T) {
	d := previewServer(t)
	d.start()
	d.draft("INV-0000000003", "November")
	d.render("INV-0000000003")
	d.start()
	if err := d.s.sent.save("INV-0000000003", sentRecord{To: "someone@else.example", PDFHash: "an earlier INV-0000000003"}); err != nil {
		t.Fatal(err)
	}

	d.issue("INV-0000000003")
	d.render("INV-0000000003")
	if sent := d.start(); len(sent) != 1 || !strings.Contains(sent[0].Subject, "ready to send") {
		t.Fatalf("sent = %d mails, want the ready-to-send one", len(sent))
	}
}
