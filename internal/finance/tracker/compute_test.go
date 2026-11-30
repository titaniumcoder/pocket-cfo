package tracker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFillMonthNav(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	var f Figures
	f.fillMonthNav(now, start, yearMonth{})

	if f.Mode != "month" || f.Year != 2026 || f.MonthNum != 3 {
		t.Errorf("mode/year/month = %q/%d/%d", f.Mode, f.Year, f.MonthNum)
	}
	if f.PrevURL != "/2026/2" || f.NextURL != "/2026/4" {
		t.Errorf("prev/next = %q/%q", f.PrevURL, f.NextURL)
	}
	if f.MonthViewURL != "/2026/3" || f.YearViewURL != "/2026" {
		t.Errorf("view urls = %q/%q", f.MonthViewURL, f.YearViewURL)
	}
	if want := "/refresh?return=%2F2026%2F3&year=2026&month=3"; f.RefreshURL != want {
		t.Errorf("refresh url = %q, want %q", f.RefreshURL, want)
	}
	if len(f.Months) != 12 || f.Months[0].Name != "January" {
		t.Errorf("months not filled: %+v", f.Months)
	}
	if len(f.Years) != 5 {
		t.Errorf("years = %v", f.Years)
	}
}

func TestFillYearNav(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)

	// Current year: switching to month view lands on the current month.
	var cur Figures
	cur.fillYearNav(now, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), yearMonth{})
	if cur.Mode != "year" || cur.PrevURL != "/2025" || cur.NextURL != "/2027" {
		t.Errorf("year nav = %q %q %q", cur.Mode, cur.PrevURL, cur.NextURL)
	}
	if cur.MonthViewURL != "/2026/6" {
		t.Errorf("current-year month-view url = %q, want /2026/6", cur.MonthViewURL)
	}
	var min Figures
	min.fillYearNav(now, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), yearMonth{})
	if !min.PrevDisabled || min.PrevURL != "" || min.NextDisabled {
		t.Errorf("min-year arrows = prevDisabled:%v prev:%q nextDisabled:%v", min.PrevDisabled, min.PrevURL, min.NextDisabled)
	}
	var max Figures
	max.fillYearNav(now, time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC), yearMonth{})
	if !max.NextDisabled || max.NextURL != "" || max.PrevDisabled {
		t.Errorf("max-year arrows = nextDisabled:%v next:%q prevDisabled:%v", max.NextDisabled, max.NextURL, max.PrevDisabled)
	}

	// Other year: month view lands on January.
	var other Figures
	other.fillYearNav(now, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), yearMonth{})
	if other.MonthViewURL != "/2025/1" {
		t.Errorf("other-year month-view url = %q, want /2025/1", other.MonthViewURL)
	}
}

// fullTracker builds a Tracker whose Toggl + Holidays sources are backed by a
// fake returning one billable project, one named project, and one holiday.
func fullTracker() *Tracker {
	trk, _ := fullTrackerWithBackend()
	return trk
}

// fullTrackerWithBackend is fullTracker plus a handle on the fake backend, for
// tests that need to make Toggl start failing partway through (b.failDetailed
// is read per request, so it can be flipped after the tracker is built).
func fullTrackerWithBackend() (*Tracker, *fakeBackend) {
	row := `[{"project_id":1,"hourly_rate_in_cents":7500,"billable_amount_in_cents":150000,"currency":"EUR","time_entries":[{"seconds":7200,"start":"2026-03-02T09:00:00+00:00"}]}]`
	b := &fakeBackend{
		detailed: func(page int) (string, string, string) { return row, "", "" },
		projects: `[{"id":1,"name":"Alpha"}]`,
		holidays: `[{"startDate":"2026-03-19","endDate":"2026-03-19","name":[{"language":"DE","text":"Josephstag"}]}]`,
	}
	client := b.transport()
	return &Tracker{
		Toggl:        &Toggl{WorkspaceID: "ws", HTTP: client},
		Holidays:     &Holidays{HTTP: client},
		HoursPerDay:  8,
		Loc:          time.UTC,
		VacationDays: 25,
		RateCents:    7500,
		RateCurrency: "EUR",
		Personal:     testLegislation(0.1892, 0.1378, 2112, 0.10),
	}, b
}

