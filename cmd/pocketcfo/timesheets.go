package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/api"
	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
	"github.com/titaniumcoder/pocket-cfo/internal/validate"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

const timesheetKind = "timesheet"

var timesheetExtension = regexp.MustCompile(`(?i)\.(csv|txt|pdf|xlsx|png|jpe?g|webp|gif|heic)$`)

type timesheetUpload = timesheet.Session

const thinkingStatus = "thinking"

func uploadKind(form string) string {
	if form == timesheetKind {
		return timesheetKind
	}
	return ""
}

func refuseUnreadable(name, kind string) error {
	if kind == timesheetKind {
		if !timesheetExtension.MatchString(name) {
			return fmt.Errorf("%s is not a timesheet pocket-cfo can read (pdf, xlsx, csv or a photo)", name)
		}
		return nil
	}
	if !uploadExtension.MatchString(name) {
		return fmt.Errorf("%s is not a statement pocket-cfo can read (csv, txt, pdf or a photo)", name)
	}
	return nil
}

func (s *server) timesheetClients() ([]timesheet.Client, error) {
	recipients, err := stats.LoadRecipients(recipientsDir)
	if err != nil {
		return nil, err
	}
	clients := make([]timesheet.Client, 0, len(recipients))
	for _, r := range recipients {
		clients = append(clients, timesheet.Client{Number: r.Number, LegalName: r.LegalName})
	}
	return clients, nil
}

func (s *server) readTimesheet(ctx context.Context, meta *uploadMeta) error {
	clients, err := s.timesheetClients()
	if err != nil {
		return fmt.Errorf("reading the clients: %v", err)
	}
	original, err := os.ReadFile(s.uploads.originalPath(*meta))
	if err != nil {
		return err
	}
	parts, err := timesheetParts(meta.Name, original, timesheet.ClientList(clients))
	if err != nil {
		return err
	}
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.FirstReadPrompt},
		{Role: "user", Parts: parts},
	}, nil)
	if err != nil {
		return err
	}
	facts, err := timesheet.DecodeFirstRead(out.Message.Content, clients)
	if err != nil {
		return err
	}
	session := &timesheetUpload{Facts: facts}
	session.Begin(s.timesheetStart(facts.RecipientNumber, clients))
	meta.Timesheet = session
	if session.Draft != nil {
		s.takeTurn(ctx, meta)
	}
	return nil
}

func timesheetParts(name string, original []byte, clients string) ([]llm.Part, error) {
	intro := "The clients:\n" + clients
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return []llm.Part{llm.TextPart(intro), llm.FilePart(name, "application/pdf", original)}, nil
	case ".xlsx":
		text, err := timesheet.SpreadsheetText(original)
		if err != nil {
			return nil, err
		}
		return []llm.Part{llm.TextPart(intro + "\n\nThe spreadsheet, one row per line, cells as REF=value:\n\n" + text)}, nil
	case ".csv", ".txt":
		return []llm.Part{llm.TextPart(intro + "\n\nThe sheet:\n\n" + string(original))}, nil
	}
	return []llm.Part{llm.TextPart(intro), llm.ImagePart(uploadMIME(name), original)}, nil
}

type timesheetView struct {
	Header   webui.Header
	Upload   uploadMeta
	Facts    timesheet.Facts
	Client   string
	Clients  []timesheet.Client
	Parsing  bool
	Session  *timesheetUpload
	Thinking bool
	Writes   bool
	Draft    *draftView
}

type draftView struct {
	Number    string
	Client    string
	Title     string
	IssueDate string
	DueDate   string
	Currency  string
	Lines     []draftLineView
	Net       int64
	VAT       int64
	Total     int64
	Problem   string
}

type draftLineView struct {
	Text        bool
	Description string
	Hours       string
	Unit        string
	Rate        string
	Amount      int64
}

