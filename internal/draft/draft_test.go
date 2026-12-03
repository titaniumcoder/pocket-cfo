package draft

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/validate"
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

func repoInputs(t *testing.T, recipientNumber int, today time.Time) Inputs {
	t.Helper()
	invoices, err := stats.LoadInvoices(filepath.Join("..", "..", "data", "invoices"))
	if err != nil {
		t.Fatal(err)
	}
	recipients, err := stats.LoadRecipients(filepath.Join("..", "..", "data", "recipients"))
	if err != nil {
		t.Fatal(err)
	}
	in := Inputs{Invoices: invoices, Today: today}
	readJSON(t, filepath.Join("..", "..", "data", "issuer.json"), &in.Issuer)
	var cat notes.NotesJson
	readJSON(t, filepath.Join("..", "..", "catalog", "notes.json"), &cat)
	in.Catalog = &cat
	for _, r := range recipients {
		if r.Number == recipientNumber {
			in.Recipient = r
		}
	}
	return in
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func TestADraftContinuesTheClientsLastInvoice(t *testing.T) {
	today := time.Date(2026, 12, 2, 15, 30, 0, 0, time.UTC)
	in := repoInputs(t, 2, today)
	got, err := FromLastInvoice(in)
	if err != nil {
		t.Fatal(err)
	}
	last, _ := LatestFor(in.Invoices, 2)

	if got.Number != "INV-0000000003" {
		t.Errorf("number = %s, want the next gapless one INV-0000000003", got.Number)
	}
	if got.Status != invoice.InvoiceJsonStatusDraft {
		t.Errorf("status = %s, want draft", got.Status)
	}
	if d := got.IssueDate.Format("2006-01-02"); d != "2026-12-02" {
		t.Errorf("issue_date = %s, want today", d)
	}
	if d := got.DueDate.Format("2006-01-02"); d != "2027-01-01" {
		t.Errorf("due_date = %s, want today plus the recipient's 30 payment days", d)
	}
	if got.Title != last.Title || len(got.Lines) != len(last.Lines) || *got.Lines[0].UnitPrice != *last.Lines[0].UnitPrice {
		t.Error("the title and lines must carry over from the client's last invoice")
	}
	if got.Recipient.BillingEmail == nil || *got.Recipient.BillingEmail != "rechnungen@musterfirma.example" {
		t.Error("the recipient snapshot must be refreshed from recipients/, not copied from the old invoice")
	}
	if string(got.Tax.Regime) != "eu_b2b_reverse_charge" {
		t.Errorf("tax.regime = %s, want the resolved eu_b2b_reverse_charge", got.Tax.Regime)
	}
}

func TestADraftDoesNotChangeTheInvoiceItStartedFrom(t *testing.T) {
	in := repoInputs(t, 2, time.Now())
	last, _ := LatestFor(in.Invoices, 2)
	before := last.Number
	got, err := FromLastInvoice(in)
	if err != nil {
		t.Fatal(err)
	}
	q := 1
	got.Lines[0].Quantity = &q
	if last.Number != before || *last.Lines[0].Quantity == 1 {
		t.Error("editing the draft reached back into the issued invoice it was copied from")
	}
}

func TestAClientWithoutInvoicesGetsNoDraft(t *testing.T) {
	in := repoInputs(t, 2, time.Now())
	in.Recipient.Number = 99
	if _, err := FromLastInvoice(in); !errors.Is(err, ErrNoHistory) {
		t.Errorf("err = %v, want ErrNoHistory", err)
	}
}

func TestNextNumberFollowsTheHighestNotTheCount(t *testing.T) {
	invs := []*invoice.InvoiceJson{{Number: "INV-0000000007"}, {Number: "INV-0000000002"}, {Number: "garbage"}}
	if got := NextNumber(invs); got != "INV-0000000008" {
		t.Errorf("NextNumber = %s, want INV-0000000008", got)
	}
	if got := NextNumber(nil); got != "INV-0000000001" {
		t.Errorf("NextNumber(nil) = %s, want INV-0000000001", got)
	}
}

func TestTheLatestInvoiceIsByIssueDate(t *testing.T) {
	invs := []*invoice.InvoiceJson{
		{Number: "INV-0000000003", IssueDate: date(t, "2026-03-01"), Recipient: invoice.RecipientSnapshot{Number: 1}},
		{Number: "INV-0000000004", IssueDate: date(t, "2026-01-01"), Recipient: invoice.RecipientSnapshot{Number: 1}},
		{Number: "INV-0000000005", IssueDate: date(t, "2026-05-01"), Recipient: invoice.RecipientSnapshot{Number: 2}},
	}
	got, ok := LatestFor(invs, 1)
	if !ok || got.Number != "INV-0000000003" {
		t.Errorf("LatestFor = %v, want INV-0000000003", got)
	}
}

func TestAMarshalledDraftReadsLikeAHandWrittenInvoiceAndValidates(t *testing.T) {
	in := repoInputs(t, 1, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	got, err := FromLastInvoice(in)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "{\n  \"schema_version\": 1,\n  \"number\": \"INV-0000000003\",\n  \"status\": \"draft\",") {
		t.Errorf("draft does not open like the hand-written invoices:\n%s", raw[:120])
	}
	if strings.Contains(string(raw), `\u0026`) {
		t.Error("the draft escapes & as \\u0026, which no hand-written invoice does")
	}
	if err := schemas.Validate(schemas.Invoice, raw); err != nil {
		t.Errorf("schema: %v", err)
	}
	var back invoice.InvoiceJson
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if err := validate.Invoice(validate.Doc{Base: back.Number, Inv: &back}, in.Catalog); err != nil {
		t.Errorf("§4.3 rules: %v", err)
	}
}

func date(t *testing.T, s string) (d types.SerializableDate) {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	d.Time = parsed
	return d
}

func TestTheNextNumberCanComeFromTheRepoFileNames(t *testing.T) {
	got := NextNumberAfter([]string{"INV-0000000001.json", "INV-0000000004.json", "README.md"})
	if got != "INV-0000000005" {
		t.Errorf("NextNumberAfter = %s, want INV-0000000005", got)
	}
}

func TestADuplicateCopiesTheChosenInvoiceWithoutItsDoubtsOrItsTimesheet(t *testing.T) {
	in := repoInputs(t, 2, time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	source := *in.Invoices[0]
	source.Recipient.Number = 2
	source.Title = "an older one"
	source.Doubts = []string{"was it 7 h?"}
	source.Timesheet = &invoice.Timesheet{Bucket: "b", Key: "mail/1", Name: "november.pdf"}
	got, err := FromInvoice(&source, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "an older one" || got.Doubts != nil || got.Status != invoice.InvoiceJsonStatusDraft || got.IssueDate.Format(time.DateOnly) != "2026-12-03" {
		t.Errorf("duplicate = %q, doubts %v, %s, issued %s", got.Title, got.Doubts, got.Status, got.IssueDate.Format(time.DateOnly))
	}
	if got.Timesheet != nil {
		t.Error("the duplicate points at the source's timesheet")
	}
	if len(source.Doubts) != 1 {
		t.Error("duplicating changed the source")
	}
}

func TestAClientsFirstInvoiceBillsTheHoursAtNoRateUnderItsOwnTax(t *testing.T) {
	in := repoInputs(t, 2, time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	got, err := FirstFor(in, 9425)
	if err != nil {
		t.Fatal(err)
	}
	l := got.Lines[0]
	if len(got.Lines) != 1 || *l.Quantity != 9425 || *l.UnitPrice != 0 || *l.Unit != "hrs" || *l.Description.De != "Dienstleistungen" || got.Language != "de" {
		t.Errorf("first invoice %+v, line %+v", got, l)
	}
	if got.Number != "INV-0000000003" || got.Status != invoice.InvoiceJsonStatusDraft || got.DueDate.Sub(got.IssueDate.Time) != time.Duration(in.Recipient.PaymentTermsDays)*24*time.Hour {
		t.Errorf("number %s, status %s, issued %s due %s", got.Number, got.Status, got.IssueDate.Format(time.DateOnly), got.DueDate.Format(time.DateOnly))
	}
	raw, err := Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if err := schemas.Validate(schemas.Invoice, raw); err != nil {
		t.Errorf("schema: %v", err)
	}
	var back invoice.InvoiceJson
	json.Unmarshal(raw, &back)
	if err := validate.BeforeTranslation(validate.Doc{Base: back.Number, Inv: &back}, in.Catalog); err != nil {
		t.Errorf("§4.3 rules: %v", err)
	}
}

func TestHoursBilledCountsEveryLineOfAnInvoiceThatNamesNoUnits(t *testing.T) {
	two, three, hrs, pcs := 200, 300, "hrs", "pcs"
	plain := &invoice.InvoiceJson{Lines: []invoice.Line{{Quantity: &two}, {Quantity: &three}}}
	mixed := &invoice.InvoiceJson{Lines: []invoice.Line{{Quantity: &two, Unit: &hrs}, {Quantity: &three, Unit: &pcs}}}
	if HoursBilled(plain) != 500 || HoursBilled(mixed) != 200 {
		t.Errorf("plain %d, mixed %d", HoursBilled(plain), HoursBilled(mixed))
	}
}

func TestABulgarianClientIsChargedVATAndTheInvoicePrintsNoNote(t *testing.T) {
	in := repoInputs(t, 2, time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	in.Recipient.Address.CountryCode = "BG"
	in.Catalog.Regimes = notes.NotesJsonRegimes{}
	got, err := FirstFor(in, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Tax.Regime != invoice.TaxRegimeDomesticStandard || !got.Tax.Note.IsEmpty() || *got.Lines[0].VatRate != 20 {
		t.Errorf("tax %+v, vat %d", got.Tax, *got.Lines[0].VatRate)
	}
	raw, _ := Marshal(got)
	if err := schemas.Validate(schemas.Invoice, raw); err != nil {
		t.Errorf("schema: %v", err)
	}
	var back invoice.InvoiceJson
	json.Unmarshal(raw, &back)
	if err := validate.BeforeTranslation(validate.Doc{Base: back.Number, Inv: &back}, in.Catalog); err != nil {
		t.Errorf("rules: %v", err)
	}
	back.Tax.Note.Set(invoice.InvoiceJsonLanguageDe, "Reverse Charge")
	if err := validate.BeforeTranslation(validate.Doc{Base: back.Number, Inv: &back}, in.Catalog); err == nil {
		t.Error("a domestic invoice with a reverse-charge note passed")
	}
}

func TestADraftInALanguageTheCatalogLacksTakesTheNoteFromTheClientsLastInvoice(t *testing.T) {
	in := repoInputs(t, 2, time.Now())
	last, _ := LatestFor(in.Invoices, 2)
	source, err := deepCopy(last)
	if err != nil {
		t.Fatal(err)
	}
	source.Language = invoice.InvoiceJsonLanguageFr
	for i := range source.Lines {
		source.Lines[i].Description.Set(invoice.InvoiceJsonLanguageFr, "Prestations")
	}
	source.Tax.Note.Set(invoice.InvoiceJsonLanguageFr, "Autoliquidation par le preneur.")

	got, err := FromInvoice(source, in)
	if err != nil {
		t.Fatal(err)
	}
	if fr, _ := got.Tax.Note.Get(invoice.InvoiceJsonLanguageFr); fr != "Autoliquidation par le preneur." {
		t.Errorf("fr note = %q, want the wording of the client's last invoice", fr)
	}
	if de, _ := got.Tax.Note.Get(invoice.InvoiceJsonLanguageDe); !strings.Contains(de, "Reverse Charge") {
		t.Errorf("de note = %q, want the catalog's wording to stay", de)
	}
	if err := invoice.ValidatePrimaryLanguage(got); err != nil {
		t.Errorf("the draft must pass the check before committing: %v", err)
	}
}

func TestADraftWhoseNoteLacksItsLanguageIsRefusedBeforeItIsCommitted(t *testing.T) {
	in := repoInputs(t, 2, time.Now())
	got, err := FromLastInvoice(in)
	if err != nil {
		t.Fatal(err)
	}
	got.Language = invoice.InvoiceJsonLanguageFr
	for i := range got.Lines {
		got.Lines[i].Description.Set(invoice.InvoiceJsonLanguageFr, "Prestations")
	}
	got.Tax.Note.Fr = nil
	err = invoice.ValidatePrimaryLanguage(got)
	if err == nil || !strings.Contains(err.Error(), `tax note: missing "fr" text`) {
		t.Errorf("err = %v, want the missing French note named", err)
	}
}
