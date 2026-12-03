package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/mail"
	"os"
	"path/filepath"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/finance/accountsdata"
	"github.com/titaniumcoder/pocket-cfo/internal/finance/actualsdata"
	"github.com/titaniumcoder/pocket-cfo/internal/finance/budgetdata"
	"github.com/titaniumcoder/pocket-cfo/internal/invoicemail"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/paidinvoices"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/recipient"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/usableinvoices"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/users"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/validate"
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

func refuseMalformedBillingEmail(r recipient.RecipientJson) error {
	if r.BillingEmail == nil {
		return nil
	}
	billing := strings.TrimSpace(*r.BillingEmail)
	if parsed, err := mail.ParseAddress(billing); err != nil || parsed.Address != billing {
		return fmt.Errorf("recipient %d has billing_email %q, which is not a plain email address", r.Number, *r.BillingEmail)
	}
	return nil
}

func refuseBrokenInvoiceMail(r recipient.RecipientJson) error {
	if r.InvoiceMail == nil {
		return nil
	}
	if err := invoicemail.CheckTemplate(*r.InvoiceMail); err != nil {
		return fmt.Errorf("recipient %d: %w", r.Number, err)
	}
	for _, cc := range r.InvoiceMail.Cc {
		if parsed, err := mail.ParseAddress(cc); err != nil || parsed.Address != cc {
			return fmt.Errorf("recipient %d has invoice_mail cc %q, which is not a plain email address", r.Number, cc)
		}
	}
	return nil
}

func runValidate(args []string) int {
	dataDir := "data"
	if len(args) > 0 {
		dataDir = args[0]
	}
	catalogDir := getenv("CATALOG_DIR", filepath.Join(filepath.Dir(dataDir), "catalog"))

	problems := 0
	knownRecipients := map[int]bool{}
	recipientEmails := map[string]int{}
	problems += validateDir(filepath.Join(dataDir, "recipients"), func(b []byte) error {
		if err := schemas.Validate(schemas.Recipient, b); err != nil {
			return err
		}
		var r recipient.RecipientJson
		if err := json.Unmarshal(b, &r); err != nil {
			return err
		}
		if strings.TrimSpace(r.Email) == "" {
			return fmt.Errorf("recipient %d has no email address — the client's email login needs one", r.Number)
		}
		normalized := strings.ToLower(strings.TrimSpace(r.Email))
		if prev, taken := recipientEmails[normalized]; taken {
			return fmt.Errorf("recipient %d repeats %s, already used by recipient %d — a client's email login could not tell their portals apart", r.Number, r.Email, prev)
		}
		if err := refuseMalformedBillingEmail(r); err != nil {
			return err
		}
		if err := refuseBrokenInvoiceMail(r); err != nil {
			return err
		}
		recipientEmails[normalized] = r.Number
		knownRecipients[r.Number] = true
		return nil
	})
	problems += validateFile(filepath.Join(dataDir, "issuer.json"), func(b []byte) error {
		if err := schemas.Validate(schemas.Issuer, b); err != nil {
			return err
		}
		var i issuer.IssuerJson
		return json.Unmarshal(b, &i)
	})
	problems += validateInvoices(dataDir, catalogDir, knownRecipients)
	problems += validateFile(filepath.Join(dataDir, "users.json"), func(b []byte) error {
		if err := schemas.Validate(schemas.Users, b); err != nil {
			return err
		}
		var u users.UsersJson
		return json.Unmarshal(b, &u)
	})
	problems += validateFile(filepath.Join(dataDir, "budget.json"), func(b []byte) error {
		var bf budgetdata.BudgetFile
		if err := json.Unmarshal(b, &bf); err != nil {
			return err
		}
		return budgetdata.ValidateBudget(bf)
	})
	problems += validateFile(filepath.Join(dataDir, "accounts.json"), func(b []byte) error {
		var af accountsdata.AccountsFile
		if err := json.Unmarshal(b, &af); err != nil {
			return err
		}
		return accountsdata.ValidateAccounts(af)
	})
	problems += validatePaidInvoices(dataDir)
	problems += validateActuals(dataDir)

	if problems > 0 {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %d problem(s) found\n", problems)
		return 1
	}
	fmt.Println("pocket-cfo-ctl validate: OK")
	return 0
}

