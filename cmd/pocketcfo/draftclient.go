package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
)

func (s *server) handleDraftClient(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), apiRequestTimeout)
	defer cancel()
	d, ok := s.openDraftForWrite(ctx, w, r)
	if !ok {
		return
	}
	client, err := strconv.Atoi(r.FormValue("recipient"))
	if err != nil {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: "Choose a client from the list."}, http.StatusBadRequest)
		return
	}
	if client == d.inv.Recipient.Number {
		http.Redirect(w, r, "/invoicing/drafts/"+d.number, http.StatusSeeOther)
		return
	}
	rebuilt, err := s.draftForAnotherClient(d.inv, client)
	if err != nil {
		s.renderDraftPage(w, r, d.sess, draftNotice{problem: "The client was not changed: " + err.Error()}, http.StatusBadRequest)
		return
	}
	d.inv = rebuilt
	if s.commitDraftEdit(ctx, w, r, d, fmt.Sprintf("invoices: draft %s for client %d", d.number, client), draftNotice{}) {
		http.Redirect(w, r, "/invoicing/drafts/"+d.number+"?saved=1", http.StatusSeeOther)
	}
}

func (s *server) draftForAnotherClient(current *invoice.InvoiceJson, client int) (*invoice.InvoiceJson, error) {
	clients, err := s.timesheetClients()
	if err != nil {
		return nil, err
	}
	hours := draft.HoursBilled(current)
	if hours == 0 {
		return nil, fmt.Errorf("the draft bills no hours to carry over")
	}
	session := &timesheet.Session{Facts: timesheet.Facts{TotalHours: timesheet.Hours(hours)}}
	session.Begin(s.timesheetStart(client, clients))
	if session.Draft == nil {
		return nil, fmt.Errorf("%s", session.Stopped)
	}
	next := session.Draft
	next.Number, next.Title, next.Timesheet = current.Number, current.Title, current.Timesheet
	next.Doubts = append(withoutClientProposal(current.Doubts), session.Facts.Doubts...)
	if billedLines(next) > 1 {
		next.Doubts = append(next.Doubts, fmt.Sprintf("This client's last invoice has several billed lines, which still carry their old hours: spread the %s h over them.", timesheet.Hours(hours)))
	}
	return next, nil
}

func withoutClientProposal(doubts []string) []string {
	var kept []string
	for _, d := range doubts {
		if !strings.Contains(d, timesheet.ClosestMatchMarker) {
			kept = append(kept, d)
		}
	}
	return kept
}

func billedLines(inv *invoice.InvoiceJson) int {
	n := 0
	for _, l := range inv.Lines {
		if l.Type != invoice.LineTypeText {
			n++
		}
	}
	return n
}