func TestComputeMonthHappyPath(t *testing.T) {
	trk := fullTracker()
	// A past month so "today" never falls inside, keeping the result deterministic.
	f := trk.ComputeMonth(context.Background(), 2026, time.March)

	if f.TrackedErr != "" {
		t.Fatalf("TrackedErr = %q", f.TrackedErr)
	}
	if len(f.Tracked) != 1 || f.Tracked[0].Project != "Alpha" {
		t.Errorf("tracked rows = %+v", f.Tracked)
	}
	if f.Tracked[0].AmountCents != 150000 {
		t.Errorf("amount = %d, want 150000", f.Tracked[0].AmountCents)
	}
	if f.Currency != "€" {
		t.Errorf("currency = %q, want €", f.Currency)
	}
	if f.TotalErr != "" {
		t.Errorf("TotalErr = %q", f.TotalErr)
	}
	if f.Personal.Err != "" {
		t.Errorf("Personal.Err = %q", f.Personal.Err)
	}
	if len(f.Holidays) != 1 || !strings.Contains(f.Holidays[0].Name, "Josephstag") {
		t.Errorf("holidays = %+v", f.Holidays)
	}
	if f.Mode != "month" {
		t.Errorf("Mode = %q, want month", f.Mode)
	}
}

// TestExpectedHiddenForElapsedPeriods covers both directions of the
// ShowExpected gate: a month that has fully elapsed has no work still to
// come, so the Expected section is dropped entirely rather than rendered
// as zeroes with an em-dash range; a future month still shows it.
func TestExpectedHiddenForElapsedPeriods(t *testing.T) {
	trk := fullTracker()
	now := time.Now()

	past := trk.ComputeMonth(context.Background(), now.Year()-1, time.March)
	if past.ShowExpected {
		t.Error("ShowExpected = true for a month a year in the past, want false")
	}
	future := trk.ComputeMonth(context.Background(), now.Year()+1, time.March)
	if !future.ShowExpected {
		t.Error("ShowExpected = false for a month a year ahead, want true")
	}

	rec := httptest.NewRecorder()
	RenderPage(rec, past)
	if strings.Contains(rec.Body.String(), ">Expected<") {
		t.Error("elapsed month still renders the Expected section")
	}

	rec2 := httptest.NewRecorder()
	RenderPage(rec2, future)
	if !strings.Contains(rec2.Body.String(), ">Expected<") {
		t.Error("future month should still render the Expected section")
	}
}

func TestComputeYearShowsFutureVacation(t *testing.T) {
	trk := fullTracker()
	f := trk.ComputeYear(context.Background(), 2027)
	if f.Mode != "year" {
		t.Errorf("Mode = %q, want year", f.Mode)
	}
	if !f.ShowVacation || f.VacationRemaining != 25 || f.VacationHoursDeducted != "200" {
		t.Errorf("vacation not shown: show=%v remaining=%d hours=%q", f.ShowVacation, f.VacationRemaining, f.VacationHoursDeducted)
	}
	if f.ExpectedNetCents >= f.ExpectedCents {
		t.Errorf("expected total should deduct vacation: gross=%d net=%d", f.ExpectedCents, f.ExpectedNetCents)
	}
}

func TestComputeYearHidesVacationWhenNoneRemaining(t *testing.T) {
	trk := fullTracker()
	f := trk.ComputeYear(context.Background(), 2026)
	if f.ShowVacation {
		t.Errorf("ShowVacation = true, want false when no vacation remains")
	}
}

