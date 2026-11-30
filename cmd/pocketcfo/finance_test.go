package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	financeconfig "github.com/titaniumcoder/pocket-cfo/internal/finance/config"
	"github.com/titaniumcoder/pocket-cfo/internal/finance/tracker"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/recipient"
	"github.com/titaniumcoder/pocket-cfo/internal/users"
)

// newFinanceTestServer builds a server with a real (network-free) Tracker:
// recipients/invoices dirs exist but are empty. The HTTP client's transport
// answers the holidays API with an empty (but valid) result instead of
// reaching the real openholidaysapi.org - Toggl stays nil (no credentials
// configured), so it never makes a request at all; anything unexpected
// fails the test outright rather than silently hitting the network.
func newFinanceTestServer(t *testing.T) *server {
	t.Helper()
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)

	noNetwork := &http.Client{Transport: oauthRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Host, "openholidaysapi.org") {
			return jsonResp(http.StatusOK, `[]`), nil
		}
		t.Fatalf("unexpected request in a network-free finance test: %s %s", r.Method, r.URL)
		return nil, nil
	})}

	return &server{
		cfg:        config{env: "prod", sessionSecret: "test-secret"},
		httpClient: noNetwork,
		tracker:    buildTracker(financeconfig.Config{}, nil, noNetwork, "data"),
	}
}

func readOnlyRequest(t *testing.T, s *server, path string, parts []string) *http.Request {
	t.Helper()
	encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewReadOnlySession("someone@example.com", parts, time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	return r
}

// TestBuildInvoicedFacts_LinkedRecipientProducesClientScopedFact confirms an
// issued invoice for a recipient with tracking_client_id set becomes a fact
// scoped to that Toggl client, carrying the invoice's own Number through.
func TestBuildInvoicedFacts_LinkedRecipientProducesClientScopedFact(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)

	clientID := 424242
	writeJSON(t, recipientsDir+"/0001.json", recipient.RecipientJson{
		Number: 1, LegalName: "Alice Ltd", Email: "alice@example.com", IsBusiness: true,
		Language: recipient.RecipientJsonLanguageDe, PaymentTermsDays: 14,
		Address:          recipient.Address{Line1: "Street 1", PostalCode: "1000", City: "Vienna", CountryCode: "AT"},
		TrackingClientId: &clientID,
	})
	writeJSON(t, invoicesDir+"/INV-0000000001.json", invoiceFixture("INV-0000000001", 1, invoice.InvoiceJsonStatusIssued))

	facts, _, err := buildInvoicedFacts()
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 {
		t.Fatalf("facts = %+v, want exactly 1", facts)
	}
	if facts[0].Number != "INV-0000000001" {
		t.Errorf("Number = %q, want INV-0000000001", facts[0].Number)
	}
	if facts[0].ClientID != clientID {
		t.Errorf("ClientID = %d, want %d", facts[0].ClientID, clientID)
	}
}

// TestBuildInvoicedFacts_UnlinkedRecipientStillProducesAFact: an invoice for
// a recipient with no tracking_client_id (or, identically, no matching
// recipient file at all — covered here since the fixture has no recipients
// directory entries) must still produce a fact, so it still counts as income
// without silently vanishing.
func TestBuildInvoicedFacts_UnlinkedRecipientStillProducesUnscopedFact(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)

	writeJSON(t, invoicesDir+"/INV-0000000001.json", invoiceFixture("INV-0000000001", 1, invoice.InvoiceJsonStatusIssued))

	facts, _, err := buildInvoicedFacts()
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 {
		t.Fatalf("facts = %+v, want exactly 1", facts)
	}
}

// TestBuildInvoicedFacts_CarriesTrackingUntil: a written-down
// tracking_until travels with the fact, so the day-precise coverage of a
// biweekly invoice reaches the frontier.
func TestBuildInvoicedFacts_CarriesTrackingUntil(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)
	inv := invoiceFixture("INV-0000000001", 1, invoice.InvoiceJsonStatusIssued)
	until := mustDate("2026-08-10")
	inv.TrackingUntil = &until
	writeJSON(t, invoicesDir+"/INV-0000000001.json", inv)

	facts, _, err := buildInvoicedFacts()
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 {
		t.Fatalf("facts = %+v, want exactly 1", facts)
	}
	if !facts[0].TrackingUntil.Equal(mustDate("2026-08-10").Time) {
		t.Errorf("TrackingUntil = %v, want 2026-08-10", facts[0].TrackingUntil)
	}
}

// TestBuildInvoicedFacts_DraftInvoicesSkipped confirms drafts still never
// become facts.
func TestBuildInvoicedFacts_DraftInvoicesSkipped(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)

	writeJSON(t, invoicesDir+"/INV-0000000002.json", invoiceFixture("INV-0000000002", 1, invoice.InvoiceJsonStatusDraft))

	facts, _, err := buildInvoicedFacts()
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 0 {
		t.Errorf("facts = %+v, want none (draft invoices aren't real yet)", facts)
	}
}

