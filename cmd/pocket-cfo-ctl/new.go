package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/notes"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
)

func runNew(args []string) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	on := fs.String("date", "", "issue date, YYYY-MM-DD (default: today)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pocket-cfo-ctl new [--date YYYY-MM-DD] <recipient-number>")
		fmt.Fprintln(os.Stderr, "Writes the next draft invoice for a client, continued from its most recent invoice.")
		fs.PrintDefaults()
	}
	flagArgs, positional := splitFlagsWithValues(args, map[string]bool{"date": true})
	if err := fs.Parse(flagArgs); err != nil {
		return parseExit(err)
	}
	if len(positional) != 1 {
		fs.Usage()
		return 2
	}
	number, err := strconv.Atoi(positional[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl new: %q is not a recipient number\n", positional[0])
		return 2
	}
	today := time.Now()
	if *on != "" {
		if today, err = time.Parse("2006-01-02", *on); err != nil {
			fmt.Fprintf(os.Stderr, "pocket-cfo-ctl new: --date %q is not YYYY-MM-DD\n", *on)
			return 2
		}
	}
	path, err := writeNextDraft(number, today)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pocket-cfo-ctl new:", err)
		return 1
	}
	fmt.Println("wrote", path)
	return 0
}

func writeNextDraft(recipientNumber int, today time.Time) (string, error) {
	in, err := loadDraftInputs(recipientNumber, today)
	if err != nil {
		return "", err
	}
	inv, err := draft.FromLastInvoice(in)
	if err != nil {
		return "", err
	}
	raw, err := draft.Marshal(inv)
	if err != nil {
		return "", err
	}
	path := filepath.Join(invoicesDir, inv.Number+".json")
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	}
	return path, os.WriteFile(path, raw, 0o644)
}

func loadDraftInputs(recipientNumber int, today time.Time) (draft.Inputs, error) {
	in := draft.Inputs{Today: today}
	var err error
	if in.Invoices, err = stats.LoadInvoices(invoicesDir); err != nil {
		return in, err
	}
	recipients, err := stats.LoadRecipients(filepath.Join(dataDir, "recipients"))
	if err != nil {
		return in, err
	}
	found := false
	for _, r := range recipients {
		if r.Number == recipientNumber {
			in.Recipient, found = r, true
		}
	}
	if !found {
		return in, fmt.Errorf("no recipient %d under %s/recipients", recipientNumber, dataDir)
	}
	var iss issuer.IssuerJson
	if err := readJSONFile(filepath.Join(dataDir, "issuer.json"), &iss); err != nil {
		return in, err
	}
	in.Issuer = iss
	catalogDir := getenv("CATALOG_DIR", filepath.Join(filepath.Dir(dataDir), "catalog"))
	var cat notes.NotesJson
	if err := readJSONFile(filepath.Join(catalogDir, "notes.json"), &cat); err != nil {
		return in, err
	}
	in.Catalog = &cat
	return in, nil
}

func readJSONFile(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
