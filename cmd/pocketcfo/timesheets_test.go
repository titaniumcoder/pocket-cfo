package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

const timesheetAnswer = `{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30",
	"total_hours":136,"doubts":["the total's 3 could be an 8"]}`

func timesheetServer(t *testing.T, answer string, github map[string][]byte) *server {
	t.Helper()
	s := uploadsServer(t, answer, github)
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	for _, dir := range []string{"data/recipients", "data/invoices", "catalog"} {
		copyDir(t, filepath.Join(repo, dir), filepath.Join(tmp, dir))
	}
	raw, err := os.ReadFile(filepath.Join(repo, "data", "issuer.json"))
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(tmp, "data", "issuer.json"), string(raw))
	t.Chdir(tmp)
	return s
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	mustMkdirAll(t, to)
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(from, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, filepath.Join(to, e.Name()), string(raw))
	}
}

func uploadSheet(t *testing.T, s *server, name string, data []byte) sheetJob {
	t.Helper()
	s.startSheet(name, data, nil, "mail "+ownerAddress, nil)
	return waitForSheet(t, s)
}

func waitForSheet(t *testing.T, s *server) sheetJob {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if jobs := s.sheets.list(); len(jobs) > 0 && s.sheets.busy() == 0 {
			return jobs[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the sheet was never read")
	return sheetJob{}
}

const cleanSheet = `{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30","total_hours":136}`

const titleTurn = `{"message":"136 h on one line, as last time.","changes":{"title":"Example Project / November 2026","lines":[{"description":"Neue Beschreibung","hours":136}]}}`

func committedDraftIn(t *testing.T, put putCall) invoice.InvoiceJson {
	t.Helper()
	if err := schemas.Validate(schemas.Invoice, []byte(put.Body)); err != nil {
		t.Fatalf("the committed draft does not match the schema: %v", err)
	}
	var inv invoice.InvoiceJson
	if err := json.Unmarshal([]byte(put.Body), &inv); err != nil {
		t.Fatal(err)
	}
	return inv
}

func TestAnUploadedTimesheetIsCommittedAsADraftAtOnce(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, cleanSheet, titleTurn)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if job.Outcome.Number != "INV-0000000003" || job.Outcome.Refusal != "" {
		t.Fatalf("outcome = %+v", job.Outcome)
	}
	if len(repo.puts) != 1 || repo.puts[0].Path != "data/invoices/INV-0000000003.json" || !strings.Contains(repo.puts[0].Message, "november.pdf") {
		t.Fatalf("puts = %+v", repo.puts)
	}
	inv := committedDraftIn(t, repo.puts[0])
	if inv.Status != invoice.InvoiceJsonStatusDraft || inv.Title != "Example Project / November 2026" || *inv.Lines[0].Quantity != 13600 || len(inv.Doubts) != 0 {
		t.Errorf("committed %s %q, %d hundredths, doubts %v", inv.Status, inv.Title, *inv.Lines[0].Quantity, inv.Doubts)
	}
	if strings.Contains(repo.puts[0].Body, `"bg": "Примерен`) {
		t.Error("the draft carries Bulgarian text the data pipeline is meant to translate")
	}
	if len(*prompts) != 2 || !strings.Contains((*prompts)[1], "INV-0000000002") {
		t.Errorf("fitting the lines must see the client's earlier invoices; prompts = %d", len(*prompts))
	}
	page := uploadsRequest(t, s, http.MethodGet, "/uploads", "admin", nil, "")
	if !strings.Contains(page.Body.String(), `href="/invoicing/drafts/INV-0000000003"`) {
		t.Error("the uploads page does not link the new draft")
	}
	entries, _ := os.ReadDir(s.cfg.uploadsDir)
	if len(entries) != 0 {
		t.Errorf("the sheet left %d file(s) behind in the uploads folder", len(entries))
	}
}

func TestADoubtfulSheetIsCommittedWithItsDoubts(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	s.llm, _ = sequenceParserStub(t, timesheetAnswer, titleTurn)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if len(repo.puts) != 1 {
		t.Fatalf("outcome = %+v, puts = %d", job.Outcome, len(repo.puts))
	}
	inv := committedDraftIn(t, repo.puts[0])
	if len(inv.Doubts) != 1 || !strings.Contains(inv.Doubts[0], "could be an 8") {
		t.Errorf("doubts = %v", inv.Doubts)
	}
}

func TestASheetForAnUnknownClientIsNotDrafted(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	s.llm, _ = sequenceParserStub(t, `{"client_name":"Fremdfirma AG","recipient_number":null,"total_hours":10}`)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if len(repo.puts) != 0 || !strings.Contains(job.Outcome.Refusal, "client not recognised: Fremdfirma AG") {
		t.Errorf("outcome = %+v, puts = %d", job.Outcome, len(repo.puts))
	}
}

func TestAClientsFirstSheetIsDraftedAtNoRateWithADoubtToSetIt(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	writeJSON(t, recipientsDir+"/0003.json", map[string]any{
		"number": 3, "legal_name": "Fresh GmbH", "email": "fresh@example.com", "vat_id": "ATU12345678",
		"is_business": true, "language": "de", "payment_terms_days": 14,
		"address": map[string]any{"line1": "Street 1", "postal_code": "1000", "city": "Vienna", "country_code": "AT"},
	})
	s.llm, _ = sequenceParserStub(t, `{"recipient_number":3,"total_hours":10}`, `{"message":"10 h.","changes":{"title":"Fresh GmbH / November 2026","lines":[{"description":"Dienstleistungen","hours":10}]}}`)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if len(repo.puts) != 1 || job.Outcome.Number != "INV-0000000003" {
		t.Fatalf("outcome = %+v, puts = %d", job.Outcome, len(repo.puts))
	}
	var drafted invoice.InvoiceJson
	json.Unmarshal([]byte(repo.puts[0].Body), &drafted)
	if l := drafted.Lines[0]; *l.Quantity != 1000 || *l.UnitPrice != 0 || drafted.Recipient.Number != 3 {
		t.Errorf("quantity %d price %d for client %d", *l.Quantity, *l.UnitPrice, drafted.Recipient.Number)
	}
	if !strings.Contains(strings.Join(drafted.Doubts, " "), "first invoice for Fresh GmbH") {
		t.Errorf("doubts %v", drafted.Doubts)
	}
}

func TestTheDraftTakesTheRepositorysNextFreeNumber(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json", "INV-0000000003.json"}}
	repo.serve(t, s)
	s.llm, _ = sequenceParserStub(t, cleanSheet, titleTurn)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if job.Outcome.Number != "INV-0000000004" || len(repo.puts) != 1 || repo.puts[0].Path != "data/invoices/INV-0000000004.json" {
		t.Errorf("outcome = %+v, puts = %+v", job.Outcome, repo.puts)
	}
}

func TestAFailedCommitIsReportedAsNotDrafted(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}, putCode: http.StatusConflict}
	repo.serve(t, s)
	s.llm, _ = sequenceParserStub(t, cleanSheet, titleTurn)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if job.Outcome.Number != "" || !strings.Contains(job.Outcome.Refusal, "committing the draft failed") {
		t.Errorf("outcome = %+v", job.Outcome)
	}
}

