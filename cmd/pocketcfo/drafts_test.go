package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/buildinfo"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

func draftsServer(t *testing.T, status string, doubts ...string) (*server, map[string][]byte) {
	t.Helper()
	files := map[string][]byte{}
	templates, err := filepath.Abs(filepath.Join("..", "..", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	s := timesheetServer(t, "", files)
	s.draftTmpl = mustPageTemplate(filepath.Join(templates, "draft.html"))
	s.indexTmpl = mustPageTemplate(filepath.Join(templates, "index.html"))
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

func askAndFollow(t *testing.T, s *server, form *strings.Reader) (*httptest.ResponseRecorder, *httptest.ResponseRecorder) {
	t.Helper()
	posted := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", form, formType)
	if posted.Code != http.StatusSeeOther {
		return posted, posted
	}
	r := httptest.NewRequest(http.MethodGet, posted.Header().Get("Location"), nil)
	encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewSession("octocat", "admin", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	for _, c := range posted.Result().Cookies() {
		r.AddCookie(c)
	}
	page := httptest.NewRecorder()
	s.routes().ServeHTTP(page, r)
	return posted, page
}

func askForm(sha, instruction string) *strings.Reader {
	return strings.NewReader(url.Values{"sha": {sha}, "instruction": {instruction}}.Encode())
}

const travelAdded = `{"message":"Added the travel costs.","title":"Beispielprojekt / November 2026","issue_date":"2026-12-01","due_date":"2026-12-15",
	"lines":[{"type":"item","description":"Entwicklung","quantity":136,"unit":"h","unit_price":75},
	         {"type":"item","description":"Reisekosten","quantity":1,"unit":"pauschal","unit_price":240}],"doubts":[]}`

func TestAnInstructionIsCommittedWithItsWordsInTheCommitMessage(t *testing.T) {
	s, _ := draftsServer(t, "draft", "the total's 3 could be an 8")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	posted, w := askAndFollow(t, s, askForm("basesha", "add travel costs, 1 × 240"))
	if posted.Code != http.StatusSeeOther || posted.Header().Get("Location") != "/invoicing/drafts/INV-0000000003?saved=1" || !strings.Contains(w.Body.String(), "Added the travel costs.") {
		t.Fatalf("POST ask = %d %s, then %s", posted.Code, posted.Header().Get("Location"), w.Body)
	}
	if len(*prompts) != 1 || !strings.Contains((*prompts)[0], "add travel costs") || !strings.Contains((*prompts)[0], "the total's 3 could be an 8") {
		t.Errorf("the model did not see the instruction and the doubts")
	}
	if len(githubPuts) != 1 || !strings.Contains(githubPuts[0].Message, "add travel costs, 1 × 240") {
		t.Fatalf("puts = %+v", githubPuts)
	}
	var saved invoice.InvoiceJson
	if err := json.Unmarshal([]byte(githubPuts[0].Body), &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Lines) != 2 || *saved.Lines[1].UnitPrice != 24000 || len(saved.Doubts) != 0 || saved.Recipient.Number != 2 || saved.Number != "INV-0000000003" {
		t.Errorf("saved %s for #%d: %+v, doubts %v", saved.Number, saved.Recipient.Number, saved.Lines, saved.Doubts)
	}
}

func TestAnUnusableAnswerChangesNothing(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	s.llm, _ = sequenceParserStub(t, `{"message":"sure","title":"","lines":[]}`)
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askForm("basesha", "make it nice"), formType)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "Nothing was changed") || !strings.Contains(w.Body.String(), "make it nice") {
		t.Errorf("POST ask = %d %s", w.Code, w.Body)
	}
	if len(githubPuts) != 0 {
		t.Errorf("an unusable answer was committed: %+v", githubPuts)
	}
}

func TestAnInstructionOnAStaleDraftIsNotSentToTheModel(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askForm("oldersha", "add travel"), formType)
	if w.Code != http.StatusConflict || len(*prompts) != 0 || len(githubPuts) != 0 {
		t.Errorf("POST ask = %d, %d prompts, %d puts", w.Code, len(*prompts), len(githubPuts))
	}
}

func shaForm(sha string) *strings.Reader {
	return strings.NewReader(url.Values{"sha": {sha}}.Encode())
}

func TestTheLatestDraftCanBeDeletedAfterConfirming(t *testing.T) {
	s, files := draftsServer(t, "draft")
	page := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003?delete=1", "admin", nil, "")
	if !strings.Contains(page.Body.String(), `action="/invoicing/drafts/INV-0000000003/delete"`) || len(githubDeletes) != 0 {
		t.Fatalf("the confirmation page = %d %s, deletes %+v", page.Code, page.Body, githubDeletes)
	}
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "admin", shaForm("basesha"), formType)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/invoicing" {
		t.Fatalf("POST delete = %d %s", w.Code, w.Body)
	}
	if _, left := files["data/invoices/INV-0000000003.json"]; left || len(githubDeletes) != 1 || githubDeletes[0].Message != "invoices: delete draft INV-0000000003" {
		t.Errorf("deletes = %+v", githubDeletes)
	}
}

