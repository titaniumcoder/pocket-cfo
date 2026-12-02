package timesheet

import (
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

func ptr[T any](v T) *T { return &v }

func oneLineDraft() *invoice.InvoiceJson {
	return &invoice.InvoiceJson{
		Number: "INV-0000000003", Language: invoice.InvoiceJsonLanguageDe, Currency: "EUR", Title: "Musterfirma / Oktober 2026",
		Recipient: invoice.RecipientSnapshot{Number: 2},
		Lines: []invoice.Line{{
			Description: invoice.LocalizedString{De: ptr("Betrieb und Weiterentwicklung"), Bg: ptr("Експлоатация")},
			Quantity:    ptr(12000), Unit: ptr("hrs"), UnitPrice: ptr(7500), VatRate: ptr(0),
		}},
	}
}

func twoLineDraft() *invoice.InvoiceJson {
	d := oneLineDraft()
	d.Lines = append([]invoice.Line{{Type: invoice.LineTypeText, Description: invoice.LocalizedString{De: ptr("Leistungen")}}}, d.Lines...)
	d.Lines = append(d.Lines, invoice.Line{
		Description: invoice.LocalizedString{De: ptr("Bereitschaft"), Bg: ptr("Дежурство")},
		Quantity:    ptr(1000), Unit: ptr("hrs"), UnitPrice: ptr(5000), VatRate: ptr(0),
	})
	return d
}

func started(t *testing.T, draft *invoice.InvoiceJson, facts Facts) *Session {
	t.Helper()
	s := &Session{Facts: facts}
	s.Begin(Start{Draft: draft, History: []Past{{Number: "INV-0000000002"}}})
	return s
}

func TestASingleLineInvoiceTakesTheSheetsTotalStraightAway(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(13600))})
	if got := *s.Draft.Lines[0].Quantity; got != 13600 {
		t.Errorf("quantity = %d, want 13600", got)
	}
	if !s.ReadyToCommit() {
		t.Errorf("open = %v, want nothing to settle for a clean one-line sheet", s.OpenQuestions())
	}
}

func TestEveryDoubtMustBeCheckedBeforeConfirming(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(13600)), Doubts: []string{"line 2: the 4 could be a 9"}})
	open := s.OpenQuestions()
	if len(open) != 1 || open[0].Kind != KindDoubt || s.ReadyToCommit() {
		t.Fatalf("open = %+v, want the doubt as a question that blocks confirm", open)
	}
	got, err := s.Answer(open[0].ID, CheckedOption)
	if err != nil {
		t.Fatal(err)
	}
	if got.NeedsApp {
		t.Error("checking a doubt needs no model turn")
	}
	if !s.ReadyToCommit() {
		t.Error("with the doubt checked, the draft should be ready")
	}
}

func TestSeveralLinesAskHowTheHoursSplit(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{StatedTotal: ptr(Hours(13600))})
	open := s.OpenQuestions()
	if len(open) != 1 || !strings.Contains(open[0].Text, "136.00") || s.ReadyToCommit() {
		t.Fatalf("open = %+v", open)
	}
	if *s.Draft.Lines[1].Quantity != 12000 {
		t.Error("the old hours must stay until the split is settled, not be guessed")
	}
}

func TestAnUnmatchedClientIsAskedWithTheClientList(t *testing.T) {
	s := &Session{Facts: Facts{ClientName: "Muster"}}
	clients := []Client{{1, "Example Client AG"}, {2, "Musterfirma GmbH"}}
	s.Begin(Start{Clients: clients})
	open := s.OpenQuestions()
	if len(open) != 1 || open[0].Kind != KindClient || len(open[0].Options) != 2 || s.Draft != nil {
		t.Fatalf("open = %+v", open)
	}
	c, ok := ClientFromOption(open[0].Options[1], clients)
	if !ok || c.Number != 2 {
		t.Errorf("option %q maps to %+v", open[0].Options[1], c)
	}
}

func TestAClientWithoutHistoryStopsTheConversation(t *testing.T) {
	s := &Session{}
	s.Begin(Start{NoDraft: "Fresh GmbH has no invoice yet — write the first one by hand."})
	if s.Stopped == "" || s.Draft != nil || s.ReadyToCommit() {
		t.Errorf("session = %+v", s)
	}
}

