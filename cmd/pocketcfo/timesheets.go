package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
	"github.com/titaniumcoder/pocket-cfo/internal/validate"
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

const timesheetKind = "timesheet"

var timesheetExtension = regexp.MustCompile(`(?i)\.(csv|txt|pdf|xlsx|png|jpe?g|webp|gif|heic)$`)

func refuseUnreadableStatement(name string) error {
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
	var iss issuer.IssuerJson
	if err := readJSON(filepath.Join(dataDir, "issuer.json"), &iss); err != nil {
		return nil, err
	}
	var cat notes.NotesJson
	if err := readJSON(catalogNotesPath(), &cat); err != nil {
		return nil, err
	}
	clients := make([]timesheet.Client, 0, len(recipients))
	for _, r := range recipients {
		c := timesheet.Client{Number: r.Number, LegalName: r.LegalName}
		if err := draft.Invoiceable(iss, r, &cat); err != nil {
			c.NotInvoiceable = err.Error()
		}
		clients = append(clients, c)
	}
	return clients, nil
}

func timesheetParts(name string, original []byte, clients string) ([]llm.Part, error) {
	return sheetBeside("The clients:\n"+clients, name, original)
}

func sheetBeside(intro, name string, original []byte) ([]llm.Part, error) {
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
		inv, err = draft.FirstFor(in, 100)
		start.Doubts = append(start.Doubts, fmt.Sprintf("This is the first invoice for %s, so there was no earlier one to take the line and its rate from: set the rate (it is 0) and the line's text.", in.Recipient.LegalName))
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

func draftEditFrom(r *http.Request) (timesheet.DraftEdit, error) {
	edit := timesheet.DraftEdit{
		Title:     r.FormValue("title"),
		IssueDate: strings.TrimSpace(r.FormValue("issue_date")),
		DueDate:   strings.TrimSpace(r.FormValue("due_date")),
	}
	for i := 0; r.Form.Has(fmt.Sprintf("hours-%d", i)); i++ {
		hours, err := timesheet.ParseHours(r.FormValue(fmt.Sprintf("hours-%d", i)))
		if err != nil {
			return edit, fmt.Errorf("line %d: %v", i+1, err)
		}
		rate, err := timesheet.ParseCents(r.FormValue(fmt.Sprintf("rate-%d", i)))
		if err != nil {
			return edit, fmt.Errorf("line %d: %v", i+1, err)
		}
		line := timesheet.LineEdit{Description: r.FormValue(fmt.Sprintf("description-%d", i)), Hours: hours, Rate: rate}
		if field := fmt.Sprintf("unit-%d", i); r.Form.Has(field) {
			unit := r.FormValue(field)
			line.Unit = &unit
		}
		edit.Lines = append(edit.Lines, line)
	}
	return edit, nil
}

const repoInvoicesDir = "data/invoices"

func checkedDraft(inv *invoice.InvoiceJson) ([]byte, error) {
	raw, err := draft.Marshal(inv)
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
