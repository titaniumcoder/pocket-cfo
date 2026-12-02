package timesheet

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type Hours int

func HoursOf(decimal float64) Hours { return Hours(math.Round(decimal * 100)) }

func (h Hours) String() string {
	sign := ""
	if h < 0 {
		sign, h = "-", -h
	}
	return fmt.Sprintf("%s%d.%02d", sign, h/100, h%100)
}

type Entry struct {
	Date        string `json:"date,omitempty"`
	Description string `json:"description,omitempty"`
	Hours       Hours  `json:"hours"`
}

type Facts struct {
	ClientName      string   `json:"client_name,omitempty"`
	RecipientNumber int      `json:"recipient_number,omitempty"`
	PeriodFrom      string   `json:"period_from,omitempty"`
	PeriodTo        string   `json:"period_to,omitempty"`
	Entries         []Entry  `json:"entries,omitempty"`
	StatedTotal     *Hours   `json:"stated_total,omitempty"`
	Doubts          []string `json:"doubts,omitempty"`
}

func (f Facts) EntriesTotal() Hours {
	var sum Hours
	for _, e := range f.Entries {
		sum += e.Hours
	}
	return sum
}

func (f Facts) Total() Hours {
	if f.StatedTotal != nil {
		return *f.StatedTotal
	}
	return f.EntriesTotal()
}

type Client struct {
	Number    int
	LegalName string
}

const FirstReadPrompt = `You read timesheets: a client's own hour sheet as a PDF, a spreadsheet, or a photo or scan of a paper sheet. You extract what it says so that an invoice for those hours can be prepared.

Answer with ONLY a JSON object — no prose, no code fences:
{"client_name":"<the client as the sheet names it>","recipient_number":<number from the client list, or null>,"period_from":"YYYY-MM-DD or empty","period_to":"YYYY-MM-DD or empty","entries":[{"date":"YYYY-MM-DD or empty","description":"<task as written, or empty>","hours":<decimal hours>}],"total_hours":<the total the sheet itself states, or null>,"doubts":["<anything you could not read with certainty>"]}

Rules:
- recipient_number is the number of the client in the list you are given, only when the sheet clearly names that client. Otherwise null — a wrong match is worse than none.
- hours are decimal hours: 7:30 is 7.5, 45 min is 0.75. One entry per line of the sheet, in sheet order. Never invent lines.
- total_hours is the total printed on the sheet, not your own sum. null when the sheet prints none.
- period is the period the sheet covers, as it states it, or from its first to its last entry.
- Spreadsheet dates may appear as serial numbers: they count days since 1899-12-30.
- Every digit you are not sure of — handwriting, a smudge, a crossed-out value — goes into doubts, naming the line. The person checks every figure, so an honest doubt beats a confident guess.`

type firstRead struct {
	ClientName      string `json:"client_name"`
	RecipientNumber *int   `json:"recipient_number"`
	PeriodFrom      string `json:"period_from"`
	PeriodTo        string `json:"period_to"`
	Entries         []struct {
		Date        string  `json:"date"`
		Description string  `json:"description"`
		Hours       float64 `json:"hours"`
	} `json:"entries"`
	TotalHours *float64 `json:"total_hours"`
	Doubts     []string `json:"doubts"`
}

func ClientList(clients []Client) string {
	var b strings.Builder
	for _, c := range clients {
		fmt.Fprintf(&b, "%d — %s\n", c.Number, c.LegalName)
	}
	return b.String()
}

func DecodeFirstRead(answer string, clients []Client) (Facts, error) {
	var read firstRead
	if err := json.Unmarshal([]byte(jsonObjectIn(answer)), &read); err != nil {
		return Facts{}, fmt.Errorf("the answer does not parse as a timesheet: %v", err)
	}
	f := Facts{ClientName: strings.TrimSpace(read.ClientName)}
	for _, d := range read.Doubts {
		if d = strings.TrimSpace(d); d != "" {
			f.Doubts = append(f.Doubts, d)
		}
	}
	f.RecipientNumber = knownClient(read.RecipientNumber, clients, &f)
	f.PeriodFrom = isoDateOrDoubt(read.PeriodFrom, "the period's start", &f)
	f.PeriodTo = isoDateOrDoubt(read.PeriodTo, "the period's end", &f)
	for i, e := range read.Entries {
		if e.Hours <= 0 {
			f.Doubts = append(f.Doubts, fmt.Sprintf("line %d has %v hours and was left out", i+1, e.Hours))
			continue
		}
		f.Entries = append(f.Entries, Entry{
			Date:        isoDateOrDoubt(e.Date, fmt.Sprintf("line %d's date", i+1), &f),
			Description: strings.TrimSpace(e.Description),
			Hours:       HoursOf(e.Hours),
		})
	}
	if read.TotalHours != nil {
		stated := HoursOf(*read.TotalHours)
		f.StatedTotal = &stated
	}
	if len(f.Entries) == 0 && f.StatedTotal == nil {
		return f, fmt.Errorf("the model found no hours on the sheet")
	}
	f.Doubts = append(f.Doubts, totalMismatch(f)...)
	return f, nil
}

func knownClient(number *int, clients []Client, f *Facts) int {
	if number == nil {
		if f.ClientName != "" {
			f.Doubts = append(f.Doubts, fmt.Sprintf("the sheet names %q, which matches none of the clients", f.ClientName))
		}
		return 0
	}
	for _, c := range clients {
		if c.Number == *number {
			return c.Number
		}
	}
	f.Doubts = append(f.Doubts, fmt.Sprintf("client number %d does not exist", *number))
	return 0
}

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func isoDateOrDoubt(value, what string, f *Facts) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if _, err := time.Parse("2006-01-02", value); err != nil || !isoDate.MatchString(value) {
		f.Doubts = append(f.Doubts, fmt.Sprintf("%s %q is not a date", what, value))
		return ""
	}
	return value
}

func totalMismatch(f Facts) []string {
	if f.StatedTotal == nil || len(f.Entries) == 0 || *f.StatedTotal == f.EntriesTotal() {
		return nil
	}
	return []string{fmt.Sprintf("the sheet states %s h in total, but its lines add up to %s h", *f.StatedTotal, f.EntriesTotal())}
}

var jsonFence = regexp.MustCompile("(?s)```[a-z]*\\n(.*?)```")

func jsonObjectIn(answer string) string {
	trimmed := strings.TrimSpace(answer)
	if m := jsonFence.FindStringSubmatch(trimmed); m != nil {
		trimmed = strings.TrimSpace(m[1])
	}
	start, end := strings.Index(trimmed, "{"), strings.LastIndex(trimmed, "}")
	if start < 0 || end <= start {
		return trimmed
	}
	return trimmed[start : end+1]
}
