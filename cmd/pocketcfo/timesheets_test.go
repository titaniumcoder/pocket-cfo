package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const timesheetAnswer = `{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30",
	"entries":[{"date":"2026-11-03","description":"Ops","hours":60},{"date":"2026-11-20","description":"Dev","hours":74}],
	"total_hours":136,"doubts":["line 2: the 4 could be a 9"]}`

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
	return waitForStatus(t, s, "parsed", "failed")
}

func TestATimesheetIsReadIntoClientPeriodAndHours(t *testing.T) {
	s := timesheetServer(t, timesheetAnswer, nil)
	meta := uploadTimesheet(t, s, "november.pdf", []byte("%PDF-1.4"))
	if meta.Status != "parsed" || meta.Kind != timesheetKind || meta.Timesheet == nil {
		t.Fatalf("meta = %+v", meta)
	}
	f := meta.Timesheet.Facts
	if f.RecipientNumber != 2 || f.Total() != 13600 || f.EntriesTotal() != 13400 {
		t.Errorf("facts = %+v", f)
	}
	if len(f.Doubts) != 2 {
		t.Errorf("doubts = %v, want the model's own plus the 136 vs 134 mismatch", f.Doubts)
	}

	page := uploadsRequest(t, s, http.MethodGet, "/uploads/"+meta.ID, "admin", nil, "")
	if page.Code != http.StatusOK {
		t.Fatalf("GET /uploads/%s = %d", meta.ID, page.Code)
	}
	for _, want := range []string{"november.pdf", "Musterfirma GmbH (#2)", "2026-11-01", "136.00", "could be a 9", "74.00"} {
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