func validateActuals(dataDir string) int {
	dir := filepath.Join(dataDir, "actuals")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", dir, err)
		return 1
	}

	knownIDs, err := budgetCategoryIDs(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pocket-cfo-ctl validate:", err)
		return 1
	}

	problems := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", path, err)
			problems++
			continue
		}
		var af actualsdata.ActualsFile
		if err := json.Unmarshal(b, &af); err != nil {
			fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
			problems++
			continue
		}
		if err := actualsdata.ValidateActuals(af, actualsdata.MonthKeyOf(e.Name()), knownIDs); err != nil {
			fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
			problems++
		}
	}
	return problems
}

func validateInvoices(dataDir, catalogDir string, knownRecipients map[int]bool) int {
	dir := filepath.Join(dataDir, "invoices")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", dir, err)
		return 1
	}

	cat, catProblems := loadCatalog(catalogDir)
	problems := catProblems

	var docs []validate.Doc
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			problems += report(path, err)
			continue
		}
		problems += report(path, schemas.Validate(schemas.Invoice, b))

		var inv invoice.InvoiceJson
		if err := json.Unmarshal(b, &inv); err != nil {
			problems += report(path, err)
			continue
		}
		doc := validate.Doc{Path: path, Base: strings.TrimSuffix(e.Name(), ".json"), Inv: &inv}
		docs = append(docs, doc)
		problems += report(path, validate.Invoice(doc, cat))
	}

	if cat == nil && len(docs) > 0 {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: no catalog at %s, so the mandatory wording on %d invoice(s) was not checked\n", catalogDir, len(docs))
		problems++
	}

	problems += report(dir, validate.InvoiceSet(docs))
	problems += report(dir, validate.RecipientReferences(docs, knownRecipients))
	return problems
}

func loadCatalog(catalogDir string) (*notes.NotesJson, int) {
	path := filepath.Join(catalogDir, "notes.json")
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0
	}
	if err != nil {
		return nil, report(path, err)
	}
	if err := schemas.Validate(schemas.Notes, b); err != nil {
		return nil, report(path, err)
	}
	var cat notes.NotesJson
	if err := json.Unmarshal(b, &cat); err != nil {
		return nil, report(path, err)
	}
	if p := report(path, validate.Catalog(&cat)); p > 0 {
		return &cat, p
	}
	return &cat, 0
}

func report(path string, err error) int {
	if err == nil {
		return 0
	}
	lines := strings.Split(err.Error(), "\n")
	fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s:\n", path)
	for _, l := range lines {
		fmt.Fprintf(os.Stderr, "  - %s\n", l)
	}
	return len(lines)
}

func validatePaidInvoices(dataDir string) int {
	path := filepath.Join(dataDir, "paid-invoices.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", path, err)
		return 1
	}

	if p := report(path, schemas.Validate(schemas.PaidInvoices, b)); p > 0 {
		return p
	}

	var pf paidinvoices.PaidInvoicesJson
	if err := json.Unmarshal(b, &pf); err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}

	invoices, err := stats.LoadInvoices(filepath.Join(dataDir, "invoices"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}

	if err := stats.ValidatePaid(pf, invoices); err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}
	if p := validateUsableInvoices(dataDir, invoices); p > 0 {
		return p
	}
	return 0
}

func validateDir(dir string, check func([]byte) error) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", dir, err)
		return 1
	}
	problems := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		problems += validateFile(filepath.Join(dir, e.Name()), check)
	}
	return problems
}

func validateFile(path string, check func([]byte) error) int {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: read %s: %v\n", path, err)
		return 1
	}
	if err := check(b); err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}
	return 0
}

func validateUsableInvoices(dataDir string, invoices []*invoice.InvoiceJson) int {
	path := filepath.Join(dataDir, "usable-invoices.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}
	if p := report(path, schemas.Validate(schemas.UsableInvoices, b)); p > 0 {
		return p
	}
	var uf usableinvoices.UsableInvoicesJson
	if err := json.Unmarshal(b, &uf); err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}
	if err := stats.ValidateUsable(uf, invoices); err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl validate: %s: %v\n", path, err)
		return 1
	}
	return 0
}
