package timesheet

import (
	"strings"
	"testing"
)

func TestHoursAndAmountsAcceptTheWayTheyAreTyped(t *testing.T) {
	for in, want := range map[string]Hours{"134": 13400, "134.5": 13450, "134,5": 13450, " 7,25 ": 725} {
		if got, err := ParseHours(in); err != nil || got != want {
			t.Errorf("ParseHours(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseHours("1.234,5"); err == nil {
		t.Error("an ambiguous thousands-and-comma figure was accepted")
	}
	if got, err := ParseCents("75,00"); err != nil || got != 7500 {
		t.Errorf("ParseCents = %v, %v", got, err)
	}
	if _, err := ParseCents("-1"); err == nil {
		t.Error("a negative rate was accepted")
	}
}

func TestCorrectingTheSheetMovesAOneLineDraftAlong(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{Entries: []Entry{{Hours: 6000}, {Hours: 7400}}, StatedTotal: ptr(Hours(13600))})
	changes, err := s.EditFacts(FactsEdit{PeriodFrom: "2026-11-01", PeriodTo: "2026-11-30", EntryHours: []Hours{6000, 7600}, StatedTotal: ptr(Hours(13600))})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || *s.Draft.Lines[0].Quantity != 13600 {
		t.Errorf("changes = %v, quantity %d", changes, *s.Draft.Lines[0].Quantity)
	}
	s.EditFacts(FactsEdit{PeriodFrom: "2026-11-01", PeriodTo: "2026-11-30", EntryHours: []Hours{6000, 7600}})
	if *s.Draft.Lines[0].Quantity != 13600 || s.Facts.StatedTotal != nil {
		t.Error("clearing the stated total must fall back to the lines' sum")
	}
	last := s.Turns[len(s.Turns)-1]
	if last.From != FromNote || !strings.Contains(last.Text, "no stated total") {
		t.Errorf("last turn = %+v", last)
	}
}

func TestASheetEditThatChangesNothingSaysNothing(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{Entries: []Entry{{Hours: 100}}})
	before := len(s.Turns)
	changes, err := s.EditFacts(FactsEdit{EntryHours: []Hours{100}})
	if err != nil || changes != nil || len(s.Turns) != before {
		t.Errorf("changes = %v, err %v, turns %d → %d", changes, err, before, len(s.Turns))
	}
}

func TestBadSheetEditsAreRefused(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{Entries: []Entry{{Hours: 100}}})
	for _, e := range []FactsEdit{
		{PeriodFrom: "1.11.2026", EntryHours: []Hours{100}},
		{EntryHours: []Hours{0}},
		{EntryHours: []Hours{100, 200}},
	} {
		if _, err := s.EditFacts(e); err == nil {
			t.Errorf("edit %+v was accepted", e)
		}
	}
}

func TestThePersonMayChangeEverythingOnTheDraftIncludingTheRate(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{StatedTotal: ptr(Hours(13600))})
	changes, err := s.EditDraft(DraftEdit{
		Title: "Musterfirma / November 2026", IssueDate: "2026-12-01", DueDate: "2026-12-31",
		Lines: []LineEdit{{Description: "Betrieb und Weiterentwicklung", Hours: 12600, Rate: 8000}, {Description: "Rufbereitschaft", Hours: 1000, Rate: 5000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 6 {
		t.Errorf("changes = %v", changes)
	}
	l := s.Draft.Lines
	if *l[1].UnitPrice != 8000 || *l[1].Quantity != 12600 || *l[2].Description.De != "Rufbereitschaft" || l[2].Description.Bg != nil || l[1].Description.Bg == nil {
		t.Errorf("lines = %+v", l)
	}
	if s.Draft.DueDate.Format("2006-01-02") != "2026-12-31" {
		t.Error("due date not taken")
	}
}

func TestBadDraftEditsAreRefused(t *testing.T) {
	s := started(t, oneLineDraft(), Facts{StatedTotal: ptr(Hours(100))})
	line := []LineEdit{{Hours: 100, Rate: 7500}}
	for _, e := range []DraftEdit{
		{Title: "x", IssueDate: "2026-12-10", DueDate: "2026-12-01", Lines: line},
		{Title: " ", IssueDate: "2026-12-01", DueDate: "2026-12-10", Lines: line},
		{Title: "x", IssueDate: "soon", DueDate: "2026-12-10", Lines: line},
		{Title: "x", IssueDate: "2026-12-01", DueDate: "2026-12-10", Lines: []LineEdit{{Hours: 0, Rate: 1}}},
		{Title: "x", IssueDate: "2026-12-01", DueDate: "2026-12-10", Lines: nil},
	} {
		if _, err := s.EditDraft(e); err == nil {
			t.Errorf("edit %+v was accepted", e)
		}
	}
}