func describeDraft(inv *invoice.InvoiceJson, client string) *draftView {
	v := &draftView{
		Number: inv.Number, Client: client, Title: inv.Title, Currency: inv.Currency,
		IssueDate: inv.IssueDate.Format("2006-01-02"), DueDate: inv.DueDate.Format("2006-01-02"),
	}
	totals, err := money.Compute(inv)
	if err != nil {
		v.Problem = err.Error()
	} else {
		v.Net, v.VAT, v.Total = totals.Net, totals.VAT, totals.GrandTotal
	}
	for i, l := range inv.Lines {
		text, _ := l.Description.Get(inv.Language)
		line := draftLineView{Text: l.Type == invoice.LineTypeText, Description: text}
		if !line.Text {
			if l.Quantity != nil {
				line.Hours = timesheet.Hours(*l.Quantity).String()
			}
			if l.Unit != nil {
				line.Unit = *l.Unit
			}
			if l.UnitPrice != nil {
				line.Rate = fmt.Sprintf("%.2f", float64(*l.UnitPrice)/100)
			}
			if err == nil {
				line.Amount = totals.Lines[i].Amount
			}
		}
		v.Lines = append(v.Lines, line)
	}
	return v
}

func (s *server) handleTimesheet(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.uploadsSession(w, r)
	if !ok {
		return
	}
	meta, err := s.uploads.load(r.PathValue("id"))
	if err != nil || meta.Kind != timesheetKind {
		http.NotFound(w, r)
		return
	}
	view := timesheetView{
		Header:  s.header(sess, webui.PageUploads, webui.ParsePeriod("", "")),
		Upload:  meta,
		Parsing: s.llm != nil,
		Writes:  s.apiService().Store != nil,
	}
	if meta.Timesheet != nil {
		view.Facts = meta.Timesheet.Facts
		view.Client = s.clientName(view.Facts.RecipientNumber)
		view.Session = meta.Timesheet
		view.Thinking = meta.Status == thinkingStatus || s.uploadJobs.running(meta.ID)
		view.Clients, _ = s.timesheetClients()
		if meta.Timesheet.Draft != nil {
			view.Draft = describeDraft(meta.Timesheet.Draft, view.Client)
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.timesheetTmpl.Execute(w, view); err != nil {
		serverError(w, r, "rendering the timesheet", err)
	}
}

func (s *server) clientName(number int) string {
	if number == 0 {
		return ""
	}
	clients, err := s.timesheetClients()
	if err != nil {
		return fmt.Sprintf("#%d", number)
	}
	for _, c := range clients {
		if c.Number == number {
			return fmt.Sprintf("%s (#%d)", c.LegalName, c.Number)
		}
	}
	return fmt.Sprintf("#%d", number)
}

func (s *server) timesheetStart(recipientNumber int, clients []timesheet.Client) timesheet.Start {
	start := timesheet.Start{Clients: clients}
	if recipientNumber == 0 {
		return start
	}
	in, err := s.draftInputs(recipientNumber)
	if err != nil {
		start.NoDraft = "I could not start a draft: " + err.Error()
		return start
	}
	inv, err := draft.FromLastInvoice(in)
	if errors.Is(err, draft.ErrNoHistory) {
		start.NoDraft = fmt.Sprintf("%s has no invoice yet, so there is nothing to continue from. Write the first one by hand.", in.Recipient.LegalName)
		return start
	}
	if err != nil {
		start.NoDraft = "I could not start a draft: " + err.Error()
		return start
	}
	start.Draft = inv
	start.History = recentHistory(in.Invoices, recipientNumber, 3)
	return start
}

func recentHistory(invoices []*invoice.InvoiceJson, recipientNumber, n int) []timesheet.Past {
	var theirs []*invoice.InvoiceJson
	for _, inv := range invoices {
		if inv.Recipient.Number == recipientNumber {
			theirs = append(theirs, inv)
		}
	}
	sort.SliceStable(theirs, func(i, j int) bool {
		if !theirs[i].IssueDate.Equal(theirs[j].IssueDate.Time) {
			return theirs[i].IssueDate.After(theirs[j].IssueDate.Time)
		}
		return theirs[i].Number > theirs[j].Number
	})
	var out []timesheet.Past
	for i := 0; i < len(theirs) && i < n; i++ {
		out = append(out, timesheet.PastOf(theirs[i]))
	}
	return out
}

func (s *server) draftInputs(recipientNumber int) (draft.Inputs, error) {
	in := draft.Inputs{Today: time.Now()}
	var err error
	if in.Invoices, err = stats.LoadInvoices(invoicesDir); err != nil {
		return in, err
	}
	recipients, err := stats.LoadRecipients(recipientsDir)
	if err != nil {
		return in, err
	}
	found := false
	for _, r := range recipients {
		if r.Number == recipientNumber {
			in.Recipient, found = r, true
		}
	}
	if !found {
		return in, fmt.Errorf("there is no client %d", recipientNumber)
	}
	if err := readJSON(filepath.Join(dataDir, "issuer.json"), &in.Issuer); err != nil {
		return in, err
	}
	var cat notes.NotesJson
	if err := readJSON(catalogNotesPath(), &cat); err != nil {
		return in, err
	}
	in.Catalog = &cat
	return in, nil
}

func readJSON(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func (s *server) takeTurn(ctx context.Context, meta *uploadMeta) {
	session := meta.Timesheet
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.TurnPrompt},
		{Role: "user", Content: session.TurnMessage(s.clientName(session.Facts.RecipientNumber))},
	}, nil)
	if err != nil {
		session.Say(timesheet.FromNote, "The model did not answer: "+err.Error())
		return
	}
	reply, err := timesheet.DecodeReply(out.Message.Content)
	if err != nil {
		session.Say(timesheet.FromNote, "The model's answer made no sense to me: "+err.Error())
		return
	}
	session.TakeReply(reply)
}

