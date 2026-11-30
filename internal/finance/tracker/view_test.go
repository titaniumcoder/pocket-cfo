package tracker

import (
	"testing"
	"time"
)

func TestFreeWorkdays(t *testing.T) {
	day := func(s string) time.Time {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	start := day("2026-01-05") // Monday
	today := day("2026-01-12") // Monday (exclusive upper bound)

	holidays := map[string]bool{"2026-01-06": true}                     // Tue is a public holiday
	billable := map[string]bool{"2026-01-07": true, "2026-01-08": true} // Wed, Thu worked

	// Workdays before today: Mon 5, Tue 6 (holiday), Wed 7 (billable), Thu 8
	// (billable), Fri 9. Sat 10 / Sun 11 are weekends. Free = Mon 5 + Fri 9 = 2.
	if got := freeWorkdays(start, today, holidays, billable); got != 2 {
		t.Errorf("freeWorkdays = %d, want 2", got)
	}
}

func TestFreeWorkdaysNoneTakenIsZero(t *testing.T) {
	day := func(s string) time.Time {
		d, _ := time.Parse("2006-01-02", s)
		return d
	}
	start := day("2026-03-02") // Monday
	today := day("2026-03-07") // Saturday

	// Every workday Mon–Fri has billable time → no free days taken.
	billable := map[string]bool{
		"2026-03-02": true, "2026-03-03": true, "2026-03-04": true,
		"2026-03-05": true, "2026-03-06": true,
	}
	if got := freeWorkdays(start, today, map[string]bool{}, billable); got != 0 {
		t.Errorf("freeWorkdays = %d, want 0", got)
	}
}

func TestAMonthIsNotOverOnItsLastDay(t *testing.T) {
	start := day("2026-11-01")
	if pastPeriod(start, time.Date(2026, 11, 30, 23, 59, 0, 0, time.UTC), 1) {
		t.Error("the evening of the 30th still belongs to a November in progress")
	}
	if !pastPeriod(start, day("2026-12-01"), 1) {
		t.Error("November is over once December starts")
	}
}

func TestNoWorkdayLeftShowsNoExpectedSection(t *testing.T) {
	var f Figures
	trk := &Tracker{HoursPerDay: 8, Loc: time.UTC}
	lastDay := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	f.computeExpected(trk, 2026, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), lastDay, lastDay, true, nil, nil, nil, 7500, nil)
	if f.hasExpectedWork(lastDay, lastDay) {
		t.Error("the last day, already tracked, leaves 0 h × 75 — nothing to expect")
	}

	f = Figures{}
	f.computeExpected(trk, 2026, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), lastDay, lastDay, false, nil, nil, nil, 7500, nil)
	if !f.hasExpectedWork(lastDay, lastDay) {
		t.Error("an untracked last workday is still work to expect")
	}
}