// TestFillInvoiceLinks_GatedOnInvoicingRights confirms invoice PDF links are
// only filled in when the viewing session has invoicing rights — a
// finance-only viewer keeps each invoice's bare number/amount (fair
// information for them to have) but gets no URL to the PDF itself.
func TestFillInvoiceLinks_GatedOnInvoicingRights(t *testing.T) {
	withoutRights := []tracker.InvoicedRow{{Number: "INV-0000000001", AmountCents: 500000}}
	fillInvoiceLinks(withoutRights, false)
	if withoutRights[0].URL != "" {
		t.Errorf("URL = %q, want empty when showInvoicingLink is false", withoutRights[0].URL)
	}

	withRights := []tracker.InvoicedRow{{Number: "INV-0000000001", AmountCents: 500000}}
	fillInvoiceLinks(withRights, true)
	if want := "/invoicing/invoices/INV-0000000001.pdf"; withRights[0].URL != want {
		t.Errorf("URL = %q, want %q", withRights[0].URL, want)
	}
}

// TestFillInvoiceLinks_LeavesTheEstimateUnlinked: an estimated invoice has
// no PDF to link, however broad the viewer's invoicing rights.
func TestFillInvoiceLinks_LeavesTheEstimateUnlinked(t *testing.T) {
	rows := []tracker.InvoicedRow{
		{Number: "INV-0000000001", AmountCents: 500000},
		{Estimated: true, WorkedMonth: "October 2026", AmountCents: 990000},
	}
	fillInvoiceLinks(rows, true)
	if rows[1].URL != "" {
		t.Errorf("estimate URL = %q, want empty", rows[1].URL)
	}
	if rows[0].URL == "" {
		t.Error("the real invoice must keep its link")
	}
}

func TestFinanceSession_InvoicingOnlyRedirectsToInvoicing(t *testing.T) {
	s := &server{cfg: config{env: "prod", sessionSecret: "test-secret"}}
	r := readOnlyRequest(t, s, "/", []string{users.PartInvoicing})
	w := httptest.NewRecorder()

	_, ok := s.financeSession(w, r)
	if ok {
		t.Fatal("want ok=false for an invoicing-only session on a finance route")
	}
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/invoicing" {
		t.Errorf("want redirect to /invoicing, got %d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestFinanceSession_FinanceOnlyPasses(t *testing.T) {
	s := &server{cfg: config{env: "prod", sessionSecret: "test-secret"}}
	r := readOnlyRequest(t, s, "/", []string{users.PartFinance})
	w := httptest.NewRecorder()

	sess, ok := s.financeSession(w, r)
	if !ok {
		t.Fatalf("want ok=true for a finance-scoped session, got response %d", w.Code)
	}
	if sess.Login != "someone@example.com" {
		t.Errorf("Login = %q, want someone@example.com", sess.Login)
	}
}

func TestFinanceSession_NoPartsIsForbidden(t *testing.T) {
	s := &server{cfg: config{env: "prod", sessionSecret: "test-secret"}}
	r := readOnlyRequest(t, s, "/", nil)
	w := httptest.NewRecorder()

	if _, ok := s.financeSession(w, r); ok {
		t.Fatal("want ok=false for a session with no parts at all")
	}
	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
}

func TestFinanceSession_UnauthenticatedShowsLogin(t *testing.T) {
	s := &server{cfg: config{env: "prod", sessionSecret: "test-secret"}}
	r := httptest.NewRequest(http.MethodGet, "/", nil) // no cookie
	w := httptest.NewRecorder()

	if _, ok := s.financeSession(w, r); ok {
		t.Fatal("want ok=false with no session at all")
	}
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (the login page itself)", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Pocket CFO") {
		t.Error("want the login page body, got something else")
	}
}

// TestLoginPageOffersEmailWhenUsersExist is the regression test for a real
// bug: financeSession passed showEmailLogin=false unconditionally, so the
// "Continue with email" option never appeared on the start page at all —
// email login was unreachable no matter what users.json said. The option
// still hides when nobody is listed, since it could only dead-end there.
func TestLoginPageOffersEmailWhenUsersExist(t *testing.T) {
	s := &server{cfg: config{env: "prod", sessionSecret: "test-secret"}}
	t.Chdir(t.TempDir())
	mustMkdirAll(t, filepath.Dir(usersFile))

	render := func() string {
		r := httptest.NewRequest(http.MethodGet, "/", nil) // no cookie
		w := httptest.NewRecorder()
		s.financeSession(w, r)
		return w.Body.String()
	}

	mustWriteFile(t, usersFile, `{"users":[]}`)
	if body := render(); strings.Contains(body, "/auth/email") {
		t.Error("with nobody listed in users.json, the email option must stay hidden")
	}

	mustWriteFile(t, usersFile, `{"users":[{"email":"person@example.com","parts":["finance"]}]}`)
	body := render()
	if !strings.Contains(body, `href="/auth/email"`) {
		t.Errorf("with a listed user, the login page must offer email login; got: %s", body)
	}
	if !strings.Contains(body, `href="/auth/login"`) {
		t.Error("the GitHub option must still be there too")
	}
}