func (s *server) startTurn(meta uploadMeta) {
	if s.llm == nil || !s.uploadJobs.start(meta.ID) {
		return
	}
	meta.Status = thinkingStatus
	s.saveMetaOrLog(meta)
	go func() {
		defer s.uploadJobs.done(meta.ID)
		ctx, cancel := context.WithTimeout(context.Background(), uploadTimeout)
		defer cancel()
		s.takeTurn(ctx, &meta)
		meta.Status = "parsed"
		s.saveMetaOrLog(meta)
	}()
}

func (s *server) timesheetFor(w http.ResponseWriter, r *http.Request) (uploadMeta, bool) {
	meta, ok := s.uploadFor(w, r)
	if !ok {
		return meta, false
	}
	if meta.Kind != timesheetKind || meta.Timesheet == nil {
		http.Error(w, "that upload is not a read timesheet", http.StatusConflict)
		return meta, false
	}
	if s.uploadJobs.running(meta.ID) {
		http.Error(w, "still working on that timesheet; wait for it to finish", http.StatusConflict)
		return meta, false
	}
	if meta.Timesheet.Committed != "" {
		http.Error(w, "that timesheet is already committed as "+meta.Timesheet.Committed, http.StatusConflict)
		return meta, false
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return meta, false
	}
	return meta, true
}