func TestADraftWithALaterInvoiceIsNotDeleted(t *testing.T) {
	s, files := draftsServer(t, "draft")
	files["data/invoices/INV-0000000004.json"] = files["data/invoices/INV-0000000003.json"]
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "admin", shaForm("basesha"), formType)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "gapless") || len(githubDeletes) != 0 {
		t.Errorf("POST delete = %d, deletes %+v", w.Code, githubDeletes)
	}
}

func TestAnIssuedInvoiceIsNeverDeleted(t *testing.T) {
	s, _ := draftsServer(t, "issued")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "admin", shaForm("basesha"), formType)
	if w.Code != http.StatusConflict || len(githubDeletes) != 0 {
		t.Errorf("POST delete = %d, deletes %+v", w.Code, githubDeletes)
	}
}

func TestAStaleDraftIsNotDeleted(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "admin", shaForm("oldersha"), formType)
	if w.Code != http.StatusConflict || len(githubDeletes) != 0 {
		t.Errorf("POST delete = %d, deletes %+v", w.Code, githubDeletes)
	}
}

func TestOnlyTheAdminDeletesADraft(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "readonly", shaForm("basesha"), formType)
	if w.Code != http.StatusForbidden || len(githubDeletes) != 0 {
		t.Errorf("POST delete as readonly = %d, deletes %+v", w.Code, githubDeletes)
	}
}

func TestTheInvoiceListOffersDeletingOnlyTheLatestDraft(t *testing.T) {
	s, files := draftsServer(t, "draft")
	raw := files["data/invoices/INV-0000000003.json"]
	mustWriteFile(t, filepath.Join("data", "invoices", "INV-0000000003.json"), string(raw))
	mustWriteFile(t, filepath.Join("data", "invoices", "INV-0000000004.json"), strings.Replace(string(raw), "INV-0000000003", "INV-0000000004", 1))
	body := uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "").Body.String()
	if !strings.Contains(body, `href="/invoicing/drafts/INV-0000000004?delete=1#delete"`) {
		t.Error("the latest draft has no delete button")
	}
	if strings.Contains(body, `href="/invoicing/drafts/INV-0000000003?delete=1#delete"`) || !strings.Contains(body, "Delete draft INV-0000000003 (not possible") {
		t.Error("a draft with a later invoice offers deleting")
	}
	if !strings.Contains(body, `action="/invoicing/duplicate/INV-0000000003"`) {
		t.Error("an invoice in the list has no duplicate button")
	}
	if !strings.Contains(body, `href="/invoicing/drafts/INV-0000000003?issue=1#issue"`) {
		t.Error("a draft in the list has no issue button")
	}
}

