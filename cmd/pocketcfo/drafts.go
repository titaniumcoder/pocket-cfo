package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/api"
	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
)

var draftNumberPattern = regexp.MustCompile(`^INV-[0-9]{10}$`)

var errNotADraft = errors.New("not a draft")

const deployingProblem = "Nothing was saved: the data pipeline is still working on the latest changes, and editing opens again once they are deployed. This page refreshes itself until then."

const staleDraftProblem = "The draft changed in the data repo since you opened it, so nothing was saved. This is the current version; make the change again."

const maxInstruction = 2000

type draftPageView struct {
	Header      webui.Header
	Draft       *draftView
	Doubts      []string
	SHA         string
	Writes      bool
	CanAsk      bool
	Saved       bool
	Problem     string
	Said        string
	Instruction string
	Deleting    bool
	Deletable   bool
	Issuing     bool
	OpenBefore  []string

	Timesheet     *invoice.Timesheet
	TimesheetGone bool

	Clients []timesheet.Client
	Client  int

	Deploying int
}

type draftNotice struct {
	saved       bool
	problem     string
	said        string
	instruction string
	deleting    bool
	issuing     bool
}

func (s *server) registerDrafts(mux *http.ServeMux) {
	mux.HandleFunc("GET /invoicing/drafts/{number}", s.handleDraftPage)
	mux.HandleFunc("POST /invoicing/drafts/{number}", s.handleDraftSave)
	mux.HandleFunc("POST /invoicing/drafts/{number}/ask", s.handleDraftAsk)
	mux.HandleFunc("POST /invoicing/drafts/{number}/delete", s.handleDraftDelete)
	mux.HandleFunc("POST /invoicing/drafts/{number}/issue", s.handleDraftIssue)
	mux.HandleFunc("POST /invoicing/drafts/{number}/client", s.handleDraftClient)
	mux.HandleFunc("POST /invoicing/duplicate/{number}", s.handleDuplicate)
	mux.HandleFunc("GET /invoicing/timesheet/{number}", s.handleTimesheetDownload)
}

func draftPath(number string) string {
	return repoInvoicesDir + "/" + number + ".json"
}

func (s *server) committedDraft(ctx context.Context, number string) (*invoice.InvoiceJson, string, error) {
	inv, sha, err := s.committedInvoice(ctx, number)
	if err == nil && inv.Status != invoice.InvoiceJsonStatusDraft {
		return inv, sha, errNotADraft
	}
	return inv, sha, err
}

func (s *server) committedInvoice(ctx context.Context, number string) (*invoice.InvoiceJson, string, error) {
	if !draftNumberPattern.MatchString(number) {
		return nil, "", fs.ErrNotExist
	}
	raw, sha, err := s.readCommittedInvoice(ctx, number)
	if err != nil {
		return nil, "", err
	}
	var inv invoice.InvoiceJson
	if err := json.Unmarshal(raw, &inv); err != nil {
		return nil, "", fmt.Errorf("%s does not parse: %v", number, err)
	}
	return &inv, sha, nil
}

func (s *server) readCommittedInvoice(ctx context.Context, number string) ([]byte, string, error) {
	if store := s.apiService().Store; store != nil {
		raw, sha, err := store.Get(ctx, draftPath(number))
		if errors.Is(err, api.ErrNotFound) {
			return nil, "", fs.ErrNotExist
		}
		return raw, sha, err
	}
	raw, err := os.ReadFile(filepath.Join(invoicesDir, number+".json"))
	return raw, "", err
}