// TestComputeYearIncomeUsesMonthlyBreakdowns: the year's cascade is twelve
// month-local breakdowns, not one annual smoothing — income is what each
// month's own invoices brought in.
func TestComputeYearIncomeUsesMonthlyBreakdowns(t *testing.T) {
	p := params()
	trk := fullTracker()
	trk.Personal = p
	// The estimate pass reads the worked months through Toggl; this test pins
	// the invoice rule alone, so it feeds Toggl an empty year.
	empty := &fakeBackend{projects: `[]`, holidays: `[]`}
	trk.Toggl = &Toggl{WorkspaceID: "ws", HTTP: empty.transport()}
	trk.Holidays = &Holidays{HTTP: empty.transport()}
	trk.Invoiced = ComputeInvoiced([]InvoicedFact{
		{Number: "0001", IssueDate: date(2025, 5, 2), DueDate: date(2025, 6, 2), TotalCents: 100000},
		{Number: "0002", IssueDate: date(2025, 6, 2), DueDate: date(2025, 7, 2), TotalCents: 300000},
		{Number: "0003", IssueDate: date(2025, 7, 2), DueDate: date(2025, 8, 2), TotalCents: 1000000},
	})

	f := trk.ComputeYear(context.Background(), 2025)
	want := p.breakdownMonths([]float64{0, 0, 0, 0, 0, 1000, 3000, 10000, 0, 0, 0, 0}, nil, yearMonth{2025, time.January})
	if f.FundingPersonal.Err != "" {
		t.Fatalf("FundingPersonal.Err = %q", f.FundingPersonal.Err)
	}
	if f.FundingPersonal.CompanyIncomeCents != want.CompanyIncomeCents {
		t.Errorf("company = %d, want %d", f.FundingPersonal.CompanyIncomeCents, want.CompanyIncomeCents)
	}
	if f.FundingPersonal.GrossSalaryCents != want.GrossSalaryCents {
		t.Errorf("gross = %d, want %d", f.FundingPersonal.GrossSalaryCents, want.GrossSalaryCents)
	}
	if f.FundingPersonal.NetIncomeCents != want.NetIncomeCents {
		t.Errorf("net = %d, want %d", f.FundingPersonal.NetIncomeCents, want.NetIncomeCents)
	}
	smoothed := p.breakdown(14000, 0, 12, p.rulesFor(testMonth), SalaryDecision{Mode: SalaryFull})
	if f.FundingPersonal.NetIncomeCents == smoothed.NetIncomeCents {
		t.Error("year personal income still looks like annual smoothing")
	}
}

func TestComputeTrackedErrorDegrades(t *testing.T) {
	// Detailed fails, but the page must still render (errors inline, no crash).
	b := &fakeBackend{failDetailed: 500, projects: `[]`}
	client := b.transport()
	trk := &Tracker{
		Toggl:       &Toggl{WorkspaceID: "ws", HTTP: client},
		Holidays:    &Holidays{HTTP: client},
		HoursPerDay: 8,
		Loc:         time.UTC,
	}
	f := trk.ComputeMonth(context.Background(), 2026, time.March)
	if f.TrackedErr == "" {
		t.Error("expected TrackedErr to be set")
	}
	if f.TotalErr == "" {
		t.Error("expected TotalErr to degrade to unavailable")
	}
}

func TestRenderPage(t *testing.T) {
	trk := fullTracker()
	f := trk.ComputeMonth(context.Background(), 2026, time.March)
	rec := httptest.NewRecorder()
	RenderPage(rec, f)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("content-type = %q", ct)
	}
	body := rec.Body.String()
	// The full page — chrome, nav, and the ledger data — renders in one shot,
	// no separate loading step.
	for _, want := range []string{"Pocket CFO", "Alpha", "Tracked", "Personal income (Bulgaria)", "Josephstag"} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
	if strings.Contains(body, ">Total<") {
		t.Error("standalone Total section should not render")
	}
	if !strings.Contains(body, "<html") {
		t.Error("page should be a full HTML document")
	}
}