func TestDuplicatingAnInvoiceCommitsTheNextDraftAndOpensIt(t *testing.T) {
	s, files := draftsServer(t, "issued", "an old doubt")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/duplicate/INV-0000000003", "admin", nil, "")
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/invoicing/drafts/INV-0000000004" {
		t.Fatalf("POST duplicate = %d %s", w.Code, w.Body)
	}
	if len(githubPuts) != 1 || githubPuts[0].Path != "data/invoices/INV-0000000004.json" || githubPuts[0].Message != "invoices: draft INV-0000000004 as a copy of INV-0000000003" {
		t.Fatalf("puts = %+v", githubPuts)
	}
	var copied invoice.InvoiceJson
	if err := json.Unmarshal(files["data/invoices/INV-0000000004.json"], &copied); err != nil {
		t.Fatal(err)
	}
	if copied.Status != invoice.InvoiceJsonStatusDraft || copied.Doubts != nil || copied.Recipient.Number != 2 || len(copied.Lines) == 0 {
		t.Errorf("the copy = %s, doubts %v, client %d, %d lines", copied.Status, copied.Doubts, copied.Recipient.Number, len(copied.Lines))
	}
}

func TestOnlyTheAdminDuplicates(t *testing.T) {
	s, _ := draftsServer(t, "issued")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/duplicate/INV-0000000003", "readonly", nil, "")
	if w.Code != http.StatusForbidden || len(githubPuts) != 0 {
		t.Errorf("POST duplicate as readonly = %d, puts %+v", w.Code, githubPuts)
	}
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/duplicate/INV-0000000009", "admin", nil, ""); w.Code != http.StatusNotFound {
		t.Errorf("duplicating a missing invoice = %d", w.Code)
	}
}

func TestIssuingADraftCommitsItAsIssued(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	page := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003?issue=1", "admin", nil, "").Body.String()
	if !strings.Contains(page, `action="/invoicing/drafts/INV-0000000003/issue"`) || len(githubPuts) != 0 {
		t.Fatalf("the confirmation page lacks the issue form, or already wrote: %+v", githubPuts)
	}
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/issue", "admin", shaForm("basesha"), formType)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/invoicing" {
		t.Fatalf("POST issue = %d %s", w.Code, w.Body)
	}
	var issued invoice.InvoiceJson
	if len(githubPuts) != 1 || json.Unmarshal([]byte(githubPuts[0].Body), &issued) != nil || issued.Status != invoice.InvoiceJsonStatusIssued || githubPuts[0].Message != "invoices: issue INV-0000000003" {
		t.Errorf("puts = %+v", githubPuts)
	}
}

func TestADraftWithOpenDoubtsIsNotIssued(t *testing.T) {
	s, _ := draftsServer(t, "draft", "was it 7 h?")
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/issue", "admin", shaForm("basesha"), formType)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "Settle the doubts first") || len(githubPuts) != 0 {
		t.Errorf("POST issue = %d, puts %+v", w.Code, githubPuts)
	}
}

func TestOnlyTheAdminIssuesAFreshDraft(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/issue", "readonly", shaForm("basesha"), formType); w.Code != http.StatusForbidden {
		t.Errorf("POST issue as readonly = %d", w.Code)
	}
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/issue", "admin", shaForm("oldersha"), formType); w.Code != http.StatusConflict {
		t.Errorf("POST issue on a stale page = %d", w.Code)
	}
	if len(githubPuts) != 0 {
		t.Errorf("puts = %+v", githubPuts)
	}
}

func TestTheInvoiceListSaysWhenTheDataRepoIsAheadOfTheDeployment(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	before := buildinfo.Data
	t.Cleanup(func() { buildinfo.Data = before })
	buildinfo.Data.Commit = "deployedsha"
	githubAhead = 2
	if body := uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "").Body.String(); !strings.Contains(body, "The data repo has 2 commits this list does not show yet") {
		t.Error("the list does not say the deployment is behind")
	}
	githubAhead = 0
	s.undeployed = undeployedCache{}
	if body := uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "").Body.String(); strings.Contains(body, "this list does not show yet") {
		t.Error("the list warns while the deployment is current")
	}
}

