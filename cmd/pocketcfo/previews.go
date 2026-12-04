package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
)

const previewAnnouncementTimeout = 2 * time.Minute

type previewLedger struct{ path string }

func openPreviewLedger(cfg config) *previewLedger {
	if cfg.stateDir == "" {
		return nil
	}
	return &previewLedger{path: filepath.Join(cfg.stateDir, "previews.json")}
}

func (l *previewLedger) load() (announced map[string]string, startedBefore bool, err error) {
	raw, err := os.ReadFile(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	announced = map[string]string{}
	return announced, true, json.Unmarshal(raw, &announced)
}

func (l *previewLedger) save(announced map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return err
	}
	body, err := json.MarshalIndent(announced, "", "  ")
	if err != nil {
		return err
	}
	return writeWhole(l.path, body)
}

type livePreview struct {
	inv         *invoice.InvoiceJson
	fingerprint string
}

func (p livePreview) issued() bool { return p.inv.Status == invoice.InvoiceJsonStatusIssued }

func (p livePreview) rendered() bool { return p.fingerprint != "" }

func draftPDFName(number string) string { return number + "-DRAFT.pdf" }

func finalPDFName(number string) string { return number + ".pdf" }

func (s *server) livePreviews() ([]livePreview, error) {
	invoices, err := stats.LoadInvoices(invoicesDir)
	if err != nil {
		return nil, err
	}
	manifest, err := render.LoadManifest(renderManifestPath)
	if err != nil {
		return nil, err
	}
	var live []livePreview
	for _, inv := range invoices {
		if !s.awaitsTheOwner(inv) {
			continue
		}
		p := livePreview{inv: inv}
		totals, err := money.Compute(inv)
		if err == nil && render.IsCurrent(inv, totals, manifest, buildDir) {
			p.fingerprint = renderedFingerprint(inv, manifest)
		}
		live = append(live, p)
	}
	return live, nil
}

func (s *server) awaitsTheOwner(inv *invoice.InvoiceJson) bool {
	switch inv.Status {
	case invoice.InvoiceJsonStatusDraft:
		return true
	case invoice.InvoiceJsonStatusIssued:
		out, _ := s.composeOutgoing(inv.Number)
		rec, err := s.sentRecordOf(inv.Number, out)
		return err != nil || rec == nil
	}
	return false
}

func renderedFingerprint(inv *invoice.InvoiceJson, manifest render.Manifest) string {
	if inv.Status == invoice.InvoiceJsonStatusIssued {
		return "issued:" + manifest[finalPDFName(inv.Number)].PDFHash
	}
	return manifest[draftPDFName(inv.Number)].HTMLHash
}

func (s *server) ownerNotifyAddress() string {
	if s.cfg.sesFromEmail == "" {
		return ""
	}
	return s.cfg.inboundNotify
}

func (s *server) announceNewPreviews(ctx context.Context) {
	if s.previews == nil || s.ownerNotifyAddress() == "" {
		log.Printf("previews: no preview mails: STATE_DIR, SES_FROM_EMAIL or INBOUND_NOTIFY_EMAIL is unset")
		return
	}
	announced, startedBefore, err := s.previews.load()
	if err != nil {
		log.Printf("previews: reading what was announced: %v", err)
		return
	}
	live, err := s.livePreviews()
	if err != nil {
		log.Printf("previews: reading the invoices: %v", err)
		return
	}
	next := make(map[string]string, len(live))
	for _, p := range live {
		number := p.inv.Number
		previous, known := announced[number]
		if !p.rendered() || (p.issued() && !known) {
			if known {
				next[number] = previous
			}
			continue
		}
		next[number] = p.fingerprint
		if !startedBefore || previous == p.fingerprint {
			continue
		}
		if err := s.mailPreview(ctx, p); err != nil {
			log.Printf("previews: mailing %s: %v", number, err)
			keepTheOldFingerprintSoTheNextStartRetries(next, announced, number)
			continue
		}
		log.Printf("previews: mailed %s", number)
	}
	if err := s.previews.save(next); err != nil {
		log.Printf("previews: recording what was announced: %v", err)
	}
}

func keepTheOldFingerprintSoTheNextStartRetries(next, announced map[string]string, number string) {
	if old, ok := announced[number]; ok {
		next[number] = old
		return
	}
	delete(next, number)
}

func (s *server) mailPreview(ctx context.Context, p livePreview) error {
	name, subject, body := draftPDFName(p.inv.Number), "", ""
	if p.issued() {
		name = finalPDFName(p.inv.Number)
		subject, body = s.readyToSendMail(p.inv)
	} else {
		subject, body = s.previewMail(p.inv)
	}
	pdf, err := os.ReadFile(filepath.Join(buildDir, name))
	if err != nil {
		return err
	}
	return s.sendMail(ctx, mail.Message{
		From: s.cfg.sesFromEmail, To: []string{s.ownerNotifyAddress()}, Subject: subject, Body: body,
		Attachments: []mail.Attachment{{Name: name, ContentType: "application/pdf", Data: pdf}},
	})
}

func (s *server) previewMail(inv *invoice.InvoiceJson) (string, string) {
	subject, facts := s.mailFacts(inv, "preview ready")
	link := s.cfg.baseURL + "/invoicing/drafts/" + inv.Number
	return subject, fmt.Sprintf("The draft PDF of %s is live; it is attached.\n\n%s%s\n\nCheck and edit the draft here, then issue it when it is right:\n\n%s",
		inv.Number, facts, doubtsToCheck(inv.Doubts), link)
}

func (s *server) readyToSendMail(inv *invoice.InvoiceJson) (string, string) {
	subject, facts := s.mailFacts(inv, "ready to send")
	link := s.cfg.baseURL + "/invoicing/send/" + inv.Number
	return subject, fmt.Sprintf("%s is issued and its final PDF is live; it is attached. Nothing has gone to the client yet.\n\n%s\n\nRead the client's mail and send it here:\n\n%s",
		inv.Number, facts, link)
}

func (s *server) mailFacts(inv *invoice.InvoiceJson, what string) (string, string) {
	v := describeDraft(inv, inv.Recipient.LegalName)
	hours := draft.HoursBilled(inv)
	subject := fmt.Sprintf("pocket-cfo: %s %s — %s", inv.Number, what, v.Client)
	hoursLine := ""
	if hours > 0 {
		subject += fmt.Sprintf(", %s h", timesheet.Hours(hours))
		hoursLine = fmt.Sprintf("\nHours: %s", timesheet.Hours(hours))
	}
	return subject, fmt.Sprintf("Client: %s\nTitle: %s%s\nTotal: %s %s", v.Client, v.Title, hoursLine, render.FormatAmount(v.Total), v.Currency)
}

func doubtsToCheck(doubts []string) string {
	if len(doubts) == 0 {
		return ""
	}
	return "\n\nCheck these against the sheet before you issue:\n- " + strings.Join(doubts, "\n- ")
}

func (s *server) announcePreviewsInTheBackground() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), previewAnnouncementTimeout)
		defer cancel()
		s.announceNewPreviews(ctx)
	}()
}