func TestRenderPageDisablesBoundaryYearArrows(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	var f Figures
	f.Month = "2028"
	f.Currency = "€"
	f.fillYearNav(now, time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC), yearMonth{})

	rec := httptest.NewRecorder()
	RenderPage(rec, f)
	body := rec.Body.String()
	if !strings.Contains(body, `class="arrow disabled" aria-disabled="true" aria-label="Next"`) {
		t.Error("next arrow should render disabled at the max year")
	}
	if strings.Contains(body, `href="/2029"`) {
		t.Error("next arrow should not link beyond the max year")
	}
}

func TestRenderPageHidesEmptyTrackedAndTotalWhenNoVacation(t *testing.T) {
	f := Figures{
		LastUpdated:   "—",
		Mode:          "year",
		Currency:      "€",
		ShowExpected:  true,
		ExpectedRange: "01.01. - 31.12.27",
		ExpectedHours: "1600",
		ExpectedRate:  "75",
		ExpectedCents: 12000000,
		TotalHours:    "1600:00",
		TotalRate:     "75",
		TotalCents:    12000000,
		Personal:      PersonalView{},
	}
	rec := httptest.NewRecorder()
	RenderPage(rec, f)

	body := rec.Body.String()
	if strings.Contains(body, ">Tracked<") {
		t.Error("empty tracked section should not render")
	}
	if strings.Contains(body, "Expected total") {
		t.Error("the Income row already carries the expected total")
	}
	if strings.Contains(body, ">Total<") {
		t.Error("standalone Total section should not render")
	}
	if !strings.Contains(body, "Personal income (Bulgaria)") {
		t.Error("personal income section should still render")
	}
}

// TestRenderPageInvoicedRowsLiveInTheBudgetPanel pins both the placement
// and the privacy gate. Placement: an invoice is money, not work, so it
// renders in the Rolling budget panel and never in the Income panel.
// Privacy: the PDF link only appears when the HTTP layer filled in a URL
// (a session with invoicing rights — see cmd/pocketcfo's fillInvoiceLinks);
// otherwise the bare number still shows, which a finance-only viewer is
// entitled to.
func TestRenderPageInvoicedRowsLiveInTheBudgetPanel(t *testing.T) {
	base := Figures{
		LastUpdated: "—",
		Mode:        "month",
		Currency:    "€",
		Personal:    PersonalView{},
	}

	plain := base
	plain.Invoiced = []InvoicedRow{{Number: "0001", AmountCents: 500000}}
	rec := httptest.NewRecorder()
	RenderPage(rec, plain)
	body := rec.Body.String()

	if !strings.Contains(body, "0001") {
		t.Fatalf("invoice number missing from the page: %s", body)
	}
	budgetAt := strings.Index(body, `class="panel budget-panel"`)
	if budgetAt < 0 {
		t.Fatal("missing the rolling-budget panel")
	}
	if strings.Index(body, "0001") < budgetAt {
		t.Error("invoice rendered before the rolling-budget panel — it must not appear in the Income panel")
	}
	if strings.Contains(body, "<a href=") && strings.Contains(body, ">0001</a>") {
		t.Error("no URL was set, so the number must render as plain text, not a link")
	}
	if strings.Contains(body, "500000") {
		t.Error("AmountCents should render formatted, not as a raw integer")
	}

	linked := base
	linked.Invoiced = []InvoicedRow{{Number: "0001", AmountCents: 500000, URL: "/invoicing/invoices/0001.pdf"}}
	rec2 := httptest.NewRecorder()
	RenderPage(rec2, linked)
	if !strings.Contains(rec2.Body.String(), `<a href="/invoicing/invoices/0001.pdf">0001</a>`) {
		t.Errorf("expected a link to the invoice PDF, got: %s", rec2.Body.String())
	}
}