func TestHandleIndex_FinanceOnlyRedirectsToRoot(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	r := readOnlyRequest(t, s, "/invoicing", []string{users.PartFinance})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusFound || w.Header().Get("Location") != "/" {
		t.Errorf("want redirect to /, got %d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestHandleIndex_NoPartsIsForbidden(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	r := readOnlyRequest(t, s, "/invoicing", nil)
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
}

func TestFinanceCurrentMonth_RendersForAuthorizedSession(t *testing.T) {
	s := newFinanceTestServer(t)
	r := readOnlyRequest(t, s, "/", []string{users.PartFinance})
	w := httptest.NewRecorder()

	s.financeCurrentMonth(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Pocket CFO") {
		t.Error("want the finance dashboard body")
	}
}

// TestFinanceCurrentMonth_SinglePartSessionHasNoNav confirms the shared
// header offers no page links when this session has nowhere else to go —
// a menu whose only entry is the page you're already on is pointless
// chrome. The nav element itself stays, since it carries Logout.
func TestFinanceCurrentMonth_SinglePartSessionHasNoNav(t *testing.T) {
	s := newFinanceTestServer(t)
	r := readOnlyRequest(t, s, "/", []string{users.PartFinance})
	w := httptest.NewRecorder()

	s.financeCurrentMonth(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if links := navLinks(w.Body.String()); links != 0 {
		t.Errorf("finance-only session has nowhere else to go — want no page menu, got %d links", links)
	}
	if !strings.Contains(w.Body.String(), `action="/auth/logout"`) {
		t.Error("logging out must stay possible even without a page menu")
	}
}

// navLinks counts the page links in the header menu. The menu is omitted
// entirely when there is nowhere to navigate, so a missing nav counts as
// zero rather than failing — logging out lives in the header proper, not
// in the menu.
func navLinks(body string) int {
	start := strings.Index(body, `<nav class="topnav">`)
	if start < 0 {
		return 0
	}
	nav := body[start:]
	return strings.Count(nav[:strings.Index(nav, "</nav>")], "<a")
}

// TestFinanceCurrentMonth_BothPartsSessionShowsInvoicingNavButNotInfo
// confirms a readonly session with both finance and invoicing access sees
// the Invoicing link (something to navigate to), but never an Info link —
// /info is authorized()-only, and a readonly session must never even see a
// link to a page it can't reach.
func TestFinanceCurrentMonth_BothPartsSessionShowsInvoicingNavButNotInfo(t *testing.T) {
	s := newFinanceTestServer(t)
	r := readOnlyRequest(t, s, "/", []string{users.PartFinance, users.PartInvoicing})
	w := httptest.NewRecorder()

	s.financeCurrentMonth(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `>Invoicing</a>`) {
		t.Error("a session with both parts should see the Invoicing nav link")
	}
	if strings.Contains(body, `>Info</a>`) {
		t.Error("a readonly session must never see the Info nav link")
	}
}

func TestFinanceYear_InvalidYearRedirects(t *testing.T) {
	s := newFinanceTestServer(t)
	r := readOnlyRequest(t, s, "/1900", []string{users.PartFinance})
	r.SetPathValue("year", "1900")
	w := httptest.NewRecorder()

	s.financeYear(w, r)

	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Errorf("want redirect to / for an out-of-range year, got %d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestFinanceMonth_ValidYearMonthRenders(t *testing.T) {
	s := newFinanceTestServer(t)
	now := time.Now()
	r := readOnlyRequest(t, s, "/", []string{users.PartFinance})
	r.SetPathValue("year", strconv.Itoa(now.Year()))
	r.SetPathValue("month", strconv.Itoa(int(now.Month())))
	w := httptest.NewRecorder()

	s.financeMonth(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
}

func TestMinimalFor(t *testing.T) {
	off := httptest.NewRequest(http.MethodGet, "/", nil)
	if minimalFor(off) {
		t.Error("minimalFor = true with no cookie")
	}

	on := httptest.NewRequest(http.MethodGet, "/", nil)
	on.AddCookie(&http.Cookie{Name: minimalCookie, Value: "1"})
	if !minimalFor(on) {
		t.Error("minimalFor = false with the cookie set")
	}

	cleared := httptest.NewRequest(http.MethodGet, "/", nil)
	cleared.AddCookie(&http.Cookie{Name: minimalCookie, Value: ""})
	if minimalFor(cleared) {
		t.Error("minimalFor = true with the cookie cleared")
	}
}

func TestStateChangingEndpointsDoNotActOnGET(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{"/refresh", "/minimal", "/minimal?return=%2F"} {
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		for _, c := range w.Result().Cookies() {
			if c.Name == minimalCookie {
				t.Errorf("GET %s set the minimal cookie", path)
			}
		}
	}

	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/minimal", nil))
	if w.Header().Get("Location") == "/" && w.Code == http.StatusSeeOther {
		t.Error("a GET was answered by the toggle handler")
	}
}

func TestBackTo(t *testing.T) {
	tests := map[string]string{
		"/2026/8":            "/2026/8",
		"":                   "/",
		"https://evil.test/": "/",
		"//evil.test/":       "/",
	}
	for in, want := range tests {
		r := httptest.NewRequest(http.MethodPost, "/refresh?return="+url.QueryEscape(in), nil)
		if got := backTo(r); got != want {
			t.Errorf("backTo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHandleInvoicePDF_ServesExistingFile(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing/invoices/INV-0000000001.pdf", []string{users.PartInvoicing})
	r.SetPathValue("file", "INV-0000000001.pdf")
	w := httptest.NewRecorder()

	s.handleInvoicePDF(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if w.Body.String() != "pdf-1" {
		t.Errorf("body = %q, want pdf-1", w.Body.String())
	}
}

func TestHandleInvoicePDF_RejectsPathTraversal(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing/invoices/traversal.pdf", []string{users.PartInvoicing})
	r.SetPathValue("file", "../secret.pdf")
	w := httptest.NewRecorder()

	s.handleInvoicePDF(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 for a path-traversal attempt", w.Code)
	}
}

func TestHandleInvoicePDF_UnauthenticatedRedirectsToLogin(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	r := httptest.NewRequest(http.MethodGet, "/invoicing/invoices/INV-0000000001.pdf", nil)
	r.SetPathValue("file", "INV-0000000001.pdf")
	w := httptest.NewRecorder()

	s.handleInvoicePDF(w, r)

	if w.Code != http.StatusFound || w.Header().Get("Location") != "/auth/login" {
		t.Errorf("want redirect to /auth/login, got %d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestHandleIndex_AuthorizedRendersInvoicingDashboard(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing", []string{users.PartInvoicing})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	// Unlike the client portal (scoped by a recipient's own token), the
	// admin invoicing dashboard lists every recipient's invoices, including
	// drafts (see stats.LoadInvoices).
	body := w.Body.String()
	for _, number := range []string{"INV-0000000001", "INV-0000000002", "INV-0000000003"} {
		if !strings.Contains(body, number) {
			t.Errorf("%s missing from the invoicing dashboard", number)
		}
	}
}

// TestHandleIndex_DraftRowHasNoStaleBadge: a draft's -DRAFT.pdf is
// re-rendered every run, so "not current" is noise rather than a warning.
func TestHandleIndex_DraftRowHasNoStaleBadge(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing", []string{users.PartInvoicing})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	// writeFixtures lays down two issued invoices and one draft, so exactly
	// the two issued rows carry a badge.
	if got := strings.Count(w.Body.String(), "pdf-status"); got != 2 {
		t.Errorf("found %d pdf-status badges, want 2 — the draft row must have none", got)
	}
}

// TestHandleIndex_InvoicingOnlySessionHasNoNav mirrors
// TestFinanceCurrentMonth_SinglePartSessionHasNoNav on the invoicing side:
// an invoicing-only session has nowhere else to go, so no page links.
func TestHandleIndex_InvoicingOnlySessionHasNoNav(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing", []string{users.PartInvoicing})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if links := navLinks(w.Body.String()); links != 0 {
		t.Errorf("invoicing-only session has nowhere else to go — want no page menu, got %d links", links)
	}
	if !strings.Contains(w.Body.String(), `action="/auth/logout"`) {
		t.Error("logging out must stay possible even without a page menu")
	}
}

// TestHandleIndex_BothPartsSessionShowsFinanceNavButNotInfo is the
// invoicing-side mirror of
// TestFinanceCurrentMonth_BothPartsSessionShowsInvoicingNavButNotInfo.
func TestHandleIndex_BothPartsSessionShowsFinanceNavButNotInfo(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing", []string{users.PartFinance, users.PartInvoicing})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `>Finance</a>`) {
		t.Error("a session with both parts should see the Finance nav link")
	}
	if strings.Contains(body, `>Info</a>`) {
		t.Error("a readonly session must never see the Info nav link")
	}
}

// TestFinanceSpending_AnonymousRedirectsToLogin mirrors handleInfo.
func TestFinanceSpending_AnonymousRedirectsToLogin(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"

	r := httptest.NewRequest(http.MethodGet, "/spending/2026/8", nil)
	w := httptest.NewRecorder()
	s.financeSpending(w, r)

	if w.Code != http.StatusFound || w.Header().Get("Location") != "/auth/login" {
		t.Errorf("want redirect to /auth/login, got %d %q", w.Code, w.Header().Get("Location"))
	}
}

// TestFinanceSpending_ReadOnlyIsForbidden: the drill-down carries statement
// descriptions, so an email-OTP session is refused.
func TestFinanceSpending_ReadOnlyIsForbidden(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"

	r := readOnlyRequest(t, s, "/spending/2026/8", []string{users.PartFinance})
	w := httptest.NewRecorder()
	s.financeSpending(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403 for a readonly session", w.Code)
	}
}

// TestRoutesRegisterWithoutConflict pins the mux shape. ServeMux panics at
// registration when two patterns overlap with neither more specific, so this
// is the only thing that catches a bad route addition before startup.
//
// It calls routes() rather than restating the patterns: an earlier version
// duplicated the list and so happily passed while the real function panicked.
func TestRoutesRegisterWithoutConflict(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("route registration panicked: %v", r)
		}
	}()
	// Both with and without the API, since it registers conditionally.
	newTestClientServer(t).routes()
	withAPI := newTestClientServer(t)
	withAPI.cfg.agentAPIToken = "token"
	withAPI.routes()
}

func TestFinanceMonthSubRejectsAnUnknownAction(t *testing.T) {
	s := newTestClientServer(t)
	r := httptest.NewRequest(http.MethodGet, "/2026/8/nope", nil)
	r.SetPathValue("action", "nope")
	w := httptest.NewRecorder()

	s.financeMonthSub(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 — this pattern catches every stray three-segment path", w.Code)
	}
}

func TestHandleStatic(t *testing.T) {
	s := newTestClientServer(t)
	t.Chdir(t.TempDir())
	mustMkdirAll(t, staticDir)
	mustWriteFile(t, filepath.Join(staticDir, "app.css"), "body{}")

	tests := []struct {
		name, file string
		want       int
	}{
		{"serves a file", "app.css", http.StatusOK},
		{"missing file", "nope.css", http.StatusNotFound},
		{"path separator", "sub/x.css", http.StatusNotFound},
		{"traversal", "../go.mod", http.StatusNotFound},
		{"empty", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/static/x", nil)
			r.SetPathValue("file", tt.file)
			w := httptest.NewRecorder()
			s.handleStatic(w, r)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestAStylesheetIsRevalidatedSoAReleaseRestylesThePage(t *testing.T) {
	s := newTestClientServer(t)
	t.Chdir(t.TempDir())
	mustMkdirAll(t, staticDir)
	mustWriteFile(t, filepath.Join(staticDir, "app.css"), "body{}")
	r := httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
	r.SetPathValue("file", "app.css")
	w := httptest.NewRecorder()
	s.handleStatic(w, r)
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache — a cached app.css hides a release's styling", got)
	}
}

// adminFinanceRequest is authorizedRequest against an arbitrary path: the
// spending page is admin-only, so every menu test below needs a push session.
func adminFinanceRequest(t *testing.T, s *server, path string) *http.Request {
	t.Helper()
	encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewSession("octocat", "push", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	return r
}

// withActuals points the tracker at an actuals directory, which is what makes
// the Spending menu entry appear at all.
func withActuals(s *server, files fstest.MapFS) {
	s.tracker.Actuals = &tracker.Actuals{FS: files}
}

// TestSpendingNav_AdminSeesItInTheMenu: the page is reachable from the menu
// rather than only from a figure on the dashboard, so it can be opened
// without first finding a month that has one.
func TestSpendingNav_AdminSeesItInTheMenu(t *testing.T) {
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})
	w := httptest.NewRecorder()

	s.financeMonth(w, withPathValues(adminFinanceRequest(t, s, "/2026/8"), "2026", "8"))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `href="/2026/8/spending">Spending</a>`) {
		t.Error("the menu should offer Spending for the month being viewed")
	}
}

// TestSpendingNav_HiddenWithoutActuals: an entry leading to a page that can
// never have content is worse than no entry.
func TestSpendingNav_HiddenWithoutActuals(t *testing.T) {
	s := newFinanceTestServer(t)
	s.tracker.Actuals = nil
	w := httptest.NewRecorder()

	s.financeMonth(w, withPathValues(adminFinanceRequest(t, s, "/2026/8"), "2026", "8"))

	if strings.Contains(w.Body.String(), ">Spending</a>") {
		t.Error("no actuals directory configured — the entry should be absent")
	}
}

// TestSpendingNav_HiddenForReadOnly mirrors financeSpending's 403: the menu
// never offers a page the session would be bounced from.
func TestSpendingNav_HiddenForReadOnly(t *testing.T) {
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})
	w := httptest.NewRecorder()

	s.financeMonth(w, withPathValues(readOnlyRequest(t, s, "/2026/8", []string{users.PartFinance}), "2026", "8"))

	if strings.Contains(w.Body.String(), ">Spending</a>") {
		t.Error("a readonly session must never see a link to the drill-down")
	}
}

// TestSpendingNav_YearViewLinksAMonth: the menu target must be a month even
// when the dashboard is showing a year, or the link lands on /2026/0/spending
// and bounces back to the dashboard.
func TestSpendingNav_YearViewLinksAMonth(t *testing.T) {
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})
	r := adminFinanceRequest(t, s, "/2026")
	r.SetPathValue("year", "2026")
	w := httptest.NewRecorder()

	s.financeYear(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), `/0/spending`) {
		t.Error("year view produced a monthless spending URL")
	}
	if !strings.Contains(w.Body.String(), `/spending">Spending</a>`) {
		t.Error("the menu entry is missing in year view")
	}
}

