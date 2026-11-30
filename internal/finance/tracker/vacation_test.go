package tracker

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	d, _ := time.ParseInLocation("2006-01-02", s, time.UTC)
	return d
}

func december2026Christmas() []plannedVacation {
	return []plannedVacation{{first: day("2026-12-07"), last: day("2026-12-12"), reason: "Christmas"}}
}

var immaculateConception = map[string]bool{"2026-12-08": true}

func expectedFor(t *testing.T, f *Figures, start, end, today time.Time, vacations []plannedVacation) {
	t.Helper()
	trk := &Tracker{HoursPerDay: 8, Loc: time.UTC}
	if _, _, ok := f.computeExpected(trk, start.Year(), start, end, today, false, nil, nil, immaculateConception, 7500, vacations); !ok {
		t.Fatalf("computeExpected failed: %s", f.ExpectedErr)
	}
}

func TestAPlannedVacationCostsItsWorkdaysWithoutTheHoliday(t *testing.T) {
	var f Figures
	expectedFor(t, &f, day("2026-12-01"), day("2026-12-31"), day("2026-11-30"), december2026Christmas())

	if len(f.ExpectedVacations) != 1 {
		t.Fatalf("vacation rows = %+v, want one", f.ExpectedVacations)
	}
	row := f.ExpectedVacations[0]
	if row.Label != "07.12.–12.12.26 · Christmas" {
		t.Errorf("label = %q", row.Label)
	}
	if row.Hours != "32" || row.AmountCents != 240000 {
		t.Errorf("row = %+v, want 4 workdays: 32 h, €2,400", row)
	}
	if got := f.ExpectedCents - f.ExpectedNetCents; got != 240000 {
		t.Errorf("expected total is %d cents below expected, want 240000", got)
	}
}

func TestOnlyTheVacationDaysStillAheadAreDeducted(t *testing.T) {
	var f Figures
	expectedFor(t, &f, day("2026-12-01"), day("2026-12-31"), day("2026-12-09"), december2026Christmas())

	if len(f.ExpectedVacations) != 1 || f.ExpectedVacations[0].AmountCents != 180000 {
		t.Fatalf("rows = %+v, want 9th–11th only: €1,800", f.ExpectedVacations)
	}
}

func TestAVacationInAnotherMonthLeavesThisMonthAlone(t *testing.T) {
	var f Figures
	expectedFor(t, &f, day("2027-01-01"), day("2027-01-31"), day("2026-11-30"), december2026Christmas())

	if len(f.ExpectedVacations) != 0 || f.ExpectedCents != f.ExpectedNetCents {
		t.Errorf("January lost money to a December vacation: %+v", f)
	}
}

func TestPlannedDaysComeOutOfTheFlatAllowanceNotOnTopOfIt(t *testing.T) {
	f := Figures{VacationRemaining: 10}
	expectedFor(t, &f, day("2026-01-01"), day("2026-12-31"), day("2026-11-30"), december2026Christmas())

	if f.VacationHoursDeducted != "48" {
		t.Errorf("flat vacation = %s h, want the 6 unplanned days: 48 h", f.VacationHoursDeducted)
	}
	if got := f.ExpectedCents - f.ExpectedNetCents; got != 10*60000 {
		t.Errorf("deducted %d cents, want the 10 remaining days: 600000", got)
	}
	if f.VacationCentsDeducted+f.ExpectedVacations[0].AmountCents != f.ExpectedCents-f.ExpectedNetCents {
		t.Error("flat and planned rows do not add up to the deduction")
	}
}

func TestPlannedDaysBeyondTheAllowanceStillCount(t *testing.T) {
	f := Figures{VacationRemaining: 2}
	expectedFor(t, &f, day("2026-01-01"), day("2026-12-31"), day("2026-11-30"), december2026Christmas())

	if f.ShowVacation {
		t.Error("no flat vacation should be left once planned days exceed it")
	}
	if got := f.ExpectedCents - f.ExpectedNetCents; got != 240000 {
		t.Errorf("deducted %d cents, want the 4 planned days: 240000", got)
	}
}

func TestAVacationLabelNamesItsDates(t *testing.T) {
	cases := map[string]plannedVacation{
		"24.12.26 · Christmas Eve":          {first: day("2026-12-24"), last: day("2026-12-24"), reason: "Christmas Eve"},
		"28.12.26–02.01.27 · New Year":      {first: day("2026-12-28"), last: day("2027-01-02"), reason: "New Year"},
		"03.08.–14.08.26 · Summer holidays": {first: day("2026-08-03"), last: day("2026-08-14"), reason: "Summer holidays"},
	}
	for want, v := range cases {
		if got := v.label(); got != want {
			t.Errorf("label = %q, want %q", got, want)
		}
	}
}

func TestPlannedVacationsAreReadFromTheBudget(t *testing.T) {
	trk := &Tracker{Loc: time.UTC, Budget: newTestBudget(t, map[string]string{"budget.json": `{"groups":[],
		"vacations":[{"from":"2026-12-24","reason":"Christmas Eve"}]}`})}
	got := trk.plannedVacations(context.Background())
	if len(got) != 1 || !got[0].first.Equal(got[0].last) || got[0].reason != "Christmas Eve" {
		t.Errorf("vacations = %+v, want one single day", got)
	}
	if (&Tracker{}).plannedVacations(context.Background()) != nil {
		t.Error("no budget should mean no vacations")
	}
}

func TestRenderPageListsPlannedVacationsUnderExpected(t *testing.T) {
	f := Figures{
		LastUpdated:       "—",
		Mode:              "month",
		Currency:          "€",
		ShowExpected:      true,
		ExpectedRange:     "01.12. - 31.12.26",
		ExpectedHours:     "176",
		ExpectedRate:      "75",
		ExpectedCents:     1320000,
		ExpectedVacations: []VacationRow{{Label: "07.12.–12.12.26 · Christmas", Hours: "32", AmountCents: 240000}},
		ExpectedNetHours:  "144",
		ExpectedNetCents:  1080000,
		TotalHours:        "144:00",
		TotalRate:         "75",
		TotalCents:        1080000,
	}
	rec := httptest.NewRecorder()
	RenderPage(rec, f)
	body := rec.Body.String()

	for _, want := range []string{`<div class="row vacation"><span class="label">07.12.–12.12.26 · Christmas</span>`, "32 h &times; 75"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(body, "Expected total") {
		t.Error("Income already carries the expected total — no second row for it")
	}
	if strings.Contains(body, ">Vacation<") {
		t.Error("the flat Vacation row should stay hidden without a remaining allowance")
	}
}