func TestRenderPageHasNoExpectedTotalRowEvenWithVacation(t *testing.T) {
	f := Figures{
		LastUpdated:           "—",
		Mode:                  "year",
		Currency:              "€",
		ShowExpected:          true,
		ExpectedRange:         "01.01. - 31.12.27",
		ExpectedHours:         "1800",
		ExpectedRate:          "75",
		ExpectedCents:         13500000,
		ShowVacation:          true,
		VacationHoursDeducted: "200",
		VacationCentsDeducted: 1500000,
		ExpectedNetHours:      "1600",
		ExpectedNetCents:      12000000,
		TotalHours:            "1600:00",
		TotalRate:             "75",
		TotalCents:            12000000,
		Personal:              PersonalView{},
	}
	rec := httptest.NewRecorder()
	RenderPage(rec, f)

	body := rec.Body.String()
	if strings.Contains(body, "Expected total") {
		t.Error("the Income row already carries the expected total")
	}
	if strings.Contains(body, ">Total<") {
		t.Error("standalone Total section should not render")
	}
	if !strings.Contains(body, "Personal income (Bulgaria)") {
		t.Error("personal income section should still render")
	}
}

func TestRenderLogin(t *testing.T) {
	rec := httptest.NewRecorder()
	RenderLogin(rec, "", true)
	if !strings.Contains(rec.Body.String(), "Continue with GitHub") {
		t.Error("login page should contain Continue with GitHub")
	}
	if !strings.Contains(rec.Body.String(), `href="/auth/login"`) {
		t.Error("GitHub login link should point at the registered /auth/login route")
	}
	if !strings.Contains(rec.Body.String(), `href="/auth/email"`) {
		t.Error("login page should offer the email route when showEmailLogin is true")
	}
	// The GitHub option is a quiet bordered box with the mark, not a
	// primary-coloured call to action; the email option is a plain link.
	if !strings.Contains(rec.Body.String(), `class="button-outline"`) {
		t.Error("GitHub option should render as the outlined button, not the primary one")
	}
	if !strings.Contains(rec.Body.String(), `class="gh-mark"`) {
		t.Error("GitHub option should carry the GitHub mark")
	}
	if strings.Contains(rec.Body.String(), `<a class="button" href="/auth/email"`) {
		t.Error("email option should be a link, not a primary button")
	}
	if strings.Contains(rec.Body.String(), "class=\"error\"") {
		t.Error("login without message should not show error")
	}

	rec2 := httptest.NewRecorder()
	RenderLogin(rec2, "Wrong password.", true)
	if !strings.Contains(rec2.Body.String(), "Wrong password.") {
		t.Error("login with message should show it")
	}

	rec3 := httptest.NewRecorder()
	RenderLogin(rec3, "", false)
	if strings.Contains(rec3.Body.String(), `href="/auth/email"`) {
		t.Error("login page should not offer the email route when showEmailLogin is false")
	}
}