func TestWithoutWritesConfiguredNothingIsRead(t *testing.T) {
	s := timesheetServer(t, "", nil)
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, cleanSheet, titleTurn)
	job := uploadSheet(t, s, "november.pdf", []byte("%PDF"))
	if !strings.Contains(job.Outcome.Refusal, "GITHUB_DATA_TOKEN") || len(*prompts) != 0 {
		t.Errorf("outcome = %+v after %d model calls", job.Outcome, len(*prompts))
	}
}

func TestABrokenSpreadsheetIsNotDraftedAndSaysWhy(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	s.llm, _ = sequenceParserStub(t, cleanSheet)
	job := uploadSheet(t, s, "november.xlsx", []byte("not really a zip"))
	if job.Outcome.Number != "" || !strings.Contains(job.Outcome.Refusal, "xlsx") {
		t.Errorf("outcome = %+v", job.Outcome)
	}
}

func TestAStatementCannotBeAnXlsx(t *testing.T) {
	if refuseUnreadableStatement("hours.xlsx") == nil {
		t.Error("a statement upload accepted an .xlsx")
	}
}

func TestTheUploadsPageNoLongerTakesTimesheets(t *testing.T) {
	s := timesheetServer(t, cleanSheet, nil)
	body, contentType := multipartBodyWithKind(t, "hours.xlsx", []byte("PK"), "timesheet")
	if w := uploadsRequest(t, s, http.MethodPost, "/uploads", "admin", body, contentType); w.Code != http.StatusBadRequest {
		t.Errorf("POST hours.xlsx as a timesheet = %d, want 400", w.Code)
	}
	if len(s.sheets.list()) != 0 {
		t.Error("an uploaded sheet was handed to the timesheet reader")
	}
}

func sequenceParserStub(t *testing.T, answers ...string) (*llm.Client, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var prompts []string
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		prompts = append(prompts, string(raw))
		answer := answers[min(calls, len(answers)-1)]
		calls++
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":"+jsonString(answer)+"},\"finish_reason\":null}]}\n\n")
		io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	client, err := llm.NewClient(llm.ClientConfig{Key: "sk-test", BaseURL: srv.URL, Model: "stub/model"})
	if err != nil {
		t.Fatal(err)
	}
	return client, &prompts
}

type repoStub struct {
	mu       sync.Mutex
	invoices []string
	puts     []putCall
	putCode  int
}

func (rs *repoStub) serve(t *testing.T, s *server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rs.mu.Lock()
		defer rs.mu.Unlock()
		path := strings.TrimPrefix(r.URL.Path, "/repos/datum/contents/")
		switch {
		case r.Method == http.MethodGet && path == "data/invoices":
			var entries []map[string]string
			for _, name := range rs.invoices {
				entries = append(entries, map[string]string{"name": name, "type": "file"})
			}
			json.NewEncoder(w).Encode(entries)
		case r.Method == http.MethodPut:
			if rs.putCode != 0 {
				w.WriteHeader(rs.putCode)
				return
			}
			var body struct{ Content, Message, Sha string }
			json.NewDecoder(r.Body).Decode(&body)
			content, _ := base64.StdEncoding.DecodeString(body.Content)
			rs.puts = append(rs.puts, putCall{Path: path, Body: string(content), Message: body.Message})
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"content":{"sha":"newsha"}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	s.cfg.githubDataToken, s.cfg.repo, s.cfg.githubAPIURL = "gh-test", "datum", srv.URL
}

func postForm(t *testing.T, s *server, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return uploadsRequest(t, s, http.MethodPost, path, "admin", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}