func (s *server) handleDraftPage(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.uploadsSession(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	asked := takeAskNotice(w, r)
	s.renderDraftPage(w, r, sess, draftNotice{saved: q.Get("saved") == "1", deleting: q.Get("delete") == "1", issuing: q.Get("issue") == "1", said: asked.Said, instruction: asked.Instruction}, http.StatusOK)
}

func (s *server) renderDraftPage(w http.ResponseWriter, r *http.Request, sess auth.Session, notice draftNotice, status int) {
	number := r.PathValue("number")
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	inv, sha, err := s.committedDraft(ctx, number)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, errNotADraft) {
		http.Error(w, number+" is "+string(inv.Status)+", not a draft; an issued invoice is not edited here", http.StatusConflict)
		return
	}
	if err != nil {
		serverError(w, r, "reading "+number, err)
		return
	}
	view := draftPageView{
		Header:      s.header(sess, webui.PageInvoicing, webui.ParsePeriod("", "")),
		Draft:       describeDraft(inv, s.clientName(inv.Recipient.Number)),
		Doubts:      inv.Doubts,
		SHA:         sha,
		Writes:      s.apiService().Store != nil,
		CanAsk:      s.apiService().Store != nil && s.llm != nil,
		Saved:       notice.saved,
		Problem:     notice.problem,
		Said:        notice.said,
		Instruction: notice.instruction,
		Deleting:    notice.deleting,
		Deletable:   s.apiService().Store != nil && s.noLaterInvoiceOnDisk(number),
		Issuing:     notice.issuing,
		OpenBefore:  earlierDraftsOnDisk(number),
	}
	view.Client = inv.Recipient.Number
	view.Deploying = s.undeployedCommits(ctx)
	if view.Writes {
		if view.Clients, err = s.timesheetClients(); err != nil {
			serverError(w, r, "reading the clients", err)
			return
		}
	}
	if inv.Timesheet != nil {
		view.Timesheet, view.TimesheetGone = inv.Timesheet, timesheetGone(inv.Timesheet, time.Now())
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.draftTmpl.Execute(w, view); err != nil {
		serverError(w, r, "rendering the draft", err)
	}
}

type draftWrite struct {
	sess   auth.Session
	store  api.Store
	number string
	inv    *invoice.InvoiceJson
	sha    string
}

func (s *server) openDraftForWrite(ctx context.Context, w http.ResponseWriter, r *http.Request) (draftWrite, bool) {
	sess, ok := s.uploadsSession(w, r)
	if !ok {
		return draftWrite{}, false
	}
	store := s.apiService().Store
	if store == nil {
		http.Error(w, "writes are not configured — set GITHUB_DATA_TOKEN to save the draft", http.StatusServiceUnavailable)
		return draftWrite{}, false
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return draftWrite{}, false
	}
	number := r.PathValue("number")
	inv, sha, err := s.committedDraft(ctx, number)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		http.NotFound(w, r)
		return draftWrite{}, false
	case errors.Is(err, errNotADraft):
		http.Error(w, number+" is not a draft anymore", http.StatusConflict)
		return draftWrite{}, false
	case err != nil:
		serverError(w, r, "reading "+number, err)
		return draftWrite{}, false
	}
	if s.undeployedCommits(ctx) > 0 {
		s.renderDraftPage(w, r, sess, draftNotice{problem: deployingProblem, instruction: r.FormValue("instruction")}, http.StatusConflict)
		return draftWrite{}, false
	}
	if r.FormValue("sha") != sha {
		s.renderDraftPage(w, r, sess, draftNotice{problem: staleDraftProblem, instruction: r.FormValue("instruction")}, http.StatusConflict)
		return draftWrite{}, false
	}
	return draftWrite{sess: sess, store: store, number: number, inv: inv, sha: sha}, true
}

func (s *server) commitDraftEdit(ctx context.Context, w http.ResponseWriter, r *http.Request, d draftWrite, message string, notice draftNotice) bool {
	raw, err := checkedDraft(d.inv)
	if err != nil {
		notice.problem = "The draft would not validate, so nothing was saved: " + err.Error()
		s.renderDraftPage(w, r, d.sess, notice, http.StatusBadRequest)
		return false
	}
	if _, err := d.store.Put(ctx, draftPath(d.number), raw, d.sha, message); err != nil {
		var apiErr *api.Error
		if errors.As(err, &apiErr) && apiErr.Code == api.CodeConflict {
			notice.problem = staleDraftProblem
			s.renderDraftPage(w, r, d.sess, notice, http.StatusConflict)
			return false
		}
		serverError(w, r, "saving "+d.number, err)
		return false
	}
	s.forgetWhatIsDeployed()
	return true
}

