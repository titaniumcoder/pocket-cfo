package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

func draftsServer(t *testing.T, status string, doubts ...string) (*server, map[string][]byte) {
	t.Helper()
	files := map[string][]byte{}
	page, err := filepath.Abs(filepath.Join("..", "..", "templates", "draft.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := timesheetServer(t, "", files)
	s.draftTmpl = mustPageTemplate(page)
	raw, err := os.ReadFile(filepath.Join("data", "invoices", "INV-0000000002.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["number"], doc["status"] = "INV-0000000003", status
	if len(doubts) > 0 {
		doc["doubts"] = doubts
	}
	draftJSON, _ := json.MarshalIndent(doc, "", "  ")
	files["data/invoices/INV-0000000003.json"] = draftJSON
	return s, files
}

func draftForm(sha, hours string) *strings.Reader {
	form := url.Values{
		"sha": {sha}, "title": {"Example Project / December 2026"},
		"issue_date": {"2026-12-01"}, "due_date": {"2026-12-15"},
		"description-0": {"Entwicklung"}, "hours-0": {hours}, "rate-0": {"75.00"},
	}
	return strings.NewReader(form.Encode())
}

const formType = "application/x-www-form-urlencoded"

func TestADraftPageShowsTheCommittedDraftAndItsDoubts(t *testing.T) {
	s, _ := draftsServer(t, "draft", "the total's 3 could be an 8")
	w := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET = %d %s", w.Code, w.Body)
	}
	for _, want := range []string{"INV-0000000003", "the total&#39;s 3 could be an 8", `name="sha" value="basesha"`, `name="hours-0" value="136.00"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}

func TestSavingADraftCommitsTheEditAndSettlesTheDoubts(t *testing.T) {
	s, _ := draftsServer(t, "draft", "the total's 3 could be an 8")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", draftForm("basesha", "138,5"), formType)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/invoicing/drafts/INV-0000000003?saved=1" {
		t.Fatalf("POST = %d %s %s", w.Code, w.Header().Get("Location"), w.Body)
	}
	if len(githubPuts) != 1 || githubPuts[0].Path != "data/invoices/INV-0000000003.json" {
		t.Fatalf("puts = %+v", githubPuts)
	}
	var saved invoice.InvoiceJson
	if err := json.Unmarshal([]byte(githubPuts[0].Body), &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Doubts) != 0 {
		t.Errorf("doubts = %v, want settled by the save", saved.Doubts)
	}
	if *saved.Lines[0].Quantity != 13850 || saved.Title != "Example Project / December 2026" || saved.Status != invoice.InvoiceJsonStatusDraft {
		t.Errorf("saved %s %s with %d hundredths", saved.Status, saved.Title, *saved.Lines[0].Quantity)
	}
}

func TestADraftThatChangedSinceItWasOpenedIsNotOverwritten(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", draftForm("oldersha", "140"), formType)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "changed in the data repo") {
		t.Fatalf("POST = %d %s", w.Code, w.Body)
	}
	if len(githubPuts) != 0 {
		t.Errorf("a stale edit was committed: %+v", githubPuts)
	}
}

func TestAnInvalidEditIsRefusedWithoutACommit(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", draftForm("basesha", "zero"), formType)
	if w.Code != http.StatusBadRequest || len(githubPuts) != 0 {
		t.Fatalf("POST = %d, %d puts", w.Code, len(githubPuts))
	}
}

func TestAnIssuedInvoiceHasNoDraftPage(t *testing.T) {
	s, _ := draftsServer(t, "issued")
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		w := uploadsRequest(t, s, method, "/invoicing/drafts/INV-0000000003", "admin", draftForm("basesha", "140"), formType)
		if w.Code != http.StatusConflict {
			t.Errorf("%s = %d, want 409", method, w.Code)
		}
	}
	if len(githubPuts) != 0 {
		t.Errorf("an issued invoice was rewritten: %+v", githubPuts)
	}
}

func TestDraftPagesAreForAdminsOnly(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	w := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "readonly", nil, "")
	if w.Code != http.StatusForbidden {
		t.Errorf("GET as readonly = %d, want 403", w.Code)
	}
	w = uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/../../etc", "admin", nil, "")
	if w.Code == http.StatusOK {
		t.Errorf("a path outside the invoices was served")
	}
}
