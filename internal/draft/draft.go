package draft

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/recipient"
	"github.com/titaniumcoder/pocket-cfo/internal/tax"
)

var ErrNoHistory = errors.New("this client has no invoice yet to start a draft from")

var numberPattern = regexp.MustCompile(`^INV-(\d{10})$`)

type Inputs struct {
	Invoices  []*invoice.InvoiceJson
	Issuer    issuer.IssuerJson
	Recipient recipient.RecipientJson
	Catalog   *notes.NotesJson
	Today     time.Time
}

func FromLastInvoice(in Inputs) (*invoice.InvoiceJson, error) {
	last, ok := LatestFor(in.Invoices, in.Recipient.Number)
	if !ok {
		return nil, ErrNoHistory
	}
	return FromInvoice(last, in)
}

func FromInvoice(source *invoice.InvoiceJson, in Inputs) (*invoice.InvoiceJson, error) {
	next, err := deepCopy(source)
	if err != nil {
		return nil, err
	}
	issuerSnapshot, err := snapshotOf[invoice.IssuerSnapshot](in.Issuer)
	if err != nil {
		return nil, fmt.Errorf("issuer: %w", err)
	}
	recipientSnapshot, err := snapshotOf[invoice.RecipientSnapshot](in.Recipient)
	if err != nil {
		return nil, fmt.Errorf("recipient %d: %w", in.Recipient.Number, err)
	}
	taxBlock, _, err := resolveTax(in.Issuer, in.Recipient, in.Catalog)
	if err != nil {
		return nil, err
	}
	if taxBlock.Regime == source.Tax.Regime {
		taxBlock.Note = withLanguagesMissingFrom(taxBlock.Note, source.Tax.Note)
	}

	issue := dayOf(in.Today)
	next.Number = NextNumber(in.Invoices)
	next.Status = invoice.InvoiceJsonStatusDraft
	next.IssueDate = types.SerializableDate{Time: issue}
	next.DueDate = types.SerializableDate{Time: issue.AddDate(0, 0, in.Recipient.PaymentTermsDays)}
	next.TrackingUntil = nil
	next.Doubts = nil
	next.Timesheet = nil
	next.Issuer = issuerSnapshot
	next.Recipient = recipientSnapshot
	next.Tax = taxBlock
	return next, nil
}

var servicesInLanguage = map[invoice.InvoiceJsonLanguage]string{
	invoice.InvoiceJsonLanguageDe: "Dienstleistungen",
	invoice.InvoiceJsonLanguageEn: "Services",
	invoice.InvoiceJsonLanguageFr: "Prestations de services",
	invoice.InvoiceJsonLanguageBg: "Услуги",
}

const hoursUnit = "hrs"

func FirstFor(in Inputs, hundredthsOfHours int) (*invoice.InvoiceJson, error) {
	issuerSnapshot, err := snapshotOf[invoice.IssuerSnapshot](in.Issuer)
	if err != nil {
		return nil, fmt.Errorf("issuer: %w", err)
	}
	recipientSnapshot, err := snapshotOf[invoice.RecipientSnapshot](in.Recipient)
	if err != nil {
		return nil, fmt.Errorf("recipient %d: %w", in.Recipient.Number, err)
	}
	taxBlock, vatRate, err := resolveTax(in.Issuer, in.Recipient, in.Catalog)
	if err != nil {
		return nil, err
	}
	language := invoice.InvoiceJsonLanguage(in.Recipient.Language)
	services, ok := servicesInLanguage[language]
	if !ok {
		return nil, fmt.Errorf("recipient %d writes in %q, which invoices do not support", in.Recipient.Number, in.Recipient.Language)
	}
	var description invoice.LocalizedString
	description.Set(language, services)
	quantity, price, unit := hundredthsOfHours, 0, hoursUnit
	issue := dayOf(in.Today)
	return &invoice.InvoiceJson{
		SchemaVersion: 1,
		Number:        NextNumber(in.Invoices),
		Status:        invoice.InvoiceJsonStatusDraft,
		Type:          "invoice",
		Title:         in.Recipient.LegalName,
		IssueDate:     types.SerializableDate{Time: issue},
		DueDate:       types.SerializableDate{Time: issue.AddDate(0, 0, in.Recipient.PaymentTermsDays)},
		Currency:      in.Issuer.DefaultCurrency,
		Language:      language,
		Issuer:        issuerSnapshot,
		Recipient:     recipientSnapshot,
		Lines:         []invoice.Line{{Description: description, Quantity: &quantity, Unit: &unit, UnitPrice: &price, VatRate: &vatRate}},
		Tax:           taxBlock,
	}, nil
}

func LatestFor(invoices []*invoice.InvoiceJson, recipientNumber int) (*invoice.InvoiceJson, bool) {
	var theirs []*invoice.InvoiceJson
	for _, inv := range invoices {
		if inv.Recipient.Number == recipientNumber {
			theirs = append(theirs, inv)
		}
	}
	if len(theirs) == 0 {
		return nil, false
	}
	sort.SliceStable(theirs, func(i, j int) bool {
		if !theirs[i].IssueDate.Equal(theirs[j].IssueDate.Time) {
			return theirs[i].IssueDate.Before(theirs[j].IssueDate.Time)
		}
		return theirs[i].Number < theirs[j].Number
	})
	return theirs[len(theirs)-1], true
}

