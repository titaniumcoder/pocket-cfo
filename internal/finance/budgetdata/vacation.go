package budgetdata

import (
	"fmt"
	"sort"
	"time"
)

func (v Vacation) LastDay() string {
	if v.Until != nil {
		return *v.Until
	}
	return v.From
}

func (v Vacation) Days() (first, last time.Time, err error) {
	first, err = time.Parse("2006-01-02", v.From)
	if err != nil {
		return first, last, fmt.Errorf("vacation from: invalid date %q", v.From)
	}
	last, err = time.Parse("2006-01-02", v.LastDay())
	if err != nil {
		return first, last, fmt.Errorf("vacation until: invalid date %q", v.LastDay())
	}
	return first, last, nil
}

func (v Vacation) ReasonText() string {
	if v.Reason == nil {
		return ""
	}
	return *v.Reason
}

func validateVacations(vacations []Vacation) error {
	sorted := make([]Vacation, len(vacations))
	copy(sorted, vacations)
	for _, v := range sorted {
		first, last, err := v.Days()
		if err != nil {
			return err
		}
		if last.Before(first) {
			return fmt.Errorf("vacation from %s has its until %s before it", v.From, v.LastDay())
		}
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].From < sorted[j].From })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].From <= sorted[i-1].LastDay() {
			return fmt.Errorf("vacation from %s overlaps the one from %s until %s", sorted[i].From, sorted[i-1].From, sorted[i-1].LastDay())
		}
	}
	return nil
}
