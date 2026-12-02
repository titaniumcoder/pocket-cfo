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
	"github.com/titaniumcoder/pocket-cfo/schemas"
)

const timesheetAnswer = `{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30",
	"total_hours":136,"doubts":["the total's 3 could be an 8"]}`

func timesheetServer(t *testing.T, answer string, github map[string][]byte) *server {
	t.Helper()
	s := uploadsServer(t, answer, github)
	s.timesheetTmpl = mustPageTemplate(filepath.Join("..", "..", "templates", "timesheet.html"))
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

func uploadTimesheet(t *testing.T, s *server, name string, data []byte) uploadMeta {
	t.Helper()
	body, contentType := multipartBodyWithKind(t, name, data, "timesheet")
	w := uploadsRequest(t, s, http.MethodPost, "/uploads", "admin", body, contentType)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("POST /uploads = %d, body %s", w.Code, w.Body)
	}
	meta := waitForStatus(t, s, "parsed", "failed")
	return waitIdle(t, s, meta.ID)
}

func TestATimesheetIsReadIntoClientPeriodAndHours(t *testing.T) {
	s := timesheetServer(t, timesheetAnswer, nil)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF-1.4"))
	if meta.Status != "parsed" || meta.Kind != timesheetKind || meta.Timesheet == nil {
		t.Fatalf("meta = %+v", meta)
	}
	f := meta.Timesheet.Facts
	if f.RecipientNumber != 2 || f.Total() != 13600 || len(f.Doubts) != 1 {
		t.Errorf("facts = %+v", f)
	}

	page := uploadsRequest(t, s, http.MethodGet, "/uploads/"+meta.ID, "admin", nil, "")
	if page.Code != http.StatusOK {
		t.Fatalf("GET /uploads/%s = %d", meta.ID, page.Code)
	}
	for _, want := range []string{"november.pdf", "Musterfirma GmbH (#2)", "136.00", "could be an 8"} {
		if !strings.Contains(page.Body.String(), want) {
			t.Errorf("the timesheet page is missing %q", want)
		}
	}
}

func TestASpreadsheetTimesheetIsAccepted(t *testing.T) {
	s := timesheetServer(t, timesheetAnswer, nil)
	meta := uploadTimesheet(t, s, "november.xlsx", []byte("not really a zip"))
	if meta.Status != "failed" || !strings.Contains(meta.Error, "xlsx") {
		t.Errorf("a broken .xlsx must fail with a reason naming it, got %q %q", meta.Status, meta.Error)
	}
}

func TestAStatementCannotBeAnXlsxButATimesheetCan(t *testing.T) {
	if refuseUnreadable("hours.xlsx", "") == nil {
		t.Error("a statement upload accepted an .xlsx")
	}
	if err := refuseUnreadable("hours.xlsx", timesheetKind); err != nil {
		t.Errorf("a timesheet upload refused an .xlsx: %v", err)
	}
	if refuseUnreadable("hours.exe", timesheetKind) == nil {
		t.Error("a timesheet upload accepted an .exe")
	}
}

func TestStatementActionsRefuseATimesheet(t *testing.T) {
	s := timesheetServer(t, timesheetAnswer, nil)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF-1.4"))
	for _, path := range []string{"/category", "/confirm"} {
		w := uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+path, "admin", strings.NewReader("cat-0=x"), "application/x-www-form-urlencoded")
		if w.Code != http.StatusConflict {
			t.Errorf("POST %s on a timesheet = %d, want 409", path, w.Code)
		}
	}
}