func listAfter(t *testing.T, s *server, after *httptest.ResponseRecorder) (*httptest.ResponseRecorder, []*http.Cookie) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/invoicing", nil)
	encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewSession("octocat", "admin", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	for _, c := range after.Result().Cookies() {
		if c.MaxAge >= 0 {
			r.AddCookie(c)
		}
	}
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, r)
	return w, w.Result().Cookies()
}

func TestTheDeletedNoticeShowsOnceAndNotOnAReload(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	deleted := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/delete", "admin", shaForm("basesha"), formType)
	list, cleared := listAfter(t, s, deleted)
	if !strings.Contains(list.Body.String(), "INV-0000000003 is deleted in the data repo") {
		t.Fatal("the list right after deleting does not say so")
	}
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Errorf("the notice was not cleared: %+v", cleared)
	}
	reload, _ := listAfter(t, s, httptest.NewRecorder())
	if strings.Contains(reload.Body.String(), "is deleted in the data repo") {
		t.Error("a reload repeats the notice")
	}
	if strings.Contains(uploadsRequest(t, s, http.MethodGet, "/invoicing?deleted=INV-0000000003", "admin", nil, "").Body.String(), "is deleted in the data repo") {
		t.Error("an old address with ?deleted= still shows the notice")
	}
}

func TestADraftIssuedInTheRepoLosesItsDraftActionsBeforeTheDeploy(t *testing.T) {
	s, files := draftsServer(t, "draft")
	mustWriteFile(t, filepath.Join("data", "invoices", "INV-0000000003.json"), string(files["data/invoices/INV-0000000003.json"]))
	issued := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/issue", "admin", shaForm("basesha"), formType)
	if issued.Code != http.StatusSeeOther {
		t.Fatalf("POST issue = %d %s", issued.Code, issued.Body)
	}
	files["data/invoices/INV-0000000003.json"] = []byte(githubPuts[0].Body)
	before := buildinfo.Data
	t.Cleanup(func() { buildinfo.Data = before })
	buildinfo.Data.Commit = "deployedsha"
	githubAhead = 1

	body := uploadsRequest(t, s, http.MethodGet, "/invoicing", "admin", nil, "").Body.String()
	if !strings.Contains(body, "issued · not deployed yet") {
		t.Error("the row does not say the draft is issued already")
	}
	for _, gone := range []string{`href="/invoicing/drafts/INV-0000000003"`, `href="/invoicing/drafts/INV-0000000003?issue=1#issue"`, `href="/invoicing/drafts/INV-0000000003?delete=1#delete"`} {
		if strings.Contains(body, gone) {
			t.Errorf("the issued draft still offers %s", gone)
		}
	}
}

func TestTheDraftPageShowsAndSavesEachLinesUnit(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	page := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "")
	if !strings.Contains(page.Body.String(), `name="unit-0" value="hrs"`) {
		t.Errorf("the page does not show the line's unit")
	}
	form := url.Values{
		"sha": {"basesha"}, "title": {"Example Project / December 2026"},
		"issue_date": {"2026-12-01"}, "due_date": {"2026-12-15"},
		"description-0": {"Zugticket"}, "hours-0": {"1"}, "unit-0": {"Stk."}, "rate-0": {"89,40"},
	}
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", strings.NewReader(form.Encode()), formType)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("POST = %d %s", w.Code, w.Body)
	}
	var saved invoice.InvoiceJson
	json.Unmarshal([]byte(githubPuts[0].Body), &saved)
	if l := saved.Lines[0]; l.Unit == nil || *l.Unit != "Stk." || *l.Quantity != 100 || *l.UnitPrice != 8940 {
		t.Errorf("saved line %+v", l)
	}
}

