package tracker

import (
	"context"
	"time"
)

type plannedVacation struct {
	first, last time.Time
	reason      string
}

type VacationRow struct {
	Label       string
	Hours       string
	AmountCents int
}

func (t *Tracker) plannedVacations(ctx context.Context) []plannedVacation {
	if t.Budget == nil {
		return nil
	}
	bf, err := t.Budget.File(ctx)
	if err != nil {
		return nil
	}
	var out []plannedVacation
	for _, v := range bf.Vacations {
		first, last, err := v.Days()
		if err != nil {
			continue
		}
		out = append(out, plannedVacation{
			first:  inLocation(first, t.Loc),
			last:   inLocation(last, t.Loc),
			reason: v.Reason,
		})
	}
	return out
}

func inLocation(day time.Time, loc *time.Location) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
}

func (v plannedVacation) workdaysIn(from, to time.Time, holidays map[string]bool) int {
	if v.first.After(from) {
		from = v.first
	}
	if v.last.Before(to) {
		to = v.last
	}
	if to.Before(from) {
		return 0
	}
	return countWorkdays(from, to, holidays)
}

func vacationWorkdays(vacations []plannedVacation, from, to time.Time, holidays map[string]bool) int {
	days := 0
	for _, v := range vacations {
		days += v.workdaysIn(from, to, holidays)
	}
	return days
}

func (v plannedVacation) label() string {
	return v.dateRange() + " · " + v.reason
}

func (v plannedVacation) dateRange() string {
	switch {
	case v.first.Equal(v.last):
		return v.last.Format("02.01.06")
	case v.first.Year() == v.last.Year():
		return v.first.Format("02.01.") + "–" + v.last.Format("02.01.06")
	default:
		return v.first.Format("02.01.06") + "–" + v.last.Format("02.01.06")
	}
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func (f Figures) ShowExpectedTotal() bool {
	return f.ShowVacation || len(f.ExpectedVacations) > 0
}