func TestAStatementHasNoTimesheetPage(t *testing.T) {
	s := timesheetServer(t, parseAnswer, nil)
	body, contentType := multipartBody(t, map[string][]byte{"august.csv": []byte("x")}, "")
	uploadsRequest(t, s, http.MethodPost, "/uploads", "admin", body, contentType)
	meta := waitForStatus(t, s, "parsed")
	if w := uploadsRequest(t, s, http.MethodGet, "/uploads/"+meta.ID, "admin", nil, ""); w.Code != http.StatusNotFound {
		t.Errorf("GET /uploads/<statement> = %d, want 404", w.Code)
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

func postForm(t *testing.T, s *server, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return uploadsRequest(t, s, http.MethodPost, path, "admin", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}

func waitIdle(t *testing.T, s *server, id string) uploadMeta {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if !s.uploadJobs.running(id) {
			meta, err := s.uploads.load(id)
			if err != nil {
				t.Fatal(err)
			}
			if meta.Status != thinkingStatus {
				return meta
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the timesheet never went idle")
	return uploadMeta{}
}

const cleanSheet = `{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30","total_hours":136}`

func TestAfterTheReadTheModelProposesTheTitleAndTheDraftIsReady(t *testing.T) {
	s := timesheetServer(t, "", nil)
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, cleanSheet, `{"message":"136 h on one line, as last time.","changes":{"title":"Example Project / November 2026"}}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	session := meta.Timesheet
	if session.Draft == nil || session.Draft.Number != "INV-0000000003" || *session.Draft.Lines[0].Quantity != 13600 {
		t.Fatalf("draft = %+v", session.Draft)
	}
	if session.Draft.Title != "Example Project / November 2026" {
		t.Errorf("title = %q, want the model's period title", session.Draft.Title)
	}
	if !session.ReadyToCommit() {
		t.Errorf("open = %+v", session.OpenQuestions())
	}
	if len(*prompts) != 2 || !strings.Contains((*prompts)[1], "INV-0000000002") {
		t.Errorf("the turn must see the client's earlier invoices; prompts = %d", len(*prompts))
	}
	page := uploadsRequest(t, s, http.MethodGet, "/uploads/"+meta.ID, "admin", nil, "")
	if !strings.Contains(page.Body.String(), "136 h on one line, as last time.") {
		t.Error("the model's message is not on the page")
	}
}

func TestPickingAClientStartsTheDraft(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, `{"client_name":"MF","recipient_number":null,"total_hours":10}`, `{"message":"Ready."}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	open := meta.Timesheet.OpenQuestions()
	if meta.Timesheet.Draft != nil || len(open) != 1 || open[0].Kind != "client" {
		t.Fatalf("session = %+v", meta.Timesheet)
	}
	if w := postForm(t, s, "/uploads/"+meta.ID+"/answer", url.Values{"question": {open[0].ID}, "answer": {"Musterfirma GmbH (#2)"}}); w.Code != http.StatusBadRequest {
		t.Errorf("answering the client question in the chat = %d, want 400: the client is picked in the proposed invoice", w.Code)
	}
	w := postForm(t, s, "/uploads/"+meta.ID+"/draft", url.Values{"client": {"2"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("pick = %d %s", w.Code, w.Body)
	}
	meta = waitIdle(t, s, meta.ID)
	if meta.Timesheet.Draft == nil || meta.Timesheet.Draft.Recipient.Number != 2 || meta.Timesheet.Facts.RecipientNumber != 2 {
		t.Fatalf("draft = %+v", meta.Timesheet.Draft)
	}
	last := meta.Timesheet.Turns[len(meta.Timesheet.Turns)-1]
	if last.Text != "Ready." {
		t.Errorf("last turn = %+v, want the model's answer after the pick", last)
	}
}

func TestAClientWithoutInvoicesGetsNoDraftOnThePage(t *testing.T) {
	s := timesheetServer(t, "", nil)
	writeJSON(t, recipientsDir+"/0003.json", map[string]any{
		"number": 3, "legal_name": "Fresh GmbH", "email": "fresh@example.com",
		"is_business": true, "language": "de", "payment_terms_days": 14,
		"address": map[string]any{"line1": "Street 1", "postal_code": "1000", "city": "Vienna", "country_code": "AT"},
	})
	s.llm, _ = sequenceParserStub(t, `{"recipient_number":3,"total_hours":10}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	if meta.Timesheet.Draft != nil || !strings.Contains(meta.Timesheet.Stopped, "Fresh GmbH has no invoice yet") {
		t.Errorf("session = %+v", meta.Timesheet)
	}
	w := postForm(t, s, "/uploads/"+meta.ID+"/say", url.Values{"text": {"hello"}})
	if w.Code != http.StatusConflict {
		t.Errorf("say without a draft = %d, want 409", w.Code)
	}
}

func TestAMessageRunsATurnAndTheModelCannotChangeTheRate(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok"}`,
		`{"message":"Split as asked.","changes":{"lines":[{"description":"Beispielprojekt - Betrieb und Weiterentwicklung","hours":100,"unit_price":1},{"description":"Support","hours":36}]}}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	w := postForm(t, s, "/uploads/"+meta.ID+"/say", url.Values{"text": {"36 of those were support"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("say = %d %s", w.Code, w.Body)
	}
	meta = waitIdle(t, s, meta.ID)
	lines := meta.Timesheet.Draft.Lines
	if len(lines) != 2 || *lines[0].UnitPrice != 7500 || *lines[1].UnitPrice != 7500 || *lines[1].Quantity != 3600 {
		t.Errorf("lines = %+v", lines)
	}
}

func TestNothingCanBeSaidWhileTheModelIsThinking(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok"}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	s.uploadJobs.start(meta.ID)
	defer s.uploadJobs.done(meta.ID)
	if w := postForm(t, s, "/uploads/"+meta.ID+"/say", url.Values{"text": {"hi"}}); w.Code != http.StatusConflict {
		t.Errorf("say while thinking = %d, want 409", w.Code)
	}
}

func TestPickingAnotherClientInTheProposedInvoiceRestartsTheDraft(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok"}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	postForm(t, s, "/uploads/"+meta.ID+"/draft", url.Values{"client": {"1"}})
	meta = waitIdle(t, s, meta.ID)
	if meta.Timesheet.Draft.Recipient.Number != 1 || meta.Timesheet.Facts.RecipientNumber != 1 {
		t.Errorf("draft recipient = %d", meta.Timesheet.Draft.Recipient.Number)
	}
}

func TestTheDraftCanBeEditedDirectly(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok"}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	w := postForm(t, s, "/uploads/"+meta.ID+"/draft", url.Values{
		"title": {"Musterfirma / November 2026"}, "issue_date": {"2026-12-01"}, "due_date": {"2026-12-31"},
		"description-0": {"Betrieb"}, "hours-0": {"136"}, "rate-0": {"80,00"},
	})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("draft = %d %s", w.Code, w.Body)
	}
	meta, _ = s.uploads.load(meta.ID)
	d := meta.Timesheet.Draft
	if *d.Lines[0].UnitPrice != 8000 || d.Title != "Musterfirma / November 2026" || d.DueDate.Format("2006-01-02") != "2026-12-31" {
		t.Errorf("draft = %+v", d)
	}
	page := uploadsRequest(t, s, http.MethodGet, "/uploads/"+meta.ID, "admin", nil, "")
	if !strings.Contains(page.Body.String(), "880,00") {
		t.Error("the proposed invoice does not show the recomputed 136 h × 80.00 total")
	}
	bad := postForm(t, s, "/uploads/"+meta.ID+"/draft", url.Values{
		"title": {"x"}, "issue_date": {"2026-12-01"}, "due_date": {"2026-11-01"}, "hours-0": {"1"}, "rate-0": {"1"},
	})
	if bad.Code != http.StatusBadRequest {
		t.Errorf("a due date before the issue date = %d, want 400", bad.Code)
	}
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

func readyTimesheet(t *testing.T, s *server) uploadMeta {
	t.Helper()
	s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok","changes":{"title":"Example Project / November 2026","lines":[{"description":"Neue Beschreibung","hours":136}]}}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	if !meta.Timesheet.ReadyToCommit() {
		t.Fatalf("open = %+v", meta.Timesheet.OpenQuestions())
	}
	return meta
}

func TestConfirmCommitsTheDraftWithoutBulgarianTextForCIToTranslate(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	meta := readyTimesheet(t, s)

	w := uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, "")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("confirm = %d %s", w.Code, w.Body)
	}
	if len(repo.puts) != 1 {
		t.Fatalf("puts = %+v, want exactly one", repo.puts)
	}
	put := repo.puts[0]
	if put.Path != "data/invoices/INV-0000000003.json" || !strings.Contains(put.Message, "INV-0000000003") || !strings.Contains(put.Message, "november.pdf") {
		t.Errorf("put = %s %q", put.Path, put.Message)
	}
	if err := schemas.Validate(schemas.Invoice, []byte(put.Body)); err != nil {
		t.Errorf("the committed draft does not match the schema: %v", err)
	}
	if !strings.Contains(put.Body, `"status": "draft"`) || !strings.Contains(put.Body, "Neue Beschreibung") || strings.Contains(put.Body, `"bg": "Примерен`) {
		t.Errorf("committed body:\n%s", put.Body)
	}
	meta, _ = s.uploads.load(meta.ID)
	if meta.Status != importedStatus || meta.Timesheet.Committed != "INV-0000000003" {
		t.Errorf("meta = %s / %q", meta.Status, meta.Timesheet.Committed)
	}
	if again := uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, ""); again.Code != http.StatusConflict || len(repo.puts) != 1 {
		t.Errorf("a second confirm = %d with %d puts, want 409 and still one", again.Code, len(repo.puts))
	}
}

func TestATakenNumberRenumbersTheDraftInsteadOfCommitting(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json", "INV-0000000003.json"}}
	repo.serve(t, s)
	meta := readyTimesheet(t, s)
	uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, "")
	if len(repo.puts) != 0 {
		t.Fatalf("committed %+v over a number the repo already has", repo.puts)
	}
	meta, _ = s.uploads.load(meta.ID)
	if meta.Timesheet.Draft.Number != "INV-0000000004" {
		t.Errorf("number = %s, want the repo's next INV-0000000004", meta.Timesheet.Draft.Number)
	}
	uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, "")
	if len(repo.puts) != 1 || repo.puts[0].Path != "data/invoices/INV-0000000004.json" {
		t.Errorf("puts = %+v", repo.puts)
	}
}

func TestAFailedCommitIsReportedAndCanBeRetried(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}, putCode: http.StatusConflict}
	repo.serve(t, s)
	meta := readyTimesheet(t, s)
	uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, "")
	meta, _ = s.uploads.load(meta.ID)
	last := meta.Timesheet.Turns[len(meta.Timesheet.Turns)-1]
	if meta.Timesheet.Committed != "" || !strings.Contains(last.Text, "Committing failed") {
		t.Errorf("committed %q, last turn %q", meta.Timesheet.Committed, last.Text)
	}
}

func TestConfirmWithUnsavedEditsSavesThemAndCommitsNothing(t *testing.T) {
	s := timesheetServer(t, "", nil)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, s)
	meta := readyTimesheet(t, s)
	edits := url.Values{
		"client": {"2"}, "title": {"Example Project / November 2026"}, "issue_date": {meta.Timesheet.Draft.IssueDate.Format("2006-01-02")},
		"due_date": {meta.Timesheet.Draft.DueDate.Format("2006-01-02")}, "description-0": {"Neue Beschreibung"}, "hours-0": {"140"}, "rate-0": {"75"},
	}
	if w := postForm(t, s, "/uploads/"+meta.ID+"/confirm", edits); w.Code != http.StatusSeeOther {
		t.Fatalf("confirm = %d %s", w.Code, w.Body)
	}
	if len(repo.puts) != 0 {
		t.Fatalf("committed %+v before the changed totals were seen", repo.puts)
	}
	meta, _ = s.uploads.load(meta.ID)
	if got := *meta.Timesheet.Draft.Lines[0].Quantity; got != 14000 {
		t.Errorf("quantity = %d, want the posted 140 h saved", got)
	}
	if w := postForm(t, s, "/uploads/"+meta.ID+"/confirm", edits); w.Code != http.StatusSeeOther || len(repo.puts) != 1 {
		t.Errorf("the unchanged second confirm = %d with %d puts, want it committed", w.Code, len(repo.puts))
	}
}

func TestConfirmWaitsForOpenQuestions(t *testing.T) {
	s := timesheetServer(t, "", nil)
	s.llm, _ = sequenceParserStub(t, timesheetAnswer, `{"message":"ok"}`)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF"))
	repo := &repoStub{}
	repo.serve(t, s)
	if w := uploadsRequest(t, s, http.MethodPost, "/uploads/"+meta.ID+"/confirm", "admin", nil, ""); w.Code != http.StatusConflict {
		t.Errorf("confirm with open doubts = %d, want 409", w.Code)
	}
}

func TestConfirmWithoutWritesConfiguredIsRefused(t *testing.T) {
	s2 := timesheetServer(t, "", nil)
	meta2 := readyTimesheet(t, s2)
	if w := uploadsRequest(t, s2, http.MethodPost, "/uploads/"+meta2.ID+"/confirm", "admin", nil, ""); w.Code != http.StatusServiceUnavailable {
		t.Errorf("confirm without GITHUB_DATA_TOKEN = %d, want 503", w.Code)
	}
}