func TestChoosingAnotherClientRebuildsTheDraftUnderItsNumberAndSettlesTheProposal(t *testing.T) {
	s, files := draftsServer(t, "draft", "The sheet names no client; Musterfirma GmbH is only the closest match. Check the client.", "the total's 3 could be an 8")
	page := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "")
	if !strings.Contains(page.Body.String(), `<option value="2" selected>Musterfirma GmbH</option>`) {
		t.Errorf("the page offers no client choice:\n%s", page.Body)
	}
	_ = files
	form := url.Values{"sha": {"basesha"}, "recipient": {"1"}}
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/client", "admin", strings.NewReader(form.Encode()), formType)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("POST = %d %s", w.Code, w.Body)
	}
	var saved invoice.InvoiceJson
	json.Unmarshal([]byte(githubPuts[0].Body), &saved)
	if saved.Number != "INV-0000000003" || saved.Recipient.Number != 1 || saved.Title != "Example Project / January 2026" || saved.Status != invoice.InvoiceJsonStatusDraft {
		t.Errorf("saved %s for %d titled %q", saved.Number, saved.Recipient.Number, saved.Title)
	}
	doubts := strings.Join(saved.Doubts, " | ")
	if strings.Contains(doubts, "closest match") || !strings.Contains(doubts, "the total's 3 could be an 8") || !strings.Contains(doubts, "spread the 136.00 h") {
		t.Errorf("doubts %s", doubts)
	}
	if !strings.Contains(githubPuts[0].Message, "for client 1") {
		t.Errorf("message %q", githubPuts[0].Message)
	}
}

func withUndeployedCommits(t *testing.T, s *server, count int) {
	t.Helper()
	before := buildinfo.Data
	t.Cleanup(func() { buildinfo.Data = before; githubAhead = 0 })
	buildinfo.Data.Commit = "deployedsha"
	githubAhead = count
	s.undeployed = undeployedCache{}
}

func TestADraftPageLocksWhileTheDataRepoIsAheadOfTheDeployment(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	s.llm, _ = sequenceParserStub(t, travelAdded)
	withUndeployedCommits(t, s, 2)
	body := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "").Body.String()
	for _, want := range []string{"data-draft-deploying", "has 2 commits the app has not deployed yet", `<textarea name="instruction" class="ts-input" rows="3" maxlength="2000" disabled`, `<button type="submit" class="btn btn-primary" disabled>Save`} {
		if !strings.Contains(body, want) {
			t.Errorf("the locked page lacks %q", want)
		}
	}
	for _, gone := range []string{`name="hours-0" value="136.00" class="ts-input ts-number">`, "?issue=1#issue", "?delete=1#delete"} {
		if strings.Contains(body, gone) {
			t.Errorf("the locked page still offers %q", gone)
		}
	}
}

func TestAWriteWhileTheDataRepoIsAheadOfTheDeploymentIsRefusedAndKeepsTheInstruction(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	withUndeployedCommits(t, s, 1)
	w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askForm("basesha", "add travel costs"), formType)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "still working on the latest changes") || !strings.Contains(w.Body.String(), "add travel costs") {
		t.Errorf("POST ask = %d %s", w.Code, w.Body)
	}
	if save := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", draftForm("basesha", "140"), formType); save.Code != http.StatusConflict {
		t.Errorf("POST save = %d", save.Code)
	}
	if len(*prompts) != 0 || len(githubPuts) != 0 {
		t.Errorf("a locked draft reached the model (%d) or the repo (%d)", len(*prompts), len(githubPuts))
	}
}

