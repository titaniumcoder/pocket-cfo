package timesheet

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

const InstructPrompt = `You edit a draft invoice for a freelancer, on their instruction. You get the draft's editable part as JSON and one instruction, such as "add a line for travel costs, 1 × 240" or "split the hours into 100 h development and 36 h operations".

Answer with ONLY a JSON object — no prose around it, no code fences:
{"changed":<true when you changed anything, false when you return the draft as you received it>,"message":"<one or two short sentences: what you changed, or why you changed nothing>","title":"<title>","issue_date":"YYYY-MM-DD","due_date":"YYYY-MM-DD","lines":[{"type":"item","description":"<text>","quantity":<decimal>,"unit":"<unit>","unit_price":<decimal price per unit>},{"type":"text","description":"<a line of text>"}],"doubts":["<each listed doubt that is still open>"]}

Rules:
- Always return the whole draft: title, both dates and every line in order, including everything you did not touch.
- Change only what the instruction asks for, and keep every other value exactly as you received it.
- Write descriptions in the invoice's language.
- An item line has a quantity, a unit and a unit price; a text line has only a description.
- Worked hours carry the unit "hrs". An expense or any other cost that is not time (a ticket, a device, a flat fee) is its own line with quantity 1, its amount as the unit price, and a unit in the invoice's language that is not an hour unit, such as "Stk." in German or "pcs" in English.
- Return a doubt again unless the instruction settles it. Never add a doubt.
- The client, currency, language, tax, number and status are not yours to change. If the instruction asks for one of those, or is unclear, return the draft unchanged, set changed to false and say why in message.
- The timesheet the draft was made from may be attached. Use it when the instruction refers to it, for example to add the expenses it lists as their own lines. Never change the hours from it unless the instruction asks for that. If the instruction needs the sheet and it is not attached, change nothing and say so.
- When you change nothing, changed is false and nothing of the draft may differ from what you received, not even a unit or a rounding.`

type instructLine struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Quantity    *float64 `json:"quantity,omitempty"`
	Unit        string   `json:"unit,omitempty"`
	UnitPrice   *float64 `json:"unit_price,omitempty"`
}

type instructState struct {
	Language    string         `json:"invoice_language"`
	Currency    string         `json:"currency"`
	Title       string         `json:"title"`
	IssueDate   string         `json:"issue_date"`
	DueDate     string         `json:"due_date"`
	Lines       []instructLine `json:"lines"`
	Doubts      []string       `json:"doubts"`
	Instruction string         `json:"instruction"`
}

type Instructed struct {
	Changed   *bool          `json:"changed"`
	Message   string         `json:"message"`
	Title     string         `json:"title"`
	IssueDate string         `json:"issue_date"`
	DueDate   string         `json:"due_date"`
	Lines     []instructLine `json:"lines"`
	Doubts    []string       `json:"doubts"`
}

func InstructMessage(inv *invoice.InvoiceJson, instruction string) string {
	state := instructState{
		Language: string(inv.Language), Currency: inv.Currency, Title: inv.Title,
		IssueDate: inv.IssueDate.Format(time.DateOnly), DueDate: inv.DueDate.Format(time.DateOnly),
		Doubts: inv.Doubts, Instruction: instruction,
	}
	if state.Doubts == nil {
		state.Doubts = []string{}
	}
	for _, l := range inv.Lines {
		state.Lines = append(state.Lines, describeForInstruction(l, inv.Language))
	}
	raw, _ := json.MarshalIndent(state, "", "  ")
	return string(raw)
}

func describeForInstruction(l invoice.Line, lang invoice.InvoiceJsonLanguage) instructLine {
	text, _ := l.Description.Get(lang)
	if l.Type == invoice.LineTypeText {
		return instructLine{Type: string(invoice.LineTypeText), Description: text}
	}
	out := instructLine{Type: string(invoice.LineTypeItem), Description: text}
	if l.Quantity != nil {
		q := float64(*l.Quantity) / 100
		out.Quantity = &q
	}
	if l.Unit != nil {
		out.Unit = *l.Unit
	}
	if l.UnitPrice != nil {
		p := float64(*l.UnitPrice) / 100
		out.UnitPrice = &p
	}
	return out
}

