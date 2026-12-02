package stats

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/recipient"
)

func mustDate(s string) types.SerializableDate {
	var d types.SerializableDate
	if err := d.UnmarshalJSON([]byte(`"` + s + `"`)); err != nil {
		panic(err)
	}
	return d
}

func writeFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadInvoicesIncludesDrafts(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "issued.json", `{
		"schema_version": 1, "number": "INV-0000000001", "status": "issued", "type": "invoice",
		"title": "t", "issue_date": "2026-01-01", "due_date": "2026-01-08", "currency": "EUR", "language": "de",
		"issuer": {"legal_name":"x","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"tax_id":"1","vat_id":"BG1","bank":{"name":"b","iban":"i","bic":"b"},"default_currency":"EUR"},
		"recipient": {"number":1,"legal_name":"r","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"is_business":true,"language":"de","payment_terms_days":30,"email":"e@x.com"},
		"lines": [{"description":{"de":"d","bg":"d"},"unit_price":1000,"vat_rate":0}],
		"tax": {"regime":"domestic_standard","citations":[],"note":{"de":"n","bg":"n"}}
	}`)
	writeFixture(t, dir, "draft.json", `{
		"schema_version": 1, "number": "INV-0000000002", "status": "draft", "type": "invoice",
		"title": "t", "issue_date": "2026-01-01", "due_date": "2026-01-08", "currency": "EUR", "language": "de",
		"issuer": {"legal_name":"x","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"tax_id":"1","vat_id":"BG1","bank":{"name":"b","iban":"i","bic":"b"},"default_currency":"EUR"},
		"recipient": {"number":1,"legal_name":"r","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"is_business":true,"language":"de","payment_terms_days":30,"email":"e@x.com"},
		"lines": [{"description":{"de":"d","bg":"d"},"unit_price":1000,"vat_rate":0}],
		"tax": {"regime":"domestic_standard","citations":[],"note":{"de":"n","bg":"n"}}
	}`)
	// A file still carrying the retired `paid`/`annulment` keys must keep
	// parsing: encoding/json ignores what the struct no longer has, which is
	// what lets a data checkout migrate on its own schedule.
	writeFixture(t, dir, "legacy-keys.json", `{
		"schema_version": 1, "number": "INV-0000000003", "status": "issued", "type": "invoice",
		"title": "t", "issue_date": "2026-01-01", "due_date": "2026-01-08", "currency": "EUR", "language": "de",
		"issuer": {"legal_name":"x","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"tax_id":"1","vat_id":"BG1","bank":{"name":"b","iban":"i","bic":"b"},"default_currency":"EUR"},
		"recipient": {"number":1,"legal_name":"r","address":{"line1":"a","postal_code":"1","city":"c","country_code":"BG"},"is_business":true,"language":"de","payment_terms_days":30,"email":"e@x.com"},
		"lines": [{"description":{"de":"d","bg":"d"},"unit_price":1000,"vat_rate":0}],
		"tax": {"regime":"domestic_standard","citations":[],"note":{"de":"n","bg":"n"}},
		"paid": "2026-01-05", "annulment": {"date":"2026-01-02","reason_de":"r","reason_bg":"r"}
	}`)

	got, err := LoadInvoices(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len(got) = %d, want 3 — nothing is filtered out any more", len(got))
	}
	numbers := map[string]bool{}
	for _, inv := range got {
		numbers[inv.Number] = true
	}
	for _, want := range []string{"INV-0000000001", "INV-0000000002", "INV-0000000003"} {
		if !numbers[want] {
			t.Errorf("got %v, want %s included", numbers, want)
		}
	}
}

func strp(v string) *string { return &v }

func line(unitPrice int) invoice.Line {
	return invoice.Line{
		Description: invoice.LocalizedString{De: strp("d"), Bg: strp("d")},
		UnitPrice:   &unitPrice,
		VatRate:     new(int),
	}
}

