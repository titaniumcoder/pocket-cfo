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

type Facts struct {
	ClientName      string   `json:"client_name,omitempty"`
	RecipientNumber int      `json:"recipient_number,omitempty"`
	Proposed        bool     `json:"proposed,omitempty"`
	PeriodFrom      string   `json:"period_from,omitempty"`
	PeriodTo        string   `json:"period_to,omitempty"`
	TotalHours      Hours    `json:"total_hours"`
	Doubts          []string `json:"doubts,omitempty"`
}

func (f Facts) Total() Hours { return f.TotalHours }

type Client struct {
	Number         int
	LegalName      string
	NotInvoiceable string
}

const FirstReadPrompt = `You read timesheets: a client's own hour sheet as a PDF, a spreadsheet, or a photo or scan of a paper sheet. Only three things matter: which client it is for, the period it covers, and its total hours — that total is what gets invoiced.

Answer with ONLY a JSON object — no prose, no code fences:
{"client_name":"<the client as the sheet names it>","recipient_number":<number from the client list, or null>,"closest_recipient_number":<number from the client list>,"period_from":"YYYY-MM-DD or empty","period_to":"YYYY-MM-DD or empty","total_hours":<decimal hours>,"doubts":["<anything about these three you could not read with certainty>"]}

Rules:
- The contractor named after the client list is the one who logged the hours and sends the invoice. Their name on the sheet (as user, member, report owner or signatory) is never the client. When the sheet names no other company or client, client_name is empty.
- recipient_number is the number of the client in the list you are given, only when the sheet clearly names that client. Otherwise null — a wrong match is worse than none.
- closest_recipient_number is the client in the list that best fits the sheet when recipient_number is null: by any name, project, address or language on it, however faint. It is a proposal the person confirms or changes, so give one whenever the list is not empty.
- total_hours is the total printed on the sheet, in decimal hours: 7:30 is 7.5. When the sheet prints no total, add up its lines and say so in doubts.
- period is the period the sheet covers, as it states it, or from its first to its last day.
- Spreadsheet dates may appear as serial numbers: they count days since 1899-12-30.
- A digit you are not sure of — handwriting, a smudge, a crossed-out value — goes into doubts. The person checks the figure, so an honest doubt beats a confident guess.`

type firstRead struct {
	ClientName      string   `json:"client_name"`
	RecipientNumber *int     `json:"recipient_number"`
	Closest         *int     `json:"closest_recipient_number"`
	PeriodFrom      string   `json:"period_from"`
	PeriodTo        string   `json:"period_to"`
	TotalHours      *float64 `json:"total_hours"`
	Doubts          []string `json:"doubts"`
}

func ClientList(clients []Client) string {
	var b strings.Builder
	for _, c := range clients {
		if c.NotInvoiceable != "" {
			fmt.Fprintf(&b, "%d — %s (cannot be invoiced, never propose it: %s)\n", c.Number, c.LegalName, c.NotInvoiceable)
			continue
		}
		fmt.Fprintf(&b, "%d — %s\n", c.Number, c.LegalName)
	}
	return b.String()
}

func DecodeFirstRead(answer string, clients []Client, contractor ...string) (Facts, error) {
	var read firstRead
	if err := json.Unmarshal([]byte(jsonObjectIn(answer)), &read); err != nil {
		return Facts{}, fmt.Errorf("the answer does not parse as a timesheet: %v", err)
	}
	f := Facts{ClientName: strings.TrimSpace(read.ClientName)}
	if isContractor(f.ClientName, contractor) {
		f.ClientName, read.RecipientNumber = "", nil
	}
	for _, d := range read.Doubts {
		if d = strings.TrimSpace(d); d != "" {
			f.Doubts = append(f.Doubts, d)
		}
	}
	f.RecipientNumber = knownClient(read.RecipientNumber, clients, &f)
	if f.RecipientNumber == 0 {
		proposeClosest(read.Closest, clients, &f)
	}
	f.PeriodFrom = isoDateOrDoubt(read.PeriodFrom, "the period's start", &f)
	f.PeriodTo = isoDateOrDoubt(read.PeriodTo, "the period's end", &f)
	if read.TotalHours == nil || HoursOf(*read.TotalHours) <= 0 {
		return f, fmt.Errorf("the model found no total hours on the sheet")
	}
	f.TotalHours = HoursOf(*read.TotalHours)
	return f, nil
}

const ClosestMatchMarker = "is only the closest match"

func proposeClosest(number *int, clients []Client, f *Facts) {
	for _, c := range clients {
		if number == nil || c.Number != *number || c.NotInvoiceable != "" {
			continue
		}
		f.RecipientNumber, f.Proposed = c.Number, true
		named := "names no client"
		if f.ClientName != "" {
			named = fmt.Sprintf("names %q, which matches none of the clients", f.ClientName)
		}
		f.Doubts = append(f.Doubts, fmt.Sprintf("The sheet %s; %s %s. Check the client, and choose another on this page if it is wrong.", named, c.LegalName, ClosestMatchMarker))
		return
	}
	if f.ClientName != "" {
		f.Doubts = append(f.Doubts, fmt.Sprintf("the sheet names %q, which matches none of the clients", f.ClientName))
	}
}

func knownClient(number *int, clients []Client, f *Facts) int {
	if number == nil {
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

func ContractorLine(names []string) string {
	return "The contractor, who logged these hours and sends the invoice, and is never the client: " + strings.Join(names, ", ")
}

func isContractor(name string, contractor []string) bool {
	for _, c := range contractor {
		if c = strings.TrimSpace(c); c != "" && strings.EqualFold(c, name) {
			return true
		}
	}
	return false
}