func withPathValues(r *http.Request, year, month string) *http.Request {
	r.SetPathValue("year", year)
	r.SetPathValue("month", month)
	return r
}

// navHref pulls one menu entry's href out of a rendered page.
func navHref(t *testing.T, body, label string) string {
	t.Helper()
	start := strings.Index(body, `<nav class="topnav">`)
	if start < 0 {
		t.Fatal("the page has no menu")
	}
	nav := body[start : start+strings.Index(body[start:], "</nav>")]
	i := strings.Index(nav, ">"+label+"</a>")
	if i < 0 {
		t.Fatalf("no %s entry in the menu: %s", label, nav)
	}
	link := nav[:i]
	open := strings.LastIndex(link, `href="`)
	return strings.ReplaceAll(link[open+len(`href="`):strings.LastIndex(link, `"`)], "&amp;", "&")
}

// TestMenuKeepsTheMonth is the whole point of carrying a period: changing
// page must not also change the month you are reading. Every entry on the
// dashboard for August 2026 has to come back to August 2026.
func TestMenuKeepsTheMonth(t *testing.T) {
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})
	w := httptest.NewRecorder()
	s.financeMonth(w, withPathValues(adminFinanceRequest(t, s, "/2026/8"), "2026", "8"))
	body := w.Body.String()

	for label, want := range map[string]string{
		"Finance":   "/2026/8",
		"Spending":  "/2026/8/spending",
		"Invoicing": "/invoicing?year=2026&month=8",
		"Info":      "/info?year=2026&month=8",
	} {
		if got := navHref(t, body, label); got != want {
			t.Errorf("%s link = %q, want %q", label, got, want)
		}
	}
}

