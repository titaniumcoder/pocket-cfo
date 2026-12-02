package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withRepoDataCopy(t *testing.T) {
	t.Helper()
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	for _, dir := range []string{"data/invoices", "data/recipients", "catalog"} {
		mustMkdirAll(t, filepath.Join(tmp, dir))
		entries, err := os.ReadDir(filepath.Join(repo, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			raw, err := os.ReadFile(filepath.Join(repo, dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tmp, dir, e.Name()), raw, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	raw, err := os.ReadFile(filepath.Join(repo, "data", "issuer.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "data", "issuer.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
}

func TestNewWritesTheNextDraftThatValidates(t *testing.T) {
	withRepoDataCopy(t)
	path, err := writeNextDraft(2, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "INV-0000000003.json" {
		t.Errorf("wrote %s, want INV-0000000003.json", path)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), `"status": "draft"`) {
		t.Error("the new invoice is not a draft")
	}
	if code := runValidate([]string{"data"}); code != 0 {
		t.Errorf("validate = %d after new, want 0", code)
	}
}

func TestNewRefusesAClientWithoutInvoices(t *testing.T) {
	withRepoDataCopy(t)
	writeJSON(t, "data/recipients/0003.json", map[string]any{
		"number": 3, "legal_name": "Fresh Client", "email": "fresh@example.com",
		"is_business": true, "language": "de", "payment_terms_days": 14,
		"address": map[string]any{"line1": "Street 1", "postal_code": "1000", "city": "Vienna", "country_code": "AT"},
	})
	if _, err := writeNextDraft(3, time.Now()); err == nil || !strings.Contains(err.Error(), "no invoice yet") {
		t.Errorf("err = %v, want the no-history refusal", err)
	}
}
