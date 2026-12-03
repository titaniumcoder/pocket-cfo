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

	"github.com/titaniumcoder/pocket-cfo/internal/api"
	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
)

var draftNumberPattern = regexp.MustCompile(`^INV-[0-9]{10}$`)

var errNotADraft = errors.New("not a draft")

type draftPageView struct {
	Header  webui.Header
	Draft   *draftView
	Doubts  []string
	SHA     string
	Writes  bool
	Saved   bool
	Problem string
}

func (s *server) registerDrafts(mux *http.ServeMux) {
	mux.HandleFunc("GET /invoicing/drafts/{number}", s.handleDraftPage)
	mux.HandleFunc("POST /invoicing/drafts/{number}", s.handleDraftSave)
}

func draftPath(number string) string {
	return repoInvoicesDir + "/" + number + ".json"
}

func (s *server) committedDraft(ctx context.Context, number string) (*invoice.InvoiceJson, string, error) {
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
	if inv.Status != invoice.InvoiceJsonStatusDraft {
		return &inv, sha, errNotADraft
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
	s.renderDraftPage(w, r, sess, r.URL.Query().Get("saved") == "1", "", http.StatusOK)
}

func (s *server) renderDraftPage(w http.ResponseWriter, r *http.Request, sess auth.Session, saved bool, problem string, status int) {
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
		Header:  s.header(sess, webui.PageInvoicing, webui.ParsePeriod("", "")),
		Draft:   describeDraft(inv, s.clientName(inv.Recipient.Number)),
		Doubts:  inv.Doubts,
		SHA:     sha,
		Writes:  s.apiService().Store != nil,
		Saved:   saved,
		Problem: problem,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.draftTmpl.Execute(w, view); err != nil {
		serverError(w, r, "rendering the draft", err)
	}
}

func (s *server) handleDraftSave(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.uploadsSession(w, r)
	if !ok {
		return
	}
	store := s.apiService().Store
	if store == nil {
		http.Error(w, "writes are not configured — set GITHUB_DATA_TOKEN to save the draft", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	number := r.PathValue("number")
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	inv, sha, err := s.committedDraft(ctx, number)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, errNotADraft) {
		http.Error(w, number+" is not a draft anymore", http.StatusConflict)
		return
	}
	if err != nil {
		serverError(w, r, "reading "+number, err)
		return
	}
	if r.FormValue("sha") != sha {
		s.renderDraftPage(w, r, sess, false, "The draft changed in the data repo since you opened it, so your edit was not saved. This is the current version; make the change again.", http.StatusConflict)
		return
	}
	edit, err := draftEditFrom(r)
	if err == nil {
		_, err = timesheet.ApplyEdit(inv, edit)
	}
	if err != nil {
		s.renderDraftPage(w, r, sess, false, err.Error(), http.StatusBadRequest)
		return
	}
	inv.Doubts = nil
	raw, err := checkedDraft(inv)
	if err != nil {
		s.renderDraftPage(w, r, sess, false, "The draft would not validate: "+err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := store.Put(ctx, draftPath(number), raw, sha, fmt.Sprintf("invoices: edit draft %s", number)); err != nil {
		var apiErr *api.Error
		if errors.As(err, &apiErr) && apiErr.Code == api.CodeConflict {
			s.renderDraftPage(w, r, sess, false, "The draft changed in the data repo while you saved, so your edit was not saved. This is the current version; make the change again.", http.StatusConflict)
			return
		}
		serverError(w, r, "saving "+number, err)
		return
	}
	http.Redirect(w, r, "/invoicing/drafts/"+number+"?saved=1", http.StatusSeeOther)
}