func TestTheDraftPageLocksRightAfterItsOwnCommit(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	withUndeployedCommits(t, s, 0)
	if body := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "").Body.String(); strings.Contains(body, "data-draft-deploying") {
		t.Fatal("the page is locked while the deployment is current")
	}
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003", "admin", draftForm("basesha", "140"), formType); w.Code != http.StatusSeeOther {
		t.Fatalf("POST save = %d %s", w.Code, w.Body)
	}
	githubAhead = 1
	if body := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003?saved=1", "admin", nil, "").Body.String(); !strings.Contains(body, "data-draft-deploying") {
		t.Error("the page after saving is not locked: the cached deployment state outlived the commit")
	}
}

func TestAnAnswerThatChangesNothingCommitsNothingEvenWhenItsLinesDiffer(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	unchanged := strings.Replace(travelAdded, `"message":"Added the travel costs."`, `"changed":false,"message":"I changed nothing: client and language are not mine to change."`, 1)
	s.llm, _ = sequenceParserStub(t, unchanged)
	posted, w := askAndFollow(t, s, askForm("basesha", "this is a Bulgarian client"))
	if posted.Code != http.StatusSeeOther || !strings.Contains(w.Body.String(), "I changed nothing") || !strings.Contains(w.Body.String(), "this is a Bulgarian client</textarea>") {
		t.Fatalf("POST ask = %d, then %s", posted.Code, w.Body)
	}
	if len(githubPuts) != 0 {
		t.Errorf("an answer saying it changed nothing was committed: %+v", githubPuts)
	}
}

func draftKeepsATimesheet(t *testing.T, s *server, files map[string][]byte) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(files["data/invoices/INV-0000000003.json"], &doc); err != nil {
		t.Fatal(err)
	}
	doc["timesheet"] = map[string]any{"bucket": "inbound-bucket", "key": "mail/ses-7", "name": "november.pdf", "kept_until": time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")}
	files["data/invoices/INV-0000000003.json"], _ = json.MarshalIndent(doc, "", "  ")
	stored := map[string][]byte{"inbound-bucket/mail/ses-7": []byte(mailWithAttachment("november.pdf", "%PDF-1.4 expenses: train 89.40"))}
	s.inbound = &inboundDesk{taken: map[string]bool{}, fetch: func(_ context.Context, bucket, key string) ([]byte, error) {
		raw, ok := stored[bucket+"/"+key]
		if !ok {
			return nil, fmt.Errorf("no object %s/%s", bucket, key)
		}
		return raw, nil
	}}
}

func TestAnInstructionSeesTheTimesheetTheDraftWasMadeFrom(t *testing.T) {
	s, files := draftsServer(t, "draft")
	draftKeepsATimesheet(t, s, files)
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askForm("basesha", "add the expenses from the sheet"), formType); w.Code != http.StatusSeeOther {
		t.Fatalf("POST ask = %d %s", w.Code, w.Body)
	}
	sheet := base64.StdEncoding.EncodeToString([]byte("%PDF-1.4 expenses: train 89.40"))
	if len(*prompts) != 1 || !strings.Contains((*prompts)[0], sheet) || !strings.Contains((*prompts)[0], "Attached: november.pdf") {
		t.Errorf("the model did not get the timesheet: %v", *prompts)
	}
}

func TestAnInstructionOnADraftWithoutATimesheetSaysSo(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askForm("basesha", "add the expenses from the sheet"), formType)
	if len(*prompts) != 1 || !strings.Contains((*prompts)[0], "No timesheet is attached") {
		t.Errorf("the model was not told there is no sheet: %v", *prompts)
	}
}

func askWithEdits(sha, hours, instruction string) *strings.Reader {
	form := url.Values{
		"sha": {sha}, "title": {"Example Project / December 2026"},
		"issue_date": {"2026-12-01"}, "due_date": {"2026-12-15"},
		"description-0": {"Entwicklung"}, "hours-0": {hours}, "rate-0": {"75.00"},
		"instruction": {instruction},
	}
	return strings.NewReader(form.Encode())
}

