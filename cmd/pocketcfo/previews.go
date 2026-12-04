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

func draftPDFName(number string) string { return number + "-DRAFT.pdf" }

func livePreviews() ([]livePreview, error) {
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
		if inv.Status != invoice.InvoiceJsonStatusDraft {
			continue
		}
		totals, err := money.Compute(inv)
		if err != nil || !render.IsCurrent(inv, totals, manifest, buildDir) {
			continue
		}
		live = append(live, livePreview{inv: inv, fingerprint: manifest[draftPDFName(inv.Number)].HTMLHash})
	}
	return live, nil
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
	live, err := livePreviews()
	if err != nil {
		log.Printf("previews: reading the drafts: %v", err)
		return
	}
	next := make(map[string]string, len(live))
	for _, p := range live {
		number := p.inv.Number
		next[number] = p.fingerprint
		if !startedBefore || announced[number] == p.fingerprint {
			continue
		}
		if err := s.mailPreview(ctx, p.inv); err != nil {
			log.Printf("previews: mailing %s: %v", number, err)
			keepTheOldFingerprintSoTheNextStartRetries(next, announced, number)
			continue
		}
		log.Printf("previews: mailed the preview of %s", number)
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

func (s *server) mailPreview(ctx context.Context, inv *invoice.InvoiceJson) error {
	pdf, err := os.ReadFile(filepath.Join(buildDir, draftPDFName(inv.Number)))
	if err != nil {
		return err
	}
	subject, body := s.previewMail(inv)
	return s.sendMail(ctx, mail.Message{
		From: s.cfg.sesFromEmail, To: []string{s.ownerNotifyAddress()}, Subject: subject, Body: body,
		Attachments: []mail.Attachment{{Name: draftPDFName(inv.Number), ContentType: "application/pdf", Data: pdf}},
	})
}

func (s *server) previewMail(inv *invoice.InvoiceJson) (string, string) {
	v := describeDraft(inv, inv.Recipient.LegalName)
	hours := draft.HoursBilled(inv)
	subject := fmt.Sprintf("pocket-cfo: %s preview ready — %s", inv.Number, v.Client)
	hoursLine := ""
	if hours > 0 {
		subject += fmt.Sprintf(", %s h", timesheet.Hours(hours))
		hoursLine = fmt.Sprintf("\nHours: %s", timesheet.Hours(hours))
	}
	link := s.cfg.baseURL + "/invoicing/drafts/" + inv.Number
	return subject, fmt.Sprintf("The draft PDF of %s is live; it is attached.\n\nClient: %s\nTitle: %s%s\nTotal: %s %s%s\n\nCheck and edit the draft here, then issue it when it is right:\n\n%s",
		inv.Number, v.Client, v.Title, hoursLine, render.FormatAmount(v.Total), v.Currency, doubtsToCheck(inv.Doubts), link)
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