func (s *server) handleDraftSave(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	d, ok := s.openDraftForWrite(ctx, w, r)
	if !ok {
		return
	}
	edit, err := draftEditFrom(r)
	if err == nil {
		_, err = timesheet.ApplyEdit(d.inv, edit)
	}
	if err != nil {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: err.Error()}, http.StatusBadRequest)
		return
	}
	d.inv.Doubts = nil
	if s.commitDraftEdit(ctx, w, r, d, fmt.Sprintf("invoices: edit draft %s", d.number), draftNotice{}) {
		http.Redirect(w, r, "/invoicing/drafts/"+d.number+"?saved=1", http.StatusSeeOther)
	}
}

func (s *server) handleDraftAsk(w http.ResponseWriter, r *http.Request) {
	if s.llm == nil {
		http.Error(w, "nothing answers instructions: OPENAI_API_KEY is unset", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), sheetReadTimeout)
	defer cancel()
	d, ok := s.openDraftForWrite(ctx, w, r)
	if !ok {
		return
	}
	instruction := strings.TrimSpace(r.FormValue("instruction"))
	if instruction == "" || len(instruction) > maxInstruction {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: fmt.Sprintf("Write an instruction of at most %d characters.", maxInstruction), instruction: instruction}, http.StatusBadRequest)
		return
	}
	before, _ := json.Marshal(d.inv)
	if err := applyTheEditsOnThePage(r, d.inv); err != nil {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: "Nothing was changed" + unsavedEditsNote(r) + ": " + err.Error(), instruction: instruction}, http.StatusBadRequest)
		return
	}
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.InstructPrompt},
		{Role: "user", Parts: s.instructionParts(ctx, d.inv, instruction)},
	}, nil)
	var edited timesheet.Instructed
	if err == nil {
		edited, err = timesheet.DecodeInstructed(out.Message.Content)
	}
	if err == nil && !edited.ChangesNothing() {
		err = timesheet.ApplyInstructed(d.inv, edited)
	}
	if err != nil {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: "Nothing was changed" + unsavedEditsNote(r) + ": " + err.Error(), instruction: instruction}, http.StatusBadGateway)
		return
	}
	notice := draftNotice{said: strings.TrimSpace(edited.Message), instruction: instruction}
	if after, _ := json.Marshal(d.inv); string(after) == string(before) {
		if notice.said == "" {
			notice.said = "The draft is unchanged."
		}
		redirectWithAskNotice(w, r, d.number, askNotice{Said: notice.said, Instruction: instruction}, false)
		return
	}
	message := fmt.Sprintf("invoices: edit draft %s by instruction\n\n%s\n\n%s", d.number, instruction, notice.said)
	if !s.commitDraftEdit(ctx, w, r, d, message, notice) {
		return
	}
	redirectWithAskNotice(w, r, d.number, askNotice{Said: notice.said}, true)
}

func unsavedEditsNote(r *http.Request) string {
	if r.Form.Has("title") {
		return ", and your edits on the page were not saved either"
	}
	return ""
}

func applyTheEditsOnThePage(r *http.Request, inv *invoice.InvoiceJson) error {
	if !r.Form.Has("title") {
		return nil
	}
	edit, err := draftEditFrom(r)
	if err != nil {
		return err
	}
	doubts := inv.Doubts
	if _, err := timesheet.ApplyEdit(inv, edit); err != nil {
		return err
	}
	inv.Doubts = doubts
	return nil
}

func (s *server) instructionParts(ctx context.Context, inv *invoice.InvoiceJson, instruction string) []llm.Part {
	message := timesheet.InstructMessage(inv, instruction)
	if inv.Timesheet == nil {
		return []llm.Part{llm.TextPart(message + "\n\n" + timesheet.NoSheetLine)}
	}
	sheet, err := s.fetchTimesheet(ctx, inv.Timesheet)
	if err != nil {
		return []llm.Part{llm.TextPart(message + "\n\n" + timesheet.SheetUnavailableLine(inv.Timesheet.Name, err))}
	}
	parts, err := sheetBeside(message+"\n\n"+timesheet.SheetAttachedLine(sheet.Name), sheet.Name, sheet.Data)
	if err != nil {
		return []llm.Part{llm.TextPart(message + "\n\n" + timesheet.SheetUnavailableLine(inv.Timesheet.Name, err))}
	}
	return parts
}