// TestMonthSurvivesARoundTrip: info has no month of its own, so it has to
// carry the one it was reached with — otherwise every visit costs you your
// place.
func TestMonthSurvivesARoundTrip(t *testing.T) {
	tmpl := infoTemplate(t) // before newFinanceTestServer chdirs away from the repo
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})

	w := httptest.NewRecorder()
	s.financeMonth(w, withPathValues(adminFinanceRequest(t, s, "/2026/3"), "2026", "3"))
	viaInfo := navHref(t, w.Body.String(), "Info")
	if viaInfo != "/info?year=2026&month=3" {
		t.Fatalf("Info link = %q", viaInfo)
	}

	s.infoTmpl = tmpl
	w = httptest.NewRecorder()
	s.handleInfo(w, adminFinanceRequest(t, s, viaInfo))
	if w.Code != http.StatusOK {
		t.Fatalf("info status = %d, body: %s", w.Code, w.Body.String())
	}
	if back := navHref(t, w.Body.String(), "Finance"); back != "/2026/3" {
		t.Errorf("Finance link from info = %q, want the month we arrived with", back)
	}
}

// TestYearViewHandsOnTheYear: a year view has no month to keep, so the trip
// back is the year — not January, and not today.
func TestYearViewHandsOnTheYear(t *testing.T) {
	s := newFinanceTestServer(t)
	withActuals(s, fstest.MapFS{})
	r := adminFinanceRequest(t, s, "/2025")
	r.SetPathValue("year", "2025")
	w := httptest.NewRecorder()
	s.financeYear(w, r)
	body := w.Body.String()

	if got := navHref(t, body, "Finance"); got != "/2025" {
		t.Errorf("Finance link = %q, want the year view", got)
	}
	if got := navHref(t, body, "Info"); got != "/info?year=2025" {
		t.Errorf("Info link = %q, want the year alone", got)
	}
	if got := navHref(t, body, "Spending"); !strings.HasPrefix(got, "/2025/") {
		t.Errorf("Spending link = %q, want a month inside the viewed year", got)
	}
}

