package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/invoicemail"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
)

const pdfNotRenderedYet = 3

var errPDFNotRendered = errors.New("not rendered yet")

func runMail(args []string) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(os.Stderr, "usage: pocket-cfo-ctl mail <INV-number>")
		fmt.Fprintln(os.Stderr, "Prints the email an issued invoice goes out with, as JSON.")
		return 2
	}
	m, err := composeMail(strings.TrimSuffix(args[0], ".json"))
	if errors.Is(err, errPDFNotRendered) {
		fmt.Fprintln(os.Stderr, "pocket-cfo-ctl mail:", err)
		return pdfNotRenderedYet
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "pocket-cfo-ctl mail:", err)
		return 1
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		fmt.Fprintln(os.Stderr, "pocket-cfo-ctl mail:", err)
		return 1
	}
	return 0
}

func composeMail(number string) (invoicemail.Mail, error) {
	var inv invoice.InvoiceJson
	if err := readJSONFile(filepath.Join(invoicesDir, number+".json"), &inv); err != nil {
		return invoicemail.Mail{}, err
	}
	recipients, err := stats.LoadRecipients(filepath.Join(dataDir, "recipients"))
	if err != nil {
		return invoicemail.Mail{}, err
	}
	var iss issuer.IssuerJson
	if err := readJSONFile(filepath.Join(dataDir, "issuer.json"), &iss); err != nil {
		return invoicemail.Mail{}, err
	}
	for _, r := range recipients {
		if r.Number != inv.Recipient.Number {
			continue
		}
		pdf := filepath.Join(buildDir, inv.Number+".pdf")
		m, err := invoicemail.Compose(&inv, r, iss.MailSignature, pdf)
		if err != nil {
			return m, err
		}
		if _, err := os.Stat(pdf); err != nil {
			return invoicemail.Mail{}, fmt.Errorf("%s: %w", pdf, errPDFNotRendered)
		}
		return m, nil
	}
	return invoicemail.Mail{}, fmt.Errorf("%s names recipient %d, which has no file under %s/recipients", inv.Number, inv.Recipient.Number, dataDir)
}