func TestAggregate(t *testing.T) {
	recipients := []recipient.RecipientJson{
		{Number: 1, LegalName: "Alice Ltd", Email: "alice@example.com", Address: recipient.Address{
			Line1: "Street 1", PostalCode: "1000", City: "Sofia", CountryCode: "BG",
		}},
		{Number: 2, LegalName: "Bob GmbH", Email: "bob@example.com", Address: recipient.Address{
			Line1: "Street 2", PostalCode: "2000", City: "Graz", CountryCode: "AT",
		}},
	}

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	// Payment lives in paid-invoices.json now, so it reaches Aggregate as a
	// map rather than as a field on the invoice.
	paid := map[string]types.SerializableDate{"INV-A1": mustDate("2025-03-01")}
	invoices := []*invoice.InvoiceJson{
		{
			Number: "INV-A1", Title: "A1", Status: invoice.InvoiceJsonStatusIssued,
			IssueDate: mustDate("2025-02-01"), DueDate: mustDate("2025-02-08"),
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(100000)}, // 1000.00
		},
		{
			Number: "INV-A2", Title: "A2", Status: invoice.InvoiceJsonStatusIssued,
			IssueDate: mustDate("2026-05-01"), DueDate: mustDate("2026-05-08"), // before now → overdue
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(50000)}, // 500.00, unpaid
		},
		{
			Number: "INV-A3", Title: "A3", Status: invoice.InvoiceJsonStatusIssued,
			IssueDate: mustDate("2026-06-01"), DueDate: mustDate("2026-07-01"), // after now → issued (open)
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(20000)}, // 200.00, unpaid
		},
		{
			Number: "INV-A4", Title: "A4", Status: invoice.InvoiceJsonStatusDraft,
			IssueDate: mustDate("2026-06-10"), DueDate: mustDate("2026-06-20"),
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(30000)}, // 300.00 — must not count toward any ledger total
		},
		// Bob (recipient 2) has no invoices at all — must not appear in recipientRows.
	}

	states := map[string]string{}

	years, recipientRows, invoiceRows, err := Aggregate(invoices, recipients, paid, nil, now)
	if err != nil {
		t.Fatal(err)
	}

	if want := []int{2026, 2025}; !equalInts(years, want) {
		t.Errorf("years = %v, want %v", years, want)
	}
	if len(recipientRows) != 1 {
		t.Fatalf("len(recipientRows) = %d, want 1 (Bob has no invoices)", len(recipientRows))
	}
	alice := recipientRows[0]
	if alice.LegalName != "Alice Ltd" {
		t.Fatalf("recipientRows[0] = %+v, want Alice Ltd", alice)
	}
	if alice.TotalInFrame != 170000 {
		t.Errorf("TotalInFrame (all years) = %d, want 170000 (draft's 30000 excluded)", alice.TotalInFrame)
	}
	if alice.Outstanding != 70000 {
		t.Errorf("Outstanding = %d, want 70000 (A2 + A3, draft excluded)", alice.Outstanding)
	}
	if len(invoiceRows) != 4 {
		t.Fatalf("len(invoiceRows) = %d, want 4 (draft included in the list)", len(invoiceRows))
	}
	byNumber := map[string]InvoiceRow{}
	for _, row := range invoiceRows {
		states[row.Number] = row.State
		byNumber[row.Number] = row
	}
	// A mid-month issue bills the month before it; a written-down
	// tracking_until names the day exactly.
	if got := byNumber["INV-A1"].TracksUntil; got != "31.01.2025" {
		t.Errorf("INV-A1 TracksUntil = %q, want 31.01.2025 (issued February 1)", got)
	}
	if got := byNumber["INV-A3"].TracksUntil; got != "31.05.2026" {
		t.Errorf("INV-A3 TracksUntil = %q, want 31.05.2026 (issued June 1)", got)
	}
	wantStates := map[string]string{"INV-A1": "paid", "INV-A2": "overdue", "INV-A3": "issued", "INV-A4": "draft"}
	for number, want := range wantStates {
		if got := states[number]; got != want {
			t.Errorf("state[%s] = %q, want %q", number, got, want)
		}
	}

	year2025 := 2025
	_, recipientRows2025, invoiceRows2025, err := Aggregate(invoices, recipients, paid, &year2025, now)
	if err != nil {
		t.Fatal(err)
	}
	if recipientRows2025[0].TotalInFrame != 100000 {
		t.Errorf("TotalInFrame (2025) = %d, want 100000", recipientRows2025[0].TotalInFrame)
	}
	if recipientRows2025[0].Outstanding != 70000 {
		t.Errorf("Outstanding must stay 70000 regardless of year filter, got %d", recipientRows2025[0].Outstanding)
	}
	if len(invoiceRows2025) != 1 || invoiceRows2025[0].Number != "INV-A1" {
		t.Errorf("invoiceRows(2025) = %+v, want just INV-A1", invoiceRows2025)
	}
}