// TestInvoicingFallsBackToAllForAnEmptyYear: the menu now carries a year that
// may have no invoices in it, and an empty table under a selector with nothing
// highlighted reads as data loss.
func TestInvoicingFallsBackToAllForAnEmptyYear(t *testing.T) {
	s := newTestClientServer(t)
	s.cfg.env = "prod"
	s.cfg.sessionSecret = "test-secret"
	t.Chdir(t.TempDir())
	writeFixtures(t)

	r := readOnlyRequest(t, s, "/invoicing?year=1999&month=4", []string{users.PartFinance, users.PartInvoicing})
	w := httptest.NewRecorder()

	s.handleIndex(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	// 1999 renders no chip of its own, so the tell is that All is selected
	// again and the invoices are back.
	if !strings.Contains(body, `href="/invoicing" class="active"`) {
		t.Error("a year with no invoices should fall back to All")
	}
	if !strings.Contains(body, "INV-0000000001") {
		t.Error("the invoice table is empty; the unknown year was still applied")
	}
}

// infoTemplate resolves templates/info.html absolutely, since the finance
// tests chdir into a fixture directory first.
func infoTemplate(t *testing.T) *template.Template {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return mustPageTemplate(filepath.Join(wd, "..", "..", "templates", "info.html"))
}

// TestBuildInvoicedFacts_CarriesTheUsableOverride: a month written down in
// usable-invoices.json travels with the fact, so the owner's decision about
// when an invoice counts as income reaches the budget.
func TestBuildInvoicedFacts_CarriesTheUsableOverride(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, recipientsDir)
	mustMkdirAll(t, invoicesDir)
	writeJSON(t, invoicesDir+"/INV-0000000001.json", invoiceFixture("INV-0000000001", 1, invoice.InvoiceJsonStatusIssued))
	writeJSON(t, usableInvoicesPath, map[string]any{
		"$schema":   "../schemas/usable-invoices.json",
		"overrides": []map[string]string{{"invoice": "INV-0000000001", "month": "2026-01"}},
	})

	facts, _, err := buildInvoicedFacts()
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 || facts[0].IncomeMonth != "2026-01" {
		t.Fatalf("facts = %+v, want the override month carried", facts)
	}
}