const NoSheetLine = "No timesheet is attached: this draft was not made from one."

func SheetAttachedLine(name string) string {
	return fmt.Sprintf("Attached: %s, the timesheet this draft was made from.", name)
}

func SheetUnavailableLine(name string, why error) string {
	return fmt.Sprintf("No timesheet is attached: %s, the one this draft was made from, could not be read (%v).", name, why)
}

func DecodeInstructed(answer string) (Instructed, error) {
	var r Instructed
	if err := json.Unmarshal([]byte(jsonObjectIn(answer)), &r); err != nil {
		return Instructed{}, fmt.Errorf("the answer does not parse as an edited draft: %v", err)
	}
	return r, nil
}

func (r Instructed) ChangesNothing() bool {
	return r.Changed != nil && !*r.Changed
}

func ApplyInstructed(inv *invoice.InvoiceJson, r Instructed) error {
	title := strings.TrimSpace(r.Title)
	if title == "" {
		return fmt.Errorf("the edited draft has no title")
	}
	issue, err := time.Parse(time.DateOnly, r.IssueDate)
	if err != nil {
		return fmt.Errorf("the issue date %q is not YYYY-MM-DD", r.IssueDate)
	}
	due, err := time.Parse(time.DateOnly, r.DueDate)
	if err != nil {
		return fmt.Errorf("the due date %q is not YYYY-MM-DD", r.DueDate)
	}
	if due.Before(issue) {
		return fmt.Errorf("the due date is before the issue date")
	}
	lines, err := linesFromInstruction(inv, r.Lines)
	if err != nil {
		return err
	}
	inv.Title = title
	inv.IssueDate, inv.DueDate = types.SerializableDate{Time: issue}, types.SerializableDate{Time: due}
	inv.Lines = lines
	inv.Doubts = doubtsStillOpen(inv.Doubts, r.Doubts)
	return nil
}

func linesFromInstruction(inv *invoice.InvoiceJson, proposed []instructLine) ([]invoice.Line, error) {
	if len(proposed) == 0 {
		return nil, fmt.Errorf("the edited draft has no lines")
	}
	vat := vatRateOfTheItems(inv.Lines)
	var lines []invoice.Line
	for n, p := range proposed {
		text := strings.TrimSpace(p.Description)
		if text == "" {
			return nil, fmt.Errorf("line %d has no description", n+1)
		}
		line := invoice.Line{Description: keptTranslation(inv, text)}
		switch p.Type {
		case string(invoice.LineTypeText):
			line.Type = invoice.LineTypeText
		case string(invoice.LineTypeItem), "":
			if p.Quantity == nil || *p.Quantity == 0 {
				return nil, fmt.Errorf("line %d (%s) has no quantity", n+1, text)
			}
			if p.UnitPrice == nil || *p.UnitPrice < 0 {
				return nil, fmt.Errorf("line %d (%s) has no unit price", n+1, text)
			}
			q, price := int(math.Round(*p.Quantity*100)), int(math.Round(*p.UnitPrice*100))
			line.Quantity, line.UnitPrice, line.VatRate = &q, &price, vat
			if unit := strings.TrimSpace(p.Unit); unit != "" {
				line.Unit = &unit
			}
		default:
			return nil, fmt.Errorf("line %d has the unknown type %q", n+1, p.Type)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func vatRateOfTheItems(lines []invoice.Line) *int {
	for _, l := range lines {
		if l.Type != invoice.LineTypeText && l.VatRate != nil {
			rate := *l.VatRate
			return &rate
		}
	}
	return nil
}

func keptTranslation(inv *invoice.InvoiceJson, text string) invoice.LocalizedString {
	for _, l := range inv.Lines {
		if current, _ := l.Description.Get(inv.Language); current == text {
			return l.Description
		}
	}
	var fresh invoice.LocalizedString
	fresh.Set(inv.Language, text)
	return fresh
}

func doubtsStillOpen(before, after []string) []string {
	still := map[string]bool{}
	for _, d := range after {
		still[strings.TrimSpace(d)] = true
	}
	var open []string
	for _, d := range before {
		if still[strings.TrimSpace(d)] {
			open = append(open, d)
		}
	}
	return open
}
