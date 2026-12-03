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

type LineEdit struct {
	Description string
	Hours       Hours
	Unit        *string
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
	changes, err := ApplyEdit(s.Draft, e)
	if err != nil {
		return nil, err
	}
	if len(changes) > 0 {
		s.Say(FromNote, "You changed the draft: "+strings.Join(changes, "; ")+".")
	}
	return changes, nil
}

func ApplyEdit(draft *invoice.InvoiceJson, e DraftEdit) ([]string, error) {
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
	billable := billableIndexes(draft.Lines)
	if len(e.Lines) != len(billable) {
		return nil, fmt.Errorf("the draft has %d billed lines, the edit %d", len(billable), len(e.Lines))
	}
	for n, edit := range e.Lines {
		if edit.Hours <= 0 {
			return nil, fmt.Errorf("line %d needs more than 0 hours", n+1)
		}
	}
	var changes []string
	if title != draft.Title {
		draft.Title = title
		changes = append(changes, "title")
	}
	if !issue.Equal(draft.IssueDate.Time) {
		draft.IssueDate = types.SerializableDate{Time: issue}
		changes = append(changes, "issue date "+e.IssueDate)
	}
	if !due.Equal(draft.DueDate.Time) {
		draft.DueDate = types.SerializableDate{Time: due}
		changes = append(changes, "due date "+e.DueDate)
	}
	for n, i := range billable {
		line, edit := &draft.Lines[i], e.Lines[n]
		if line.Quantity == nil || Hours(*line.Quantity) != edit.Hours {
			q := int(edit.Hours)
			line.Quantity = &q
			changes = append(changes, fmt.Sprintf("line %d's quantity to %s", n+1, edit.Hours))
		}
		if edit.Unit != nil && unitOf(line) != strings.TrimSpace(*edit.Unit) {
			line.Unit = nil
			if u := strings.TrimSpace(*edit.Unit); u != "" {
				line.Unit = &u
			}
			changes = append(changes, fmt.Sprintf("line %d's unit to %q", n+1, unitOf(line)))
		}
		if line.UnitPrice == nil || *line.UnitPrice != edit.Rate {
			r := edit.Rate
			line.UnitPrice = &r
			changes = append(changes, fmt.Sprintf("line %d's rate to %.2f", n+1, float64(edit.Rate)/100))
		}
		text := strings.TrimSpace(edit.Description)
		if current, _ := line.Description.Get(draft.Language); text != "" && text != current {
			line.Description = invoice.LocalizedString{}
			line.Description.Set(draft.Language, text)
			changes = append(changes, fmt.Sprintf("line %d's description", n+1))
		}
	}
	return changes, nil
}

func unitOf(line *invoice.Line) string {
	if line.Unit == nil {
		return ""
	}
	return *line.Unit
}