// TestAViewerSeesTheCategoriesButNeverTheDetails: a read-only finance login
// sees the finance page exactly as the owner does, except that nothing
// clicks through to the transaction-level detail — the spending page
// answers 403 and the page renders no detail links — while the same page
// for an owner session carries them.
func TestAViewerSeesTheCategoriesButNeverTheDetails(t *testing.T) {
	s := newFinanceTestServer(t)

	figures := tracker.Figures{Mode: "month", Currency: "€"}
	figures.ShowActuals = true
	figures.SpendingDetailURL = "/finance/2026/10/spending"
	figures.PrivateGroups = []tracker.CategoryGroupView{{
		Name: "Living", PlannedCents: 100000,
		Rows: []tracker.CategoryRow{{
			Name: "Rent", CategoryID: "rent", PlannedCents: 100000, HasActual: true, ActualCents: 95000,
		}},
	}}
	render := func(sess auth.Session) string {
		w := httptest.NewRecorder()
		s.renderFinancePage(w, sess, figures)
		return w.Body.String()
	}

	viewerBody := render(auth.NewReadOnlySession("someone@example.com", []string{users.PartFinance}, time.Hour))
	if !strings.Contains(viewerBody, "Rent") {
		t.Errorf("the viewer must still see the category rows; got:\n%s", viewerBody)
	}
	if strings.Contains(viewerBody, `class="act-link"`) || strings.Contains(viewerBody, "act-link") {
		t.Errorf("the viewer must not get a detail link on the actual amounts:\n%s", viewerBody)
	}
	if strings.Contains(viewerBody, "/spending") {
		t.Errorf("the viewer must not see the spending detail URL anywhere:\n%s", viewerBody)
	}

	ownerBody := render(auth.NewSession("owner", "admin", time.Hour))
	if !strings.Contains(ownerBody, `class="act-link"`) {
		t.Errorf("the owner's actual amounts must link into the detail page:\n%s", ownerBody)
	}
}

// TestTheSpendingDetailPageStaysOwnerOnly: a read-only finance login gets 403
// on the spending page — seeing the categories on the finance page must not
// grow into reading the transactions behind them.
func TestTheSpendingDetailPageStaysOwnerOnly(t *testing.T) {
	s := newFinanceTestServer(t)

	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, readOnlyRequest(t, s, "/2026/10/spending", []string{users.PartFinance}))
	if w.Code != http.StatusForbidden {
		t.Errorf("spending page for a viewer = %d, want 403", w.Code)
	}
}

// TestTheAccountantSeesTheBusinessButNotThePrivate: the accounting part
// grants the finance page in business view — company income, the salary
// cascade, tax — while the private expense ledger, the mistimed notes that
// name private categories and the Summary balance stay off the page. The
// owner still sees everything.
func TestTheAccountantSeesTheBusinessButNotThePrivate(t *testing.T) {
	s := newFinanceTestServer(t)

	figures := tracker.Figures{Mode: "month", Currency: "€"}
	figures.ShowActuals = true
	figures.ShowSummary = true
	figures.BalanceCents = 500
	figures.SpendingDetailURL = ""
	figures.PrivateGroups = []tracker.CategoryGroupView{{
		Name: "Living",
		Rows: []tracker.CategoryRow{{Name: "Rent", CategoryID: "rent"}},
	}}
	figures.FundingPersonal.CompanyGroups = []tracker.CategoryGroupView{{
		Name: "Company costs",
		Rows: []tracker.CategoryRow{{Name: "Accounting software", CategoryID: "software"}},
	}}
	figures.Mistimed = []tracker.MistimedRow{{Name: "Rent", Note: "dated next month"}}
	figures.Months = []tracker.MonthOption{{Num: 10, Name: "October", Untracked: true}}

	render := func(sess auth.Session) string {
		w := httptest.NewRecorder()
		s.renderFinancePage(w, sess, figures)
		return w.Body.String()
	}

	accountant := auth.NewReadOnlySession("accountant@example.com", []string{users.PartAccounting}, time.Hour)
	body := render(accountant)
	for _, want := range []string{"Company income", "Employer social", "Gross salary", "Income tax", "Accounting software"} {
		if !strings.Contains(body, want) {
			t.Errorf("the accountant's page is missing %q", want)
		}
	}
	for _, banned := range []string{"Rent", "Living", "Balance", "mistimed-note", "&bull;"} {
		if strings.Contains(body, banned) {
			t.Errorf("the accountant's page leaks private detail %q:\n%s", banned, body)
		}
	}

	owner := render(auth.NewSession("owner", "admin", time.Hour))
	for _, want := range []string{"Rent", "Balance", "Accounting software"} {
		if !strings.Contains(owner, want) {
			t.Errorf("the owner's page is missing %q", want)
		}
	}
}

