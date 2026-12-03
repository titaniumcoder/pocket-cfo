package invoice

import (
	"errors"
	"fmt"
	"time"
)

// CoverageEnd is the last day an invoice's coverage of Toggl trackings
// reaches, up to and including it. A written-down tracking_until names it
// exactly. Without one, the invoice bills the month before it was issued —
// it is written after the work month ended — unless it is issued on that
// month's last day, when it bills the month it is issued in.
func CoverageEnd(issueDate, trackingUntil time.Time) time.Time {
	if !trackingUntil.IsZero() {
		return trackingUntil
	}
	issue := issueDate.In(time.UTC)
	monthEnd := time.Date(issue.Year(), issue.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)
	if issue.Day() == monthEnd.Day() {
		return monthEnd
	}
	return time.Date(issue.Year(), issue.Month(), 0, 0, 0, 0, 0, time.UTC)
}

func (ls LocalizedString) Get(lang InvoiceJsonLanguage) (string, bool) {
	var p *string
	switch lang {
	case InvoiceJsonLanguageDe:
		p = ls.De
	case InvoiceJsonLanguageEn:
		p = ls.En
	case InvoiceJsonLanguageFr:
		p = ls.Fr
	case InvoiceJsonLanguageBg:
		p = ls.Bg
	}
	if p == nil {
		return "", false
	}
	return *p, true
}

func (ls *LocalizedString) Set(lang InvoiceJsonLanguage, text string) {
	switch lang {
	case InvoiceJsonLanguageDe:
		ls.De = &text
	case InvoiceJsonLanguageEn:
		ls.En = &text
	case InvoiceJsonLanguageFr:
		ls.Fr = &text
	case InvoiceJsonLanguageBg:
		ls.Bg = &text
	}
}

func TaxRegimes() []TaxRegime {
	out := make([]TaxRegime, 0, len(enumValues_TaxRegime))
	for _, v := range enumValues_TaxRegime {
		out = append(out, TaxRegime(v.(string)))
	}
	return out
}

func (ls LocalizedString) IsEmpty() bool {
	return ls.De == nil && ls.En == nil && ls.Fr == nil && ls.Bg == nil
}

func (ls LocalizedString) RenderedTexts(lang InvoiceJsonLanguage) []string {
	primary, _ := ls.Get(lang)
	if lang == InvoiceJsonLanguageBg {
		if primary == "" {
			return nil
		}
		return []string{primary}
	}
	secondary, _ := ls.Get(InvoiceJsonLanguageBg)

	var out []string
	for _, s := range []string{primary, secondary} {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func ValidateLocalization(inv *InvoiceJson) error {
	var problems []error
	for i, line := range inv.Lines {
		if _, _, err := line.Description.Require(inv.Language); err != nil {
			problems = append(problems, fmt.Errorf("line %d description: %w", i+1, err))
		}
	}
	for i, d := range inv.Discounts {
		if _, _, err := d.Label.Require(inv.Language); err != nil {
			problems = append(problems, fmt.Errorf("discount %d label: %w", i+1, err))
		}
	}
	if !inv.Tax.Note.IsEmpty() {
		if _, _, err := inv.Tax.Note.Require(inv.Language); err != nil {
			problems = append(problems, fmt.Errorf("tax note: %w", err))
		}
	}
	return errors.Join(problems...)
}

func ValidatePrimaryLanguage(inv *InvoiceJson) error {
	var problems []error
	for i, line := range inv.Lines {
		if _, ok := line.Description.Get(inv.Language); !ok {
			problems = append(problems, fmt.Errorf("line %d description: missing %q text", i+1, inv.Language))
		}
	}
	for i, d := range inv.Discounts {
		if _, ok := d.Label.Get(inv.Language); !ok {
			problems = append(problems, fmt.Errorf("discount %d label: missing %q text", i+1, inv.Language))
		}
	}
	if _, ok := inv.Tax.Note.Get(inv.Language); !ok && !inv.Tax.Note.IsEmpty() {
		problems = append(problems, fmt.Errorf("tax note: missing %q text; the note catalog's %s entry needs it", inv.Language, inv.Tax.Regime))
	}
	return errors.Join(problems...)
}

func (ls LocalizedString) Require(lang InvoiceJsonLanguage) (primary, secondary string, err error) {
	primary, ok := ls.Get(lang)
	if !ok {
		return "", "", fmt.Errorf("missing %q text", lang)
	}
	if lang == InvoiceJsonLanguageBg {
		return primary, "", nil
	}
	secondary, ok = ls.Get(InvoiceJsonLanguageBg)
	if !ok {
		return "", "", fmt.Errorf("missing required \"bg\" translation")
	}
	return primary, secondary, nil
}