func TestAnInstructionStartsFromTheUnsavedEditsOnThePage(t *testing.T) {
	s, _ := draftsServer(t, "draft", "the total's 3 could be an 8")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	if w := uploadsRequest(t, s, http.MethodPost, "/invoicing/drafts/INV-0000000003/ask", "admin", askWithEdits("basesha", "141,5", "add travel costs, 1 × 240"), formType); w.Code != http.StatusSeeOther {
		t.Fatalf("POST ask = %d %s", w.Code, w.Body)
	}
	if len(*prompts) != 1 || !strings.Contains((*prompts)[0], `141.5`) || !strings.Contains((*prompts)[0], "Example Project / December 2026") {
		t.Errorf("the model did not get the edits made on the page: %v", *prompts)
	}
}

func TestEditsOnThePageAreCommittedEvenWhenTheModelChangesNothing(t *testing.T) {
	s, _ := draftsServer(t, "draft", "the total's 3 could be an 8")
	unchanged := strings.Replace(travelAdded, `"message":"Added the travel costs."`, `"changed":false,"message":"There is no sheet to take expenses from."`, 1)
	s.llm, _ = sequenceParserStub(t, unchanged)
	posted, w := askAndFollow(t, s, askWithEdits("basesha", "141,5", "add the expenses from the sheet"))
	if posted.Code != http.StatusSeeOther || !strings.Contains(w.Body.String(), "There is no sheet") {
		t.Fatalf("POST ask = %d, then %s", posted.Code, w.Body)
	}
	if len(githubPuts) != 1 {
		t.Fatalf("puts = %+v, want the page's edits committed", githubPuts)
	}
	var saved invoice.InvoiceJson
	if err := json.Unmarshal([]byte(githubPuts[0].Body), &saved); err != nil {
		t.Fatal(err)
	}
	if *saved.Lines[0].Quantity != 14150 || saved.Title != "Example Project / December 2026" || len(saved.Doubts) != 1 {
		t.Errorf("saved %q, %d hundredths, doubts %v", saved.Title, *saved.Lines[0].Quantity, saved.Doubts)
	}
}

func TestTheAskBoxSendsTheEditFormAlong(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	s.llm, _ = sequenceParserStub(t, travelAdded)
	body := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "").Body.String()
	form := body[strings.Index(body, `id="draft-edit"`):strings.Index(body, "</form>\n  </section>")]
	for _, want := range []string{`<textarea name="instruction"`, `formaction="/invoicing/drafts/INV-0000000003/ask"`, `class="btn btn-danger" href="/invoicing/drafts/INV-0000000003?delete=1#delete"`} {
		if !strings.Contains(form, want) {
			t.Errorf("the draft form lacks %q", want)
		}
	}
	if strings.Index(form, "Save — commit the draft") > strings.Index(form, `formaction="/invoicing/drafts/INV-0000000003/ask"`) {
		t.Error("Ask comes before Save, so Enter in a field would ask instead of saving")
	}
}

func TestReloadingAfterAskShowsTheAnswerOnceAndSendsNothing(t *testing.T) {
	s, _ := draftsServer(t, "draft")
	var prompts *[]string
	s.llm, prompts = sequenceParserStub(t, travelAdded)
	posted, page := askAndFollow(t, s, askForm("basesha", "add travel costs, 1 × 240"))
	if !strings.Contains(page.Body.String(), "Added the travel costs.") {
		t.Fatalf("the page after Ask lacks the answer: %d %s", posted.Code, page.Body)
	}
	cleared := page.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Errorf("the answer was not cleared after showing: %+v", cleared)
	}
	reload := uploadsRequest(t, s, http.MethodGet, posted.Header().Get("Location"), "admin", nil, "")
	if strings.Contains(reload.Body.String(), "Added the travel costs.") || len(*prompts) != 1 {
		t.Errorf("a reload repeated the answer or asked again (%d prompts)", len(*prompts))
	}
}