// TestAnAccountantSessionReachesTheFinancePageButNotTheSpending: the
// accounting part opens the finance routes and stays locked out of the
// spending detail page.
func TestAnAccountantSessionReachesTheFinancePageButNotTheSpending(t *testing.T) {
	s := newLoginTestServer(t)
	writeUsersList(t, `{"users":[{"email":"accountant@example.com","parts":["accounting","invoicing"]}]}`)

	encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewReadOnlySession("accountant@example.com", []string{users.PartAccounting, users.PartInvoicing}, time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/2026/10", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	w := httptest.NewRecorder()
	sess, ok := s.financeSession(w, r)
	if !ok {
		t.Fatalf("financeSession for an accountant = %d, want ok", w.Code)
	}
	if !sess.HasPart(users.PartAccounting) {
		t.Errorf("parts = %v, want accounting kept", sess.Parts)
	}

	sp := httptest.NewRecorder()
	spReq := httptest.NewRequest(http.MethodGet, "/2026/10/spending", nil)
	spReq.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
	s.routes().ServeHTTP(sp, spReq)
	if sp.Code != http.StatusForbidden {
		t.Errorf("spending page for an accountant = %d, want 403", sp.Code)
	}
}

// TestInvoicePDFsNeedTheInvoicingPart: the PDF files carry every recipient's
// letterhead — the URL must not become a side door around the parts model.
// A parts-less client session that authenticates (its email is a recipient's),
// a finance-only and an accounting-only login are refused; the invoicing part
// and the owner pass.
func TestInvoicePDFsNeedTheInvoicingPart(t *testing.T) {
	s := newLoginTestServer(t)
	writeUsersList(t, `{"users":[
		{"email":"finance@example.com","parts":["finance"]},
		{"email":"accounting@example.com","parts":["accounting"]},
		{"email":"invoicing@example.com","parts":["invoicing"]}
	]}`)
	writeJSON(t, recipientsDir+"/0001.json", recipient.RecipientJson{
		Number: 1, LegalName: "Portal Client", Email: "client@example.com", IsBusiness: true,
		Language: recipient.RecipientJsonLanguageDe,
		Address:  recipient.Address{Line1: "Weg 1", PostalCode: "1000", City: "Wien", CountryCode: "AT"},
	})

	attempts := []struct {
		email string
		parts []string
		want  int
	}{
		{"client@example.com", nil, http.StatusForbidden},
		{"finance@example.com", []string{"finance"}, http.StatusForbidden},
		{"accounting@example.com", []string{"accounting"}, http.StatusForbidden},
		{"invoicing@example.com", []string{"invoicing"}, http.StatusNotFound}, // past auth; no such PDF file
	}
	for _, a := range attempts {
		encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewReadOnlySession(a.email, a.parts, time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodGet, "/invoicing/invoices/INV-0000000001.pdf", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: encoded})
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, r)
		if w.Code != a.want {
			t.Errorf("invoice PDF for %v = %d, want %d", a.parts, w.Code, a.want)
		}
	}

	owner := httptest.NewRequest(http.MethodGet, "/invoicing/invoices/INV-0000000001.pdf", nil)
	ownerEncoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewSession("owner", "admin", time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	owner.AddCookie(&http.Cookie{Name: sessionCookie, Value: ownerEncoded})
	ow := httptest.NewRecorder()
	s.routes().ServeHTTP(ow, owner)
	if ow.Code != http.StatusNotFound {
		t.Errorf("owner invoice PDF = %d, want 404 (past the part gate; the file itself does not exist here)", ow.Code)
	}
}

// TestRefreshIsTheOwners: cache eviction burns the shared Toggl quota, so
// the POST answers 403 for every read-only login — clients, finance and
// accounting viewers — and only the owner's session evicts.
func TestRefreshIsTheOwners(t *testing.T) {
	s := newLoginTestServer(t)
	writeUsersList(t, `{"users":[
		{"email":"accountant@example.com","parts":["accounting"]}
	]}`)

	owner, err := auth.Encode(s.cfg.sessionSecret, auth.NewSession("owner", "admin", time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	post := func(email string, parts []string, cookie string) int {
		r := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		if email != "" {
			encoded, err := auth.Encode(s.cfg.sessionSecret, auth.NewReadOnlySession(email, parts, time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			cookie = encoded
		}
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, r)
		return w.Code
	}

	if got := post("accountant@example.com", []string{"accounting"}, ""); got != http.StatusForbidden {
		t.Errorf("accounting viewer refresh = %d, want 403", got)
	}
	if got := post("", nil, owner); got == http.StatusForbidden {
		t.Errorf("owner refresh = %d, want it to pass the gate", got)
	}
}