func (s *server) handleTimesheetAnswer(w http.ResponseWriter, r *http.Request) {
	meta, ok := s.timesheetFor(w, r)
	if !ok {
		return
	}
	session := meta.Timesheet
	answered, err := session.Answer(r.FormValue("question"), r.FormValue("answer"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	needsApp := answered.NeedsApp
	if answered.Question.Kind == timesheet.KindClient {
		clients, err := s.timesheetClients()
		if err != nil {
			serverError(w, r, "reading the clients", err)
			return
		}
		c, ok := timesheet.ClientFromOption(answered.Question.Answer, clients)
		if !ok {
			http.Error(w, "pick one of the listed clients", http.StatusBadRequest)
			return
		}
		session.Facts.RecipientNumber = c.Number
		session.Begin(s.timesheetStart(c.Number, clients))
		needsApp = session.Draft != nil
	}
	s.saveTimesheet(w, r, meta, needsApp)
}

func (s *server) handleTimesheetSay(w http.ResponseWriter, r *http.Request) {
	meta, ok := s.timesheetFor(w, r)
	if !ok {
		return
	}
	text := strings.TrimSpace(r.FormValue("text"))
	if text == "" {
		http.Error(w, "an empty message says nothing", http.StatusBadRequest)
		return
	}
	if meta.Timesheet.Draft == nil {
		http.Error(w, "there is no draft to talk about yet", http.StatusConflict)
		return
	}
	meta.Timesheet.Say(timesheet.FromYou, text)
	s.saveTimesheet(w, r, meta, true)
}

func (s *server) saveTimesheet(w http.ResponseWriter, r *http.Request, meta uploadMeta, needsApp bool) {
	if err := s.uploads.saveMeta(meta); err != nil {
		serverError(w, r, "saving the timesheet", err)
		return
	}
	if needsApp {
		s.startTurn(meta)
	}
	http.Redirect(w, r, "/uploads/"+meta.ID+"#chat", http.StatusSeeOther)
}

func (s *server) handleTimesheetFacts(w http.ResponseWriter, r *http.Request) {
	meta, ok := s.timesheetFor(w, r)
	if !ok {
		return
	}
	session := meta.Timesheet
	if picked, err := strconv.Atoi(r.FormValue("client")); err == nil && picked != session.Facts.RecipientNumber {
		clients, err := s.timesheetClients()
		if err != nil {
			serverError(w, r, "reading the clients", err)
			return
		}
		session.Facts.RecipientNumber = picked
		session.Say(timesheet.FromNote, "You changed the client to "+s.clientName(picked)+".")
		session.Begin(s.timesheetStart(picked, clients))
		s.saveTimesheet(w, r, meta, session.Draft != nil)
		return
	}
	edit, err := factsEditFrom(r, len(session.Facts.Entries))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	changes, err := session.EditFacts(edit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.saveTimesheet(w, r, meta, len(changes) > 0 && session.Draft != nil)
}

func factsEditFrom(r *http.Request, entries int) (timesheet.FactsEdit, error) {
	edit := timesheet.FactsEdit{
		PeriodFrom: strings.TrimSpace(r.FormValue("period_from")),
		PeriodTo:   strings.TrimSpace(r.FormValue("period_to")),
	}
	if total := strings.TrimSpace(r.FormValue("stated_total")); total != "" {
		h, err := timesheet.ParseHours(total)
		if err != nil {
			return edit, err
		}
		edit.StatedTotal = &h
	}
	for i := 0; i < entries; i++ {
		h, err := timesheet.ParseHours(r.FormValue(fmt.Sprintf("entry-%d", i)))
		if err != nil {
			return edit, fmt.Errorf("sheet line %d: %v", i+1, err)
		}
		edit.EntryHours = append(edit.EntryHours, h)
	}
	return edit, nil
}

func (s *server) handleTimesheetDraft(w http.ResponseWriter, r *http.Request) {
	meta, ok := s.timesheetFor(w, r)
	if !ok {
		return
	}
	session := meta.Timesheet
	if session.Draft == nil {
		http.Error(w, "there is no draft yet", http.StatusConflict)
		return
	}
	edit := timesheet.DraftEdit{
		Title:     r.FormValue("title"),
		IssueDate: strings.TrimSpace(r.FormValue("issue_date")),
		DueDate:   strings.TrimSpace(r.FormValue("due_date")),
	}
	for i := 0; r.Form.Has(fmt.Sprintf("hours-%d", i)); i++ {
		hours, err := timesheet.ParseHours(r.FormValue(fmt.Sprintf("hours-%d", i)))
		if err != nil {
			http.Error(w, fmt.Sprintf("line %d: %v", i+1, err), http.StatusBadRequest)
			return
		}
		rate, err := timesheet.ParseCents(r.FormValue(fmt.Sprintf("rate-%d", i)))
		if err != nil {
			http.Error(w, fmt.Sprintf("line %d: %v", i+1, err), http.StatusBadRequest)
			return
		}
		edit.Lines = append(edit.Lines, timesheet.LineEdit{
			Description: r.FormValue(fmt.Sprintf("description-%d", i)), Hours: hours, Rate: rate,
		})
	}
	if _, err := session.EditDraft(edit); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.uploads.saveMeta(meta); err != nil {
		serverError(w, r, "saving the timesheet", err)
		return
	}
	http.Redirect(w, r, "/uploads/"+meta.ID+"#invoice", http.StatusSeeOther)
}

const repoInvoicesDir = "data/invoices"

func (s *server) confirmTimesheet(w http.ResponseWriter, r *http.Request, meta uploadMeta) {
	if s.uploadJobs.running(meta.ID) {
		http.Error(w, "still working on that timesheet; wait for it to finish", http.StatusConflict)
		return
	}
	session := meta.Timesheet
	if session == nil || !session.ReadyToCommit() {
		http.Error(w, "the draft is not ready: settle every open question first", http.StatusConflict)
		return
	}
	svc := s.apiService()
	if svc.Store == nil {
		http.Error(w, "writes are not configured — set GITHUB_DATA_TOKEN to commit the draft", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	taken, err := svc.Store.List(ctx, repoInvoicesDir)
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		serverError(w, r, "listing "+repoInvoicesDir, err)
		return
	}
	if next := draft.NextNumberAfter(taken); next != session.Draft.Number {
		session.Say(timesheet.FromNote, fmt.Sprintf("%s is no longer the next number in the data repo, so the draft is now %s. Check it and confirm again.", session.Draft.Number, next))
		session.Draft.Number = next
		s.saveTimesheet(w, r, meta, false)
		return
	}
	raw, err := s.checkedDraft(session)
	if err != nil {
		http.Error(w, "the draft would not validate: "+err.Error(), http.StatusBadRequest)
		return
	}
	path := repoInvoicesDir + "/" + session.Draft.Number + ".json"
	message := fmt.Sprintf("invoices: draft %s from timesheet %s", session.Draft.Number, meta.Name)
	if _, err := svc.Store.Put(ctx, path, raw, "", message); err != nil {
		session.Say(timesheet.FromNote, "Committing failed: "+err.Error()+". Confirm again to retry.")
		s.saveTimesheet(w, r, meta, false)
		return
	}
	session.Committed = session.Draft.Number
	session.Say(timesheet.FromNote, fmt.Sprintf("Committed %s as a draft. The data repo's pipeline translates and renders it.", path))
	meta.Status, meta.ImportedTo = importedStatus, []string{session.Draft.Number}
	log.Printf("uploads: %s committed as %s", meta.Name, path)
	s.saveTimesheet(w, r, meta, false)
}

func (s *server) checkedDraft(session *timesheetUpload) ([]byte, error) {
	raw, err := draft.Marshal(session.Draft)
	if err != nil {
		return nil, err
	}
	if err := schemas.Validate(schemas.Invoice, raw); err != nil {
		return nil, err
	}
	var cat notes.NotesJson
	if err := readJSON(catalogNotesPath(), &cat); err != nil {
		return nil, err
	}
	var back invoice.InvoiceJson
	if err := json.Unmarshal(raw, &back); err != nil {
		return nil, err
	}
	return raw, validate.BeforeTranslation(validate.Doc{Base: back.Number, Inv: &back}, &cat)
}
