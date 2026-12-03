package timesheet

import (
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

func TestThePersonMayChangeEverythingOnTheDraftIncludingTheRate(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{TotalHours: 13600})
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
	s := started(t, oneLineDraft(), Facts{TotalHours: 100})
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

func TestTheUnitOfALineCanBeChangedOrLeftAlone(t *testing.T) {
	s := started(t, twoLineDraft(), Facts{TotalHours: 13600})
	pcs := "Stk."
	changes, err := s.EditDraft(DraftEdit{
		Title: s.Draft.Title, IssueDate: s.Draft.IssueDate.Format("2006-01-02"), DueDate: s.Draft.DueDate.Format("2006-01-02"),
		Lines: []LineEdit{{Hours: Hours(*s.Draft.Lines[1].Quantity), Rate: *s.Draft.Lines[1].UnitPrice},
			{Hours: Hours(*s.Draft.Lines[2].Quantity), Rate: *s.Draft.Lines[2].UnitPrice, Unit: &pcs}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || *s.Draft.Lines[2].Unit != "Stk." || s.Draft.Lines[1].Unit == nil {
		t.Errorf("changes %v, units %v %v", changes, s.Draft.Lines[1].Unit, s.Draft.Lines[2].Unit)
	}
}