func TestTheModelCanSplitLinesButNeverTouchARate(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{StatedTotal: ptr(Hours(13600))})
	split := s.OpenQuestions()[0]
	s.Answer(split.ID, "126 on operations, 10 on standby")
	reply, err := DecodeReply(`{"message":"Done.","resolved":["` + split.ID + `"],
		"changes":{"title":"Musterfirma / November 2026","lines":[
			{"description":"Betrieb und Weiterentwicklung","hours":126,"unit_price":1,"amount":99},
			{"description":"Bereitschaftsdienst","hours":10,"rate":1}]},
		"unit_price":1}`)
	if err != nil {
		t.Fatal(err)
	}
	s.TakeReply(reply)

	lines := s.Draft.Lines
	if len(lines) != 3 || lines[0].Type != invoice.LineTypeText {
		t.Fatalf("lines = %+v, want the text line kept in front of two billed lines", lines)
	}
	if *lines[1].Quantity != 12600 || *lines[1].UnitPrice != 7500 || *lines[2].Quantity != 1000 || *lines[2].UnitPrice != 5000 {
		t.Errorf("quantities %d/%d, rates %d/%d: the rates must come from the template",
			*lines[1].Quantity, *lines[2].Quantity, *lines[1].UnitPrice, *lines[2].UnitPrice)
	}
	if lines[1].Description.Bg == nil {
		t.Error("an unchanged description must keep its Bulgarian text")
	}
	if lines[2].Description.Bg != nil || *lines[2].Description.De != "Bereitschaftsdienst" {
		t.Error("a reworded description drops its stale Bulgarian text, which CI translates afresh")
	}
	if s.Draft.Title != "Musterfirma / November 2026" {
		t.Errorf("title = %q", s.Draft.Title)
	}
	if !s.ReadyToCommit() {
		t.Errorf("open = %+v, want the split resolved", s.OpenQuestions())
	}
}

func TestMoreLinesThanTheTemplateRepeatTheLastBilledLinesRate(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(1000))})
	reply, _ := DecodeReply(`{"changes":{"lines":[{"description":"A","hours":4},{"description":"B","hours":6},{"description":"C","hours":0}]}}`)
	s.TakeReply(reply)
	if len(s.Draft.Lines) != 2 || *s.Draft.Lines[1].UnitPrice != 7500 || *s.Draft.Lines[1].Quantity != 600 {
		t.Errorf("lines = %+v", s.Draft.Lines)
	}
	last := s.Turns[len(s.Turns)-1]
	if !strings.Contains(last.Text, "no hours") {
		t.Errorf("a zero-hour line must be reported, last turn = %+v", last)
	}
}

func TestTheModelCannotSettleWhatIsThePersonsToCheck(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(100)), Doubts: []string{"smudge"}})
	doubt := s.OpenQuestions()[0]
	reply, _ := DecodeReply(`{"resolved":["` + doubt.ID + `"]}`)
	s.TakeReply(reply)
	if len(s.OpenQuestions()) != 1 {
		t.Error("the model resolved a doubt only the person can check")
	}
}

func TestAnsweringTwiceOrNothingIsRefused(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(100)), Doubts: []string{"smudge"}})
	id := s.OpenQuestions()[0].ID
	if _, err := s.Answer(id, "  "); err == nil {
		t.Error("an empty answer was accepted")
	}
	s.Answer(id, CheckedOption)
	if _, err := s.Answer(id, CheckedOption); err == nil {
		t.Error("a settled question was answered again")
	}
	if _, err := s.Answer("q99-1", "x"); err == nil {
		t.Error("an unknown question was answered")
	}
}

func TestTheTurnMessageCarriesTheStateTheModelNeeds(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{PeriodFrom: "2026-11-01", PeriodTo: "2026-11-30", StatedTotal: ptr(Hours(13600)),
		Entries: []Entry{{Date: "2026-11-03", Description: "Ops", Hours: 6000}}})
	msg := s.TurnMessage("Musterfirma GmbH (#2)")
	for _, want := range []string{`"invoice_language": "de"`, "2026-11-01 – 2026-11-30", "Bereitschaft", `"rate": "75.00"`, "How should the 136.00 h split", "INV-0000000002", "Ops 60.00 h"} {
		if !strings.Contains(msg, want) {
			t.Errorf("turn message is missing %q:\n%s", want, msg)
		}
	}
}

func TestChangingTheClientRetiresTheOldDraftsQuestionsButKeepsDoubts(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{StatedTotal: ptr(Hours(13600)), Doubts: []string{"smudge"}})
	if len(s.OpenQuestions()) != 2 {
		t.Fatalf("open = %+v, want the split and the doubt", s.OpenQuestions())
	}
	s.Begin(Start{Draft: oneLineDraft(), History: []Past{{Number: "INV-0000000001"}}})
	open := s.OpenQuestions()
	if len(open) != 1 || open[0].Kind != KindDoubt {
		t.Errorf("open = %+v, want only the one doubt, asked once", open)
	}
}