const notLastDraftProblem = "Only the latest invoice can be deleted: invoice numbers are gapless, so deleting this one would leave a hole that validate refuses. Delete the later drafts first, or reuse this one."

func (s *server) noLaterInvoiceOnDisk(number string) bool {
	return number >= s.lastInvoiceNumber()
}

func (s *server) lastInvoiceNumber() string {
	entries, err := os.ReadDir(invoicesDir)
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return previousNumber(draft.NextNumberAfter(names))
}

func previousNumber(next string) string {
	var n int
	if _, err := fmt.Sscanf(next, "INV-%d", &n); err != nil || n <= 1 {
		return ""
	}
	return fmt.Sprintf("INV-%010d", n-1)
}

func (s *server) handleDraftDelete(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	s.draftCommits.Lock()
	defer s.draftCommits.Unlock()
	d, ok := s.openDraftForWrite(ctx, w, r)
	if !ok {
		return
	}
	names, err := d.store.List(ctx, repoInvoicesDir)
	if err != nil {
		serverError(w, r, "listing the invoices", err)
		return
	}
	if draft.NextNumberAfter(names) != draft.NextNumberAfter([]string{d.number}) {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: notLastDraftProblem}, http.StatusConflict)
		return
	}
	if err := d.store.Delete(ctx, draftPath(d.number), d.sha, fmt.Sprintf("invoices: delete draft %s", d.number)); err != nil {
		var apiErr *api.Error
		if errors.As(err, &apiErr) && apiErr.Code == api.CodeConflict {
			s.renderDraftPage(w, r, d.sess, draftNotice{problem: staleDraftProblem}, http.StatusConflict)
			return
		}
		serverError(w, r, "deleting "+d.number, err)
		return
	}
	s.forgetWhatIsDeployed()
	redirectWithInvoiceNotice(w, r, "deleted", d.number)
}

func (s *server) handleDuplicate(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.uploadsSession(w, r); !ok {
		return
	}
	store := s.apiService().Store
	if store == nil {
		http.Error(w, "writes are not configured — set GITHUB_DATA_TOKEN to duplicate an invoice", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	number := r.PathValue("number")
	source, _, err := s.committedInvoice(ctx, number)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, "reading "+number, err)
		return
	}
	in, err := s.draftInputs(source.Recipient.Number)
	var copied *invoice.InvoiceJson
	if err == nil {
		copied, err = draft.FromInvoice(source, in)
	}
	if err == nil {
		err = s.commitNewDraft(ctx, store, copied, "as a copy of "+number)
	}
	if err != nil {
		http.Error(w, "Nothing was drafted: "+err.Error(), http.StatusConflict)
		return
	}
	http.Redirect(w, r, "/invoicing/drafts/"+copied.Number, http.StatusSeeOther)
}

func earlierDraftsOnDisk(number string) []string {
	invoices, err := stats.LoadInvoices(invoicesDir)
	if err != nil {
		return nil
	}
	var open []string
	for _, inv := range invoices {
		if inv.Number < number && inv.Status == invoice.InvoiceJsonStatusDraft {
			open = append(open, inv.Number)
		}
	}
	sort.Strings(open)
	return open
}

func (s *server) handleDraftIssue(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	d, ok := s.openDraftForWrite(ctx, w, r)
	if !ok {
		return
	}
	if len(d.inv.Doubts) > 0 {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: "Settle the doubts first: check them against the timesheet, then save the draft. Nothing was issued.", issuing: true}, http.StatusConflict)
		return
	}
	d.inv.Status = invoice.InvoiceJsonStatusIssued
	if s.commitDraftEdit(ctx, w, r, d, fmt.Sprintf("invoices: issue %s", d.number), draftNotice{issuing: true}) {
		redirectWithInvoiceNotice(w, r, "issued", d.number)
	}
}
