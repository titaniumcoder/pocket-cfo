package budgetdata

import (
	"strings"
	"testing"
)

func vacation(from string, until *string, reason string) Vacation {
	return Vacation{From: from, Until: until, Reason: reason}
}

func ptr(s string) *string { return &s }

func TestVacationWithoutUntilIsASingleDay(t *testing.T) {
	v := vacation("2026-12-24", nil, "Off")
	if got := v.LastDay(); got != "2026-12-24" {
		t.Fatalf("LastDay() = %q, want the from date", got)
	}
	if err := ValidateBudget(BudgetFile{Vacations: []Vacation{v}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVacationsValidWhenOrderedAndApart(t *testing.T) {
	f := BudgetFile{Vacations: []Vacation{
		vacation("2026-12-07", ptr("2026-12-12"), "Christmas"),
		vacation("2026-08-03", ptr("2026-08-14"), "Off"),
		vacation("2026-12-13", nil, "Off"),
	}}
	if err := ValidateBudget(f); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVacationRefusals(t *testing.T) {
	cases := []struct {
		name      string
		vacations []Vacation
		want      string
	}{
		{"until before from", []Vacation{vacation("2026-12-12", ptr("2026-12-07"), "Off")}, "before it"},
		{"invalid from", []Vacation{vacation("2026-13-01", nil, "Off")}, "invalid date"},
		{"invalid until", []Vacation{vacation("2026-12-01", ptr("soon"), "Off")}, "invalid date"},
		{"no reason", []Vacation{vacation("2026-12-01", nil, "")}, "no reason"},
		{"overlap", []Vacation{
			vacation("2026-12-07", ptr("2026-12-12"), "Off"),
			vacation("2026-12-12", nil, "Off"),
		}, "overlaps"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBudget(BudgetFile{Vacations: tc.vacations})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one containing %q", err, tc.want)
			}
		})
	}
}