// TestAnInvoicedMonthStrikesOutInTheIncomePanel pins the division of labour
// between the panels. The Income panel records work by billing state: July's
// invoiced hours strike out under Invoiced and leave the Income total — the
// money side of them is the invoice, in the Rolling budget panel, in the
// month after it was due.
func TestAnInvoicedMonthStrikesOutInTheIncomePanel(t *testing.T) {
	rows := `[{"project_id":1,"hourly_rate_in_cents":7500,"billable_amount_in_cents":150000,"currency":"EUR","time_entries":[{"seconds":7200,"start":"2026-07-10T09:00:00+00:00"}]}]`
	b := &fakeBackend{
		detailed: func(page int) (string, string, string) { return rows, "", "" },
		projects: `[{"id":1,"name":"Alpha","client_id":1}]`,
	}
	client := b.transport()
	trk := &Tracker{
		Toggl:        &Toggl{WorkspaceID: "ws", HTTP: client},
		Holidays:     &Holidays{HTTP: client},
		HoursPerDay:  8,
		Loc:          time.UTC,
		RateCents:    7500,
		RateCurrency: "EUR",
		Personal:     testLegislation(0.1892, 0.1378, 2112, 0.10),
	}

	beforeInvoice := trk.ComputeMonth(context.Background(), 2026, time.July)
	if len(beforeInvoice.Tracked) != 1 || beforeInvoice.Tracked[0].AmountCents != 150000 {
		t.Fatalf("before invoicing: Tracked = %+v, want one row of 150000", beforeInvoice.Tracked)
	}
	if len(beforeInvoice.Covered) != 0 {
		t.Errorf("before invoicing: Covered = %+v, want none", beforeInvoice.Covered)
	}

	trk.Invoiced = ComputeInvoiced([]InvoicedFact{
		{Number: "0001", ClientID: 1, IssueDate: date(2026, 7, 31), DueDate: date(2026, 7, 19), TotalCents: 500000},
	})

	// The covered hours strike out under Invoiced and leave the Income
	// total: the invoice is where they are money now.
	july := trk.ComputeMonth(context.Background(), 2026, time.July)
	if len(july.Covered) != 1 || july.Covered[0].AmountCents != 150000 {
		t.Fatalf("July Covered = %+v, want one struck row of 150000", july.Covered)
	}
	if len(july.Tracked) != 0 {
		t.Errorf("July Tracked = %+v, want none — the invoice reaches the whole month", july.Tracked)
	}
	if july.TotalCents != 0 {
		t.Errorf("July Income total = %d, want 0 — the invoiced hours leave the total", july.TotalCents)
	}
	if len(july.Invoiced) != 0 {
		t.Errorf("July Invoiced = %+v, want none (not usable until August)", july.Invoiced)
	}

	// ...and in the month the money actually arrives, where the invoice is
	// listed and IS the company income.
	august := trk.ComputeMonth(context.Background(), 2026, time.August)
	if len(august.Invoiced) != 1 || august.Invoiced[0].AmountCents != 500000 {
		t.Fatalf("August Invoiced = %+v, want one row of 500000", august.Invoiced)
	}
	if august.Invoiced[0].Number != "0001" {
		t.Errorf("August Invoiced[0].Number = %q, want 0001", august.Invoiced[0].Number)
	}
	withoutInvoice := *trk
	withoutInvoice.Invoiced = Tracker{}.Invoiced
	if want := withoutInvoice.ComputeMonth(context.Background(), 2026, time.August).TotalCents; august.TotalCents != want {
		t.Errorf("August Income total = %d, want %d — the invoice must not inflate the hours-based total", august.TotalCents, want)
	}
	if august.FundingPersonal.CompanyIncomeCents != 500000 {
		t.Errorf("August funding company income = %d, want exactly the 500000 invoiced", august.FundingPersonal.CompanyIncomeCents)
	}
}

// TestAMidMonthFrontierSplitsTheTrackedRowInTwo: tracking_until September 10
// puts the invoice's coverage inside the tracked month, so the row splits —
// the covered half strikes out under Invoiced, the rest stays under Tracked,
// and the Income total keeps only what no invoice reaches.
func TestAMidMonthFrontierSplitsTheTrackedRowInTwo(t *testing.T) {
	rows := `[{"project_id":1,"hourly_rate_in_cents":7500,"billable_amount_in_cents":300000,"currency":"EUR","time_entries":[{"seconds":7200,"start":"2026-09-05T09:00:00+00:00"},{"seconds":7200,"start":"2026-09-20T09:00:00+00:00"}]}]`
	b := &fakeBackend{
		detailed: func(page int) (string, string, string) { return rows, "", "" },
		projects: `[{"id":1,"name":"Alpha","client_id":1}]`,
	}
	client := b.transport()
	trk := &Tracker{
		Toggl:        &Toggl{WorkspaceID: "ws", HTTP: client},
		Holidays:     &Holidays{HTTP: client},
		HoursPerDay:  8,
		Loc:          time.UTC,
		RateCents:    7500,
		RateCurrency: "EUR",
		Personal:     testLegislation(0.1892, 0.1378, 2112, 0.10),
	}
	trk.Invoiced = ComputeInvoiced([]InvoicedFact{
		{Number: "0001", ClientID: 1, IssueDate: date(2026, 10, 2), DueDate: date(2026, 10, 16), TotalCents: 500000, TrackingUntil: date(2026, 9, 10)},
	})

	f := trk.ComputeMonth(context.Background(), 2026, time.September)
	if len(f.Covered) != 1 || f.Covered[0].AmountCents != 150000 {
		t.Fatalf("Covered = %+v, want one struck row of 150000", f.Covered)
	}
	if f.Covered[0].Note != "until 10.09." {
		t.Errorf("Covered note = %q, want until 10.09.", f.Covered[0].Note)
	}
	if len(f.Tracked) != 1 || f.Tracked[0].AmountCents != 150000 {
		t.Fatalf("Tracked = %+v, want one row of 150000", f.Tracked)
	}
	if f.Tracked[0].Note != "from 11.09." {
		t.Errorf("Tracked note = %q, want from 11.09.", f.Tracked[0].Note)
	}
	if f.TotalCents != 150000 {
		t.Errorf("Income total = %d, want 150000 — the covered half leaves with the invoice", f.TotalCents)
	}
}

