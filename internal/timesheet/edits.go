package timesheet

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

func ParseHours(text string) (Hours, error) {
	v, err := parseDecimal(text)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number of hours", text)
	}
	return HoursOf(v), nil
}

func ParseCents(text string) (int, error) {
	v, err := parseDecimal(text)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("%q is not an amount", text)
	}
	return int(math.Round(v * 100)), nil
}

func parseDecimal(text string) (float64, error) {
	clean := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(text), " ", ""), " ", "")
	if strings.Count(clean, ",") == 1 && !strings.Contains(clean, ".") {
		clean = strings.Replace(clean, ",", ".", 1)
	}
	return strconv.ParseFloat(clean, 64)
}

type FactsEdit struct {
	PeriodFrom  string
	PeriodTo    string
	StatedTotal *Hours
	EntryHours  []Hours
}

func (s *Session) EditFacts(e FactsEdit) ([]string, error) {
	var changes []string
	for _, d := range []struct{ label, value string }{{"start", e.PeriodFrom}, {"end", e.PeriodTo}} {
		if d.value != "" && !isoDate.MatchString(d.value) {
			return nil, fmt.Errorf("the period's %s %q is not YYYY-MM-DD", d.label, d.value)
		}
	}
	if len(e.EntryHours) != len(s.Facts.Entries) {
		return nil, fmt.Errorf("the sheet has %d lines, the edit %d", len(s.Facts.Entries), len(e.EntryHours))
	}
	for i, h := range e.EntryHours {
		if h <= 0 {
			return nil, fmt.Errorf("sheet line %d needs more than 0 hours", i+1)
		}
	}
	if e.PeriodFrom != s.Facts.PeriodFrom || e.PeriodTo != s.Facts.PeriodTo {
		s.Facts.PeriodFrom, s.Facts.PeriodTo = e.PeriodFrom, e.PeriodTo
		changes = append(changes, fmt.Sprintf("period to %s – %s", orQuestion(e.PeriodFrom), orQuestion(e.PeriodTo)))
	}
	for i, h := range e.EntryHours {
		if h != s.Facts.Entries[i].Hours {
			changes = append(changes, fmt.Sprintf("sheet line %d from %s to %s h", i+1, s.Facts.Entries[i].Hours, h))
			s.Facts.Entries[i].Hours = h
		}
	}
	if !sameHours(e.StatedTotal, s.Facts.StatedTotal) {
		if e.StatedTotal == nil {
			changes = append(changes, "no stated total")
		} else {
			changes = append(changes, fmt.Sprintf("stated total to %s h", *e.StatedTotal))
		}
		s.Facts.StatedTotal = e.StatedTotal
	}
	if len(changes) == 0 {
		return nil, nil
	}
	if s.Draft != nil {
		if billable := billableIndexes(s.Draft.Lines); len(billable) == 1 {
			q := int(s.Facts.Total())
			s.Draft.Lines[billable[0]].Quantity = &q
		}
	}
	s.Say(FromNote, "You changed the sheet: "+strings.Join(changes, "; ")+".")
	return changes, nil
}

func sameHours(a, b *Hours) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func orQuestion(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

type LineEdit struct {
	Description string
	Hours       Hours
	Rate        int
}

type DraftEdit struct {
	Title     string
	IssueDate string
	DueDate   string
	Lines     []LineEdit
}

func (s *Session) EditDraft(e DraftEdit) ([]string, error) {
	if s.Draft == nil {
		return nil, fmt.Errorf("there is no draft yet")
	}
	issue, err := time.Parse("2006-01-02", e.IssueDate)
	if err != nil {
		return nil, fmt.Errorf("the issue date %q is not YYYY-MM-DD", e.IssueDate)
	}
	due, err := time.Parse("2006-01-02", e.DueDate)
	if err != nil {
		return nil, fmt.Errorf("the due date %q is not YYYY-MM-DD", e.DueDate)
	}
	if due.Before(issue) {
		return nil, fmt.Errorf("the due date is before the issue date")
	}
	title := strings.TrimSpace(e.Title)
	if title == "" {
		return nil, fmt.Errorf("the invoice needs a title")
	}
	billable := billableIndexes(s.Draft.Lines)
	if len(e.Lines) != len(billable) {
		return nil, fmt.Errorf("the draft has %d billed lines, the edit %d", len(billable), len(e.Lines))
	}
	for n, edit := range e.Lines {
		if edit.Hours <= 0 {
			return nil, fmt.Errorf("line %d needs more than 0 hours", n+1)
		}
	}
	var changes []string
	if title != s.Draft.Title {
		s.Draft.Title = title
		changes = append(changes, "title")
	}
	if !issue.Equal(s.Draft.IssueDate.Time) {
		s.Draft.IssueDate = types.SerializableDate{Time: issue}
		changes = append(changes, "issue date "+e.IssueDate)
	}
	if !due.Equal(s.Draft.DueDate.Time) {
		s.Draft.DueDate = types.SerializableDate{Time: due}
		changes = append(changes, "due date "+e.DueDate)
	}
	for n, i := range billable {
		line, edit := &s.Draft.Lines[i], e.Lines[n]
		if line.Quantity == nil || Hours(*line.Quantity) != edit.Hours {
			q := int(edit.Hours)
			line.Quantity = &q
			changes = append(changes, fmt.Sprintf("line %d to %s h", n+1, edit.Hours))
		}
		if line.UnitPrice == nil || *line.UnitPrice != edit.Rate {
			r := edit.Rate
			line.UnitPrice = &r
			changes = append(changes, fmt.Sprintf("line %d's rate to %.2f", n+1, float64(edit.Rate)/100))
		}
		text := strings.TrimSpace(edit.Description)
		if current, _ := line.Description.Get(s.Draft.Language); text != "" && text != current {
			line.Description = invoice.LocalizedString{}
			line.Description.Set(s.Draft.Language, text)
			changes = append(changes, fmt.Sprintf("line %d's description", n+1))
		}
	}
	if len(changes) > 0 {
		s.Say(FromNote, "You changed the draft: "+strings.Join(changes, "; ")+".")
	}
	return changes, nil
}