// TestAggregate_DraftOnlyRecipientShownWithZeroedLedger pins the actual
// business rule: a recipient is shown when they have activity in the
// selected year, and a draft counts as activity even though it isn't money
// yet. Only the ledger totals (TotalInFrame, Outstanding) stay restricted to
// issued invoices — a recipient whose only invoice ever is a draft must
// still appear, just with a zeroed row.
func TestAggregateDraftOnlyRecipientShownWithZeroedLedger(t *testing.T) {
	recipients := []recipient.RecipientJson{
		{Number: 1, LegalName: "Carol Inc", Email: "carol@example.com", Address: recipient.Address{
			Line1: "Street 3", PostalCode: "3000", City: "Plovdiv", CountryCode: "BG",
		}},
	}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	invoices := []*invoice.InvoiceJson{
		{
			Number: "INV-C1", Title: "C1", Status: invoice.InvoiceJsonStatusDraft,
			IssueDate: mustDate("2026-06-10"), DueDate: mustDate("2026-06-20"),
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Carol Inc"},
			Lines:     []invoice.Line{line(30000)},
		},
	}

	_, recipientRows, _, err := Aggregate(invoices, recipients, nil, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(recipientRows) != 1 {
		t.Fatalf("len(recipientRows) = %d, want 1 (a draft is activity, Carol must be shown)", len(recipientRows))
	}
	carol := recipientRows[0]
	if carol.TotalInFrame != 0 {
		t.Errorf("TotalInFrame = %d, want 0 (draft isn't a receivable)", carol.TotalInFrame)
	}
	if carol.Outstanding != 0 {
		t.Errorf("Outstanding = %d, want 0 (draft isn't a receivable)", carol.Outstanding)
	}

	// Filtering to a year with no activity at all excludes her again.
	otherYear := 2025
	_, recipientRows2025, _, err := Aggregate(invoices, recipients, nil, &otherYear, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(recipientRows2025) != 0 {
		t.Errorf("recipientRows(2025) = %+v, want empty (no activity in 2025)", recipientRows2025)
	}
}

func TestAggregateRecipientWithNoInvoicesAtAllNotShown(t *testing.T) {
	recipients := []recipient.RecipientJson{
		{Number: 1, LegalName: "Dave LLC", Email: "dave@example.com", Address: recipient.Address{
			Line1: "Street 4", PostalCode: "4000", City: "Burgas", CountryCode: "BG",
		}},
	}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	_, recipientRows, _, err := Aggregate(nil, recipients, nil, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(recipientRows) != 0 {
		t.Errorf("recipientRows = %+v, want empty (no invoices at all, ever)", recipientRows)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAggregateSkipsADraftThatDoesNotCompute(t *testing.T) {
	recipients := []recipient.RecipientJson{
		{Number: 1, LegalName: "Alice Ltd", Email: "alice@example.com", Address: recipient.Address{
			Line1: "Street 1", PostalCode: "1000", City: "Sofia", CountryCode: "BG",
		}},
	}
	oversized := 999999999
	invoices := []*invoice.InvoiceJson{
		{
			Number: "INV-A1", Title: "A1", Status: invoice.InvoiceJsonStatusIssued,
			IssueDate: mustDate("2026-02-01"), DueDate: mustDate("2026-02-08"),
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(100000)},
		},
		{
			Number: "INV-A2", Title: "work in progress", Status: invoice.InvoiceJsonStatusDraft,
			IssueDate: mustDate("2026-06-01"), DueDate: mustDate("2026-06-08"),
			Recipient: invoice.RecipientSnapshot{Number: 1, LegalName: "Alice Ltd"},
			Lines:     []invoice.Line{line(1000)},
			Discounts: []invoice.Discount{{Amount: &oversized}},
		},
	}

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	_, recipientRows, invoiceRows, err := Aggregate(invoices, recipients, nil, nil, now)
	if err != nil {
		t.Fatalf("a broken draft must not fail the whole aggregation: %v", err)
	}
	if len(invoiceRows) != 1 || invoiceRows[0].Number != "INV-A1" {
		t.Errorf("invoice rows = %+v, want only the issued invoice", invoiceRows)
	}
	if len(recipientRows) != 1 || recipientRows[0].TotalInFrame != 100000 {
		t.Errorf("recipient rows = %+v, want Alice with the issued total intact", recipientRows)
	}
}

func TestAggregateStillFailsOnABrokenIssuedInvoice(t *testing.T) {
	oversized := 999999999
	invoices := []*invoice.InvoiceJson{{
		Number: "INV-A1", Title: "A1", Status: invoice.InvoiceJsonStatusIssued,
		IssueDate: mustDate("2026-02-01"), DueDate: mustDate("2026-02-08"),
		Recipient: invoice.RecipientSnapshot{Number: 1},
		Lines:     []invoice.Line{line(1000)},
		Discounts: []invoice.Discount{{Amount: &oversized}},
	}}
	if _, _, _, err := Aggregate(invoices, nil, nil, nil, time.Now()); err == nil {
		t.Error("want an error for an issued invoice whose total does not compute")
	}
}

func TestOverdueTurnsOverAtTheIssuersMidnight(t *testing.T) {
	sofia := time.FixedZone("EEST", 3*60*60)
	invoices := []*invoice.InvoiceJson{{
		Number: "INV-A1", Title: "due today", Status: invoice.InvoiceJsonStatusIssued,
		IssueDate: mustDate("2026-06-01"), DueDate: mustDate("2026-06-15"),
		Recipient: invoice.RecipientSnapshot{Number: 1},
		Lines:     []invoice.Line{line(1000)},
	}}

	_, _, rows, err := Aggregate(invoices, nil, nil, nil, time.Date(2026, 6, 15, 0, 30, 0, 0, sofia))
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].State != "issued" {
		t.Errorf("state = %q at 00:30 on the due date, want issued", rows[0].State)
	}

	_, _, rows, err = Aggregate(invoices, nil, nil, nil, time.Date(2026, 6, 16, 0, 30, 0, 0, sofia))
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].State != "overdue" {
		t.Errorf("state = %q the day after the due date, want overdue", rows[0].State)
	}
}

func invFor(n int, recipientNumber int) *invoice.InvoiceJson {
	return &invoice.InvoiceJson{
		Number: fmt.Sprintf("INV-N%d", n), Title: fmt.Sprintf("N%d", n),
		Status:    invoice.InvoiceJsonStatusIssued,
		IssueDate: mustDate("2026-05-01"), DueDate: mustDate("2026-06-01"),
		Recipient: invoice.RecipientSnapshot{Number: recipientNumber, LegalName: fmt.Sprintf("R%d", n)},
		Lines:     []invoice.Line{line(10000)},
	}
}

// TestRecipientRowsSortCaseInsensitively: the invoicing page's recipient
// table is sorted by name the way a human reads it — "acme GmbH" belongs
// beside "Acme AG", not after every capital letter.
func TestRecipientRowsSortCaseInsensitively(t *testing.T) {
	recipients := []recipient.RecipientJson{
		{Number: 3, LegalName: "zeta AG"},
		{Number: 1, LegalName: "Acme AG"},
		{Number: 2, LegalName: "acme GmbH"},
		{Number: 4, LegalName: "Alpha GmbH"},
	}
	invoices := []*invoice.InvoiceJson{
		invFor(1, 1), invFor(2, 2), invFor(3, 3), invFor(4, 4),
	}
	_, rows, _, err := Aggregate(invoices, recipients, nil, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, r.LegalName)
	}
	want := []string{"Acme AG", "acme GmbH", "Alpha GmbH", "zeta AG"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

func TestRecipientRowsCarryTheBillingAddressOrFallBackToTheContact(t *testing.T) {
	billing := "ap@acme.example"
	recipients := []recipient.RecipientJson{
		{Number: 1, LegalName: "Acme AG", Email: "contact@acme.example", BillingEmail: &billing},
		{Number: 2, LegalName: "Beta AG", Email: "contact@beta.example"},
	}
	_, rows, _, err := Aggregate([]*invoice.InvoiceJson{invFor(1, 1), invFor(2, 2)}, recipients, nil, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range rows {
		got[r.Email] = r.BillingEmail
	}
	want := map[string]string{"contact@acme.example": billing, "contact@beta.example": "contact@beta.example"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("billing addresses = %v, want %v", got, want)
	}
}