func TestEvictMonthAndYear(t *testing.T) {
	trk := fullTracker()
	// A month compute now fetches (and caches) the whole year.
	at, stale := yearStatus(trk.Toggl, 2026)
	if !at.IsZero() {
		t.Fatal("2026 should not be cached before any compute")
	}
	trk.ComputeMonth(context.Background(), 2026, time.March)
	if at, stale = yearStatus(trk.Toggl, 2026); at.IsZero() || stale {
		t.Fatalf("after a month compute: %v/%v, want cached and fresh", at, stale)
	}
	// Evicting any month in the year invalidates the shared yearly cache.
	// The entry survives as a stale fallback (see Toggl.EvictRange) — what
	// matters is that the next read refetches.
	trk.EvictMonth(2026, time.March)
	if _, stale = yearStatus(trk.Toggl, 2026); !stale {
		t.Error("EvictMonth should mark the 2026 cache stale")
	}

	trk.ComputeYear(context.Background(), 2026)
	if at, stale = yearStatus(trk.Toggl, 2026); at.IsZero() || stale {
		t.Fatalf("after a year compute: %v/%v, want cached and fresh", at, stale)
	}
	trk.EvictYear(2026)
	if _, stale = yearStatus(trk.Toggl, 2026); !stale {
		t.Error("EvictYear should mark the 2026 cache stale")
	}
}

// TestComputeServesStaleTogglRatherThanBlanking is the user-visible half of the
// stale mechanism: when Toggl stops answering, the page must still show the
// tracked hours it last knew about, and must say so. Reporting TrackedErr
// instead — the old behaviour — turned every transient timeout into an empty
// Income panel.
func TestComputeServesStaleTogglRatherThanBlanking(t *testing.T) {
	trk, backend := fullTrackerWithBackend()

	fresh := trk.ComputeMonth(context.Background(), 2026, time.March)
	if fresh.TogglStaleNote != "" {
		t.Fatalf("a healthy fetch must not be flagged stale: %q", fresh.TogglStaleNote)
	}
	if len(fresh.Tracked) != 1 {
		t.Fatalf("tracked rows = %+v, want 1", fresh.Tracked)
	}

	// Reload, then Toggl starts failing.
	trk.EvictMonth(2026, time.March)
	backend.failDetailed = http.StatusInternalServerError

	stale := trk.ComputeMonth(context.Background(), 2026, time.March)
	if stale.TrackedErr != "" {
		t.Errorf("TrackedErr = %q, want empty (the previous figures are still usable)", stale.TrackedErr)
	}
	if len(stale.Tracked) != len(fresh.Tracked) || stale.TotalCents != fresh.TotalCents {
		t.Errorf("stale render = %d rows / %d cents, want the previous %d / %d",
			len(stale.Tracked), stale.TotalCents, len(fresh.Tracked), fresh.TotalCents)
	}
	if stale.TogglStaleNote == "" {
		t.Error("serving stale figures without saying so is the failure mode this guards against")
	}
	if !strings.Contains(stale.TogglStaleNote, stale.LastUpdated) {
		t.Errorf("stale note %q should name when the data was fetched (%q)", stale.TogglStaleNote, stale.LastUpdated)
	}
}

