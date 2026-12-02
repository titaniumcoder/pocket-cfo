package timesheet

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

const TurnPrompt = `You help a freelancer turn a client's timesheet into a draft invoice. The person uploaded the sheet and has it in front of them; you see only what was read from it. You talk with them in short, plain sentences and settle what is unclear: how the hours split over the invoice's lines, the line descriptions, and the title (usually it names the period, like the client's earlier titles do).

You get the current state as JSON: what was read from the sheet, the draft invoice's title and lines, the client's earlier invoices, the open questions, and the conversation so far.

Answer with ONLY a JSON object — no prose around it, no code fences:
{"message":"<what you say, short; empty when you have nothing to say>","questions":[{"text":"<a question>","options":["<a short answer to click>"]}],"resolved":["<id of an open question that the person's words have now settled>"],"changes":{"title":"<new title, or omit>","lines":[{"description":"<line text in the invoice's language>","hours":<decimal hours>}]}}

Rules:
- changes.lines, when present, replaces ALL billed lines, in order. Omit it when the lines stay as they are.
- You never set a rate, a price, an amount, a date or a client: those are not yours to change. Rates come from the earlier invoices; the person edits anything else themselves.
- Keep the earlier invoices' wording for line descriptions unless the person asks for different wording; write in the invoice's language.
- Ask only what you cannot settle from the state. Offer options when the answer is one of a few; leave options empty for an open answer.
- Mark a question resolved only when the person's words settled it. Never resolve a doubt-kind or client-kind question; those are the person's to check.
- Never invent hours: use only figures from the sheet or from the person.`

type turnState struct {
	Language   string     `json:"invoice_language"`
	Client     string     `json:"client"`
	Sheet      sheetState `json:"sheet"`
	Title      string     `json:"draft_title"`
	Lines      []PastLine `json:"draft_lines"`
	Total      string     `json:"draft_total"`
	History    []Past     `json:"earlier_invoices"`
	Open       []Question `json:"open_questions"`
	Transcript []string   `json:"conversation"`
}

type sheetState struct {
	Period      string   `json:"period"`
	Entries     []string `json:"entries"`
	StatedTotal string   `json:"stated_total,omitempty"`
	LinesTotal  string   `json:"lines_total"`
}

func (s *Session) TurnMessage(client string) string {
	state := turnState{
		Client:  client,
		History: s.History,
		Open:    s.OpenQuestions(),
		Sheet: sheetState{
			Period:     strings.Trim(s.Facts.PeriodFrom+" – "+s.Facts.PeriodTo, " –"),
			LinesTotal: s.Facts.EntriesTotal().String(),
		},
	}
	if s.Facts.StatedTotal != nil {
		state.Sheet.StatedTotal = s.Facts.StatedTotal.String()
	}
	for _, e := range s.Facts.Entries {
		state.Sheet.Entries = append(state.Sheet.Entries, strings.TrimSpace(fmt.Sprintf("%s %s %s h", e.Date, e.Description, e.Hours)))
	}
	if s.Draft != nil {
		state.Language = string(s.Draft.Language)
		state.Title = s.Draft.Title
		state.Lines = DescribeLines(s.Draft.Lines, s.Draft.Language)
		if totals, err := money.Compute(s.Draft); err == nil {
			state.Total = fmt.Sprintf("%.2f %s", float64(totals.GrandTotal)/100, s.Draft.Currency)
		}
	}
	for _, t := range s.Turns {
		line := t.From + ": " + t.Text
		for _, q := range t.Questions {
			line += fmt.Sprintf(" [question %s: %s]", q.ID, q.Text)
			if q.Answer != "" {
				line += " → " + q.Answer
			}
		}
		state.Transcript = append(state.Transcript, strings.TrimSpace(line))
	}
	raw, _ := json.MarshalIndent(state, "", "  ")
	return string(raw)
}

func DescribeLines(lines []invoice.Line, lang invoice.InvoiceJsonLanguage) []PastLine {
	var out []PastLine
	for _, l := range lines {
		text, _ := l.Description.Get(lang)
		p := PastLine{Description: text}
		if l.Type != invoice.LineTypeText {
			if l.Quantity != nil {
				p.Hours = Hours(*l.Quantity).String()
			}
			if l.Unit != nil {
				p.Unit = *l.Unit
			}
			if l.UnitPrice != nil {
				p.Rate = fmt.Sprintf("%.2f", float64(*l.UnitPrice)/100)
			}
		}
		out = append(out, p)
	}
	return out
}

func PastOf(inv *invoice.InvoiceJson) Past {
	return Past{
		Number:    inv.Number,
		IssueDate: inv.IssueDate.Format("2006-01-02"),
		Title:     inv.Title,
		Lines:     DescribeLines(inv.Lines, inv.Language),
	}
}
