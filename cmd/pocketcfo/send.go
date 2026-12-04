package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/invoicemail"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
)

var invoiceNumberPattern = regexp.MustCompile(`^INV-[0-9]{10}$`)

type sentRecord struct {
	SentAt  time.Time `json:"sent_at"`
	SentBy  string    `json:"sent_by"`
	To      string    `json:"to"`
	Cc      []string  `json:"cc,omitempty"`
	Subject string    `json:"subject"`

	Attachments []string `json:"attachments,omitempty"`
	PDFHash     string   `json:"pdf_hash,omitempty"`
}

type sentStore struct{ dir string }

func openSentStore(cfg config) *sentStore {
	dir := filepath.Join(os.TempDir(), "pocketcfo-sent")
	if cfg.stateDir != "" {
		dir = filepath.Join(cfg.stateDir, "sent")
	}
	return &sentStore{dir: dir}
}

func (st *sentStore) load(number string) (*sentRecord, error) {
	raw, err := os.ReadFile(filepath.Join(st.dir, number+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec sentRecord
	return &rec, json.Unmarshal(raw, &rec)
}

func (st *sentStore) save(number string, rec sentRecord) error {
	if err := os.MkdirAll(st.dir, 0o700); err != nil {
		return err
	}
	body, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return writeWhole(filepath.Join(st.dir, number+".json"), body)
}

func (s *server) sentRecordOf(number string, out outgoing) (*sentRecord, error) {
	rec, err := s.sent.load(number)
	if err != nil || rec == nil {
		return rec, err
	}
	same, err := sentForThisInvoice(rec, out)
	if err != nil || same {
		return rec, err
	}
	return nil, nil
}

func sentForThisInvoice(rec *sentRecord, out outgoing) (bool, error) {
	if rec.PDFHash == "" {
		return rec.To == out.mail.To && rec.Subject == out.mail.Subject, nil
	}
	hash, err := render.HashPDFFile(out.mail.PDF)
	if err != nil {
		return true, err
	}
	return hash == rec.PDFHash, nil
}

func (s *server) registerSend(mux *http.ServeMux) {
	mux.HandleFunc("GET /invoicing/send/{number}", s.handleSendPreview)
	mux.HandleFunc("POST /invoicing/send/{number}", s.handleSend)
}

func (s *server) canSendInvoices(sess auth.Session) bool {
	return s.cfg.invoiceFromEmail != "" && s.admin(sess)
}

type sendView struct {
	Header  webui.Header
	Number  string
	Title   string
	Client  string
	Total   string
	From    string
	Mail    invoicemail.Mail
	PDFName string
	Problem string
	Sent    *sentRecord
	Done    bool

	Timesheet       *invoice.Timesheet
	TimesheetGone   bool
	TimesheetTicked bool
}

func (s *server) sendSession(w http.ResponseWriter, r *http.Request) (auth.Session, bool) {
	sess, ok := s.currentSession(r)
	if !ok || !s.authenticated(sess) {
		s.rememberDestination(w, r)
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return sess, false
	}
	if !s.canSendInvoices(sess) {
		http.Error(w, "sending invoices is for administrators, with INVOICE_FROM_EMAIL set", http.StatusForbidden)
		return sess, false
	}
	return sess, true
}

type outgoing struct {
	inv   *invoice.InvoiceJson
	mail  invoicemail.Mail
	total string
}

func (s *server) composeOutgoing(number string) (outgoing, error) {
	if !invoiceNumberPattern.MatchString(number) {
		return outgoing{}, fs.ErrNotExist
	}
	var inv invoice.InvoiceJson
	if err := readJSON(filepath.Join(invoicesDir, number+".json"), &inv); err != nil {
		return outgoing{}, err
	}
	recipients, err := stats.LoadRecipients(recipientsDir)
	if err != nil {
		return outgoing{}, err
	}
	var iss issuer.IssuerJson
	if err := readJSON(filepath.Join(dataDir, "issuer.json"), &iss); err != nil {
		return outgoing{inv: &inv}, err
	}
	for _, r := range recipients {
		if r.Number != inv.Recipient.Number {
			continue
		}
		m, err := invoicemail.Compose(&inv, r, iss.MailSignature, filepath.Join(buildDir, inv.Number+".pdf"))
		if err != nil {
			return outgoing{inv: &inv}, err
		}
		totals, err := money.Compute(&inv)
		if err != nil {
			return outgoing{inv: &inv}, err
		}
		if !pdfCurrentMap([]*invoice.InvoiceJson{&inv})[inv.Number] {
			return outgoing{inv: &inv, mail: m}, fmt.Errorf("the PDF of %s is not the one the data pipeline rendered last; wait for the pipeline to finish", inv.Number)
		}
		return outgoing{inv: &inv, mail: m, total: render.FormatAmount(totals.GrandTotal) + " " + string(inv.Currency)}, nil
	}
	return outgoing{inv: &inv}, fmt.Errorf("%s names client %d, which has no file", inv.Number, inv.Recipient.Number)
}

func (s *server) handleSendPreview(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.sendSession(w, r)
	if !ok {
		return
	}
	s.renderSend(w, r, sess, r.PathValue("number"), r.URL.Query().Get("sent") == "1")
}

func (s *server) renderSend(w http.ResponseWriter, r *http.Request, sess auth.Session, number string, done bool) {
	out, err := s.composeOutgoing(number)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	view := sendView{
		Header: s.header(sess, webui.PageInvoicing, webui.ParsePeriod("", "")),
		Number: number, From: s.cfg.invoiceFromEmail, Mail: out.mail, Total: out.total, Done: done,
		PDFName: number + ".pdf",
	}
	if out.inv != nil {
		view.Title, view.Client = out.inv.Title, out.inv.Recipient.LegalName
		if t := out.inv.Timesheet; t != nil {
			view.Timesheet, view.TimesheetGone = t, timesheetGone(t, time.Now())
			view.TimesheetTicked = out.mail.AttachTimesheet && !view.TimesheetGone
		}
	}
	if err != nil {
		view.Problem = err.Error()
	}
	if view.Sent, err = s.sentRecordOf(number, out); err != nil {
		serverError(w, r, "reading the sent record", err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.sendTmpl.Execute(w, view); err != nil {
		serverError(w, r, "rendering the send page", err)
	}
}

func (s *server) handleSend(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.sendSession(w, r)
	if !ok {
		return
	}
	number := r.PathValue("number")
	out, err := s.composeOutgoing(number)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.FormValue("subject") != out.mail.Subject {
		http.Error(w, "the mail changed since you looked at it; open the page again", http.StatusConflict)
		return
	}
	previous, err := s.sentRecordOf(number, out)
	if err != nil {
		serverError(w, r, "reading the sent record", err)
		return
	}
	if previous != nil && r.FormValue("again") != "yes" {
		http.Error(w, fmt.Sprintf("%s was already sent on %s; tick \"send it again\" to resend", number, previous.SentAt.Format("2006-01-02 15:04")), http.StatusConflict)
		return
	}
	pdf, err := os.ReadFile(out.mail.PDF)
	if err != nil {
		serverError(w, r, "reading the PDF", err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), inboundTimeout)
	defer cancel()
	attachments := []mail.Attachment{{Name: number + ".pdf", ContentType: "application/pdf", Data: pdf}}
	if r.FormValue("timesheet") == "yes" {
		sheet, err := s.timesheetToAttach(ctx, out.inv)
		if err != nil {
			http.Error(w, "the timesheet cannot be attached, so nothing was sent: "+err.Error(), http.StatusConflict)
			return
		}
		attachments = append(attachments, sheet)
	}
	err = s.sendMail(ctx, mail.Message{
		From: s.cfg.invoiceFromEmail, To: []string{out.mail.To}, Cc: out.mail.Cc, Bcc: []string{s.cfg.invoiceFromEmail},
		ReplyTo: s.cfg.invoiceFromEmail, Subject: out.mail.Subject, Body: out.mail.Body, HTML: out.mail.HTML,
		Attachments: attachments,
	})
	if err != nil {
		log.Printf("send: %s to %s: %v", number, out.mail.To, err)
		http.Error(w, "sending failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	rec := sentRecord{SentAt: time.Now().UTC(), SentBy: sess.Login, To: out.mail.To, Cc: out.mail.Cc, Subject: out.mail.Subject, Attachments: attachmentNames(attachments), PDFHash: render.HashPDF(pdf)}
	if err := s.sent.save(number, rec); err != nil {
		log.Printf("send: %s went out, but recording it failed: %v", number, err)
	}
	log.Printf("send: %s sent to %s by %s", number, out.mail.To, sess.Login)
	http.Redirect(w, r, "/invoicing/send/"+number+"?sent=1", http.StatusSeeOther)
}

func (s *server) timesheetToAttach(ctx context.Context, inv *invoice.InvoiceJson) (mail.Attachment, error) {
	if inv.Timesheet == nil {
		return mail.Attachment{}, fmt.Errorf("%s was not drafted from a stored timesheet", inv.Number)
	}
	return s.fetchTimesheet(ctx, inv.Timesheet)
}

func attachmentNames(attachments []mail.Attachment) []string {
	names := make([]string, len(attachments))
	for i, a := range attachments {
		names[i] = a.Name
	}
	return names
}