func focusTrackerWithBackend(expires time.Time) (*Tracker, *fakeBackend) {
	b := &fakeBackend{
		focus: &fakeFocus{
			entries:      onePage(entry("2026-03-02", 7200, 1)),
			projects:     `[{"id":1,"name":"Alpha"}]`,
			projectRates: map[int]string{1: `[{"id":1,"hourly_rate":7500,"currency":"EUR","start_date":"2026-01-01"}]`},
		},
		holidays: `[]`,
	}
	client := b.transport()
	return &Tracker{
		Toggl:        NewFocus(FocusConfig{Key: "toggl_sk", OrganizationID: "10", WorkspaceID: "20", KeyExpiresAt: expires}, client),
		Holidays:     &Holidays{HTTP: client},
		HoursPerDay:  8,
		Loc:          time.UTC,
		RateCents:    7500,
		RateCurrency: "EUR",
		Personal:     testLegislation(0.1892, 0.1378, 2112, 0.10),
	}, b
}

func TestComputeShowsTheKeyNoteEvenWhileServingStaleHours(t *testing.T) {
	trk, b := focusTrackerWithBackend(time.Time{})
	f := trk.ComputeMonth(context.Background(), 2026, time.March)
	if f.TrackedErr != "" || len(f.Tracked) != 1 || f.Tracked[0].AmountCents != 15000 {
		t.Fatalf("healthy render: TrackedErr=%q Tracked=%+v", f.TrackedErr, f.Tracked)
	}
	if f.TogglKeyNote != "" {
		t.Fatalf("healthy render carries a key note: %q", f.TogglKeyNote)
	}

	b.focus.failEntries = http.StatusUnauthorized
	trk.EvictMonth(2026, time.March)
	f = trk.ComputeMonth(context.Background(), 2026, time.March)

	if len(f.Tracked) != 1 {
		t.Errorf("stale hours vanished after the 401: %+v", f.Tracked)
	}
	if f.TogglStaleNote == "" {
		t.Error("no stale note while serving cached hours")
	}
	if !strings.Contains(f.TogglKeyNote, "HTTP 401") || !strings.Contains(f.TogglKeyNote, "TOGGL2_API_KEY") || !f.TogglKeyExpired {
		t.Errorf("key note = %q (expired=%v), want the 401 warning", f.TogglKeyNote, f.TogglKeyExpired)
	}
}

func TestComputeWarnsBeforeTheKeyExpires(t *testing.T) {
	trk, _ := focusTrackerWithBackend(time.Now().UTC().AddDate(0, 0, 3))
	f := trk.ComputeMonth(context.Background(), 2026, time.March)
	if !strings.Contains(f.TogglKeyNote, "expires in 3 days") || f.TogglKeyExpired {
		t.Errorf("key note = %q (expired=%v), want a 3-day warning", f.TogglKeyNote, f.TogglKeyExpired)
	}
}

func TestRenderPageShowsTheKeyNote(t *testing.T) {
	rec := httptest.NewRecorder()
	RenderPage(rec, Figures{Month: "March 2026", TogglKeyNote: "The Toggl API key expired on 01 Sep 2026", TogglKeyExpired: true, TogglPending: true})
	body := rec.Body.String()
	if !strings.Contains(body, `class="stale-note key-note expired">The Toggl API key expired on 01 Sep 2026<`) {
		t.Errorf("the key note is missing or not marked expired:\n%s", body)
	}
	if !strings.Contains(body, "Fetching tracked hours") {
		t.Error("the key note replaced the pending note instead of sitting above it")
	}
}

func TestTrackModeWithoutARejectionShowsNoKeyNote(t *testing.T) {
	f := fullTracker().ComputeMonth(context.Background(), 2026, time.March)
	if f.TogglKeyNote != "" || f.TogglKeyExpired {
		t.Errorf("key note = %q on a healthy Track tracker", f.TogglKeyNote)
	}
}