func NextNumber(invoices []*invoice.InvoiceJson) string {
	numbers := make([]string, len(invoices))
	for i, inv := range invoices {
		numbers[i] = inv.Number
	}
	return NextNumberAfter(numbers)
}

func NextNumberAfter(numbers []string) string {
	highest := 0
	for _, number := range numbers {
		if m := numberPattern.FindStringSubmatch(strings.TrimSuffix(number, ".json")); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > highest {
				highest = n
			}
		}
	}
	return fmt.Sprintf("INV-%010d", highest+1)
}

func Invoiceable(iss issuer.IssuerJson, rec recipient.RecipientJson, cat *notes.NotesJson) error {
	_, _, err := resolveTax(iss, rec, cat)
	return err
}

func resolveTax(iss issuer.IssuerJson, rec recipient.RecipientJson, cat *notes.NotesJson) (invoice.Tax, int, error) {
	regime, err := tax.Resolve(tax.IssuerOfDocument(iss), tax.RecipientOfDocument(rec))
	if err != nil {
		return invoice.Tax{}, 0, fmt.Errorf("no tax regime applies to recipient %d: %w", rec.Number, err)
	}
	if !regime.Key.PrintsANote() {
		return invoice.Tax{Regime: invoice.TaxRegime(regime.Key), Citations: []string{}}, regime.VATRate, nil
	}
	if cat == nil {
		return invoice.Tax{}, 0, errors.New("the note catalog is missing, so the draft's tax note cannot be filled in")
	}
	entry, ok := cat.Regimes[string(regime.Key)]
	if !ok {
		return invoice.Tax{}, 0, fmt.Errorf("the note catalog has no entry for regime %q", regime.Key)
	}
	note, err := snapshotOf[invoice.LocalizedString](entry.Text)
	if err != nil {
		return invoice.Tax{}, 0, err
	}
	return invoice.Tax{
		Regime:    invoice.TaxRegime(regime.Key),
		Citations: append([]string(nil), entry.Citations...),
		Note:      note,
	}, regime.VATRate, nil
}

var noteLanguages = []invoice.InvoiceJsonLanguage{
	invoice.InvoiceJsonLanguageDe,
	invoice.InvoiceJsonLanguageEn,
	invoice.InvoiceJsonLanguageFr,
	invoice.InvoiceJsonLanguageBg,
}

func withLanguagesMissingFrom(note, earlier invoice.LocalizedString) invoice.LocalizedString {
	if note.IsEmpty() {
		return note
	}
	for _, lang := range noteLanguages {
		if _, ok := note.Get(lang); ok {
			continue
		}
		if text, ok := earlier.Get(lang); ok {
			note.Set(lang, text)
		}
	}
	return note
}

func snapshotOf[T any](from any) (T, error) {
	var to T
	raw, err := json.Marshal(from)
	if err != nil {
		return to, err
	}
	err = json.Unmarshal(raw, &to)
	return to, err
}

func deepCopy(inv *invoice.InvoiceJson) (*invoice.InvoiceJson, error) {
	c, err := snapshotOf[invoice.InvoiceJson](inv)
	return &c, err
}

func dayOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

var fieldOrder = []string{
	"schema_version", "number", "status", "type", "title",
	"issue_date", "due_date", "tracking_until", "currency", "language",
	"issuer", "recipient", "lines", "discounts", "tax",
}

func Marshal(inv *invoice.InvoiceJson) ([]byte, error) {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(inv); err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw.Bytes(), &fields); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString("{\n")
	first := true
	for _, key := range orderedKeys(fields) {
		if !first {
			out.WriteString(",\n")
		}
		first = false
		var value bytes.Buffer
		if err := json.Indent(&value, fields[key], "  ", "  "); err != nil {
			return nil, err
		}
		fmt.Fprintf(&out, "  %q: %s", key, value.Bytes())
	}
	out.WriteString("\n}\n")
	return out.Bytes(), nil
}

func orderedKeys(fields map[string]json.RawMessage) []string {
	var keys []string
	known := map[string]bool{}
	for _, k := range fieldOrder {
		known[k] = true
		if _, ok := fields[k]; ok {
			keys = append(keys, k)
		}
	}
	var rest []string
	for k := range fields {
		if !known[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(keys, rest...)
}

var hourUnits = map[string]bool{
	"h": true, "hr": true, "hrs": true, "hour": true, "hours": true,
	"std": true, "std.": true, "stunde": true, "stunden": true,
	"heure": true, "heures": true, "ч": true, "ч.": true, "час": true, "часа": true,
}

func IsHourUnit(unit *string) bool {
	return unit != nil && hourUnits[strings.ToLower(strings.TrimSpace(*unit))]
}

func HoursBilled(inv *invoice.InvoiceJson) int {
	inHours, all, anyUnit := 0, 0, false
	for _, l := range inv.Lines {
		if l.Type == invoice.LineTypeText || l.Quantity == nil {
			continue
		}
		all += *l.Quantity
		if l.Unit != nil && strings.TrimSpace(*l.Unit) != "" {
			anyUnit = true
		}
		if IsHourUnit(l.Unit) {
			inHours += *l.Quantity
		}
	}
	if !anyUnit {
		return all
	}
	return inHours
}
