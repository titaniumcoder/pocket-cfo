package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func editJSONFile(t *testing.T, path string, edit func(map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	out, _ := json.MarshalIndent(doc, "", "  ")
	mustWriteFile(t, path, string(out))
}

func withKeptTimesheet(t *testing.T, s *server, number string, keptUntil time.Time) {
	t.Helper()
	editJSONFile(t, filepath.Join("data", "invoices", number+".json"), func(inv map[string]any) {
		inv["timesheet"] = map[string]any{"bucket": "inbound-bucket", "key": "mail/ses-7", "name": "november-signed.pdf", "kept_until": keptUntil.Format("2006-01-02")}
	})
	stored := map[string][]byte{"inbound-bucket/mail/ses-7": []byte(mailWithAttachment("november-signed.pdf", "%PDF-1.4 signed"))}
	s.inbound = &inboundDesk{taken: map[string]bool{}, fetch: func(_ context.Context, bucket, key string) ([]byte, error) {
		raw, ok := stored[bucket+"/"+key]
		if !ok {
			return nil, fmt.Errorf("no object %s/%s", bucket, key)
		}
		return raw, nil
	}}
}

func clientWantsTheTimesheet(t *testing.T) {
	t.Helper()
	editJSONFile(t, filepath.Join("data", "recipients", "0002.json"), func(r map[string]any) {
		r["invoice_mail"] = map[string]any{"subject": "Rechnung {number}", "body": "Guten Tag", "attach_timesheet": true}
	})
}

func TestTheSignedTimesheetGoesOutBesideThePDFWhenTicked(t *testing.T) {
	s, box := sendServer(t)
	withKeptTimesheet(t, s, "INV-0000000002", time.Now().UTC().AddDate(0, 0, 10))
	clientWantsTheTimesheet(t)
	subject, page := previewSubject(t, s, "INV-0000000002")
	if !strings.Contains(page, `name="timesheet" value="yes" checked`) || !strings.Contains(page, "november-signed.pdf") {
		t.Errorf("the preview does not offer the ticked timesheet:\n%s", page)
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}, "timesheet": {"yes"}}); code != http.StatusSeeOther {
		t.Fatalf("send = %d", code)
	}
	a := box.sent[0].Attachments
	if len(a) != 2 || a[1].Name != "november-signed.pdf" || string(a[1].Data) != "%PDF-1.4 signed" {
		t.Errorf("attachments %+v", a)
	}
	if rec, _ := s.sent.load("INV-0000000002"); rec == nil || strings.Join(rec.Attachments, ",") != "INV-0000000002.pdf,november-signed.pdf" {
		t.Errorf("record %+v", rec)
	}
}

func TestTheTimesheetStartsUntickedForAClientThatDidNotAskForIt(t *testing.T) {
	s, box := sendServer(t)
	withKeptTimesheet(t, s, "INV-0000000002", time.Now().UTC().AddDate(0, 0, 10))
	subject, page := previewSubject(t, s, "INV-0000000002")
	if !strings.Contains(page, `name="timesheet" value="yes">`) {
		t.Errorf("the preview does not offer the unticked timesheet")
	}
	sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}})
	if len(box.sent) != 1 || len(box.sent[0].Attachments) != 1 {
		t.Errorf("sent %+v", box.sent)
	}
}

func TestAnExpiredTimesheetIsNotOfferedAndAskingForItSendsNothing(t *testing.T) {
	s, box := sendServer(t)
	withKeptTimesheet(t, s, "INV-0000000002", time.Now().UTC().AddDate(0, 0, -1))
	clientWantsTheTimesheet(t)
	subject, page := previewSubject(t, s, "INV-0000000002")
	if strings.Contains(page, `name="timesheet"`) || !strings.Contains(page, "expired from the bucket") {
		t.Errorf("the preview offers an expired timesheet")
	}
	if code := sendForm(t, s, "INV-0000000002", url.Values{"subject": {subject}, "timesheet": {"yes"}}); code != http.StatusConflict {
		t.Errorf("send = %d, want 409", code)
	}
	if len(box.sent) != 0 {
		t.Error("a mail went out without the timesheet that was asked for")
	}
}

func TestTheDraftPageLinksTheKeptTimesheetWhichOpensFromThere(t *testing.T) {
	s, files := draftsServer(t, "draft")
	withKeptTimesheet(t, s, "INV-0000000002", time.Now().UTC().AddDate(0, 0, 10))
	var doc map[string]any
	json.Unmarshal(files["data/invoices/INV-0000000003.json"], &doc)
	doc["timesheet"] = map[string]any{"bucket": "inbound-bucket", "key": "mail/ses-7", "name": "november-signed.pdf", "kept_until": time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")}
	files["data/invoices/INV-0000000003.json"], _ = json.MarshalIndent(doc, "", "  ")
	page := uploadsRequest(t, s, http.MethodGet, "/invoicing/drafts/INV-0000000003", "admin", nil, "")
	if !strings.Contains(page.Body.String(), `<a href="/invoicing/timesheet/INV-0000000003">november-signed.pdf</a>`) {
		t.Errorf("the draft page does not link the timesheet:\n%s", page.Body)
	}
	w := uploadsRequest(t, s, http.MethodGet, "/invoicing/timesheet/INV-0000000003", "admin", nil, "")
	if w.Code != http.StatusOK || w.Body.String() != "%PDF-1.4 signed" || !strings.Contains(w.Header().Get("Content-Disposition"), "november-signed.pdf") {
		t.Errorf("GET = %d %q %v", w.Code, w.Body, w.Header())
	}
}

func TestAMailedSheetsDraftRemembersWhereTheMailIsKept(t *testing.T) {
	d := inboundServer(t)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, d.s)
	d.s.llm, _ = sequenceParserStub(t, cleanSheet, titleTurn)
	d.arrive("ses-1", ownerAddress, "Rico <"+ownerAddress+">", mailWithAttachment("november.pdf", "%PDF-1.4"))
	d.waitForSheet()
	var draft struct {
		Timesheet map[string]string `json:"timesheet"`
	}
	if err := json.Unmarshal([]byte(repo.puts[0].Body), &draft); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"bucket": "inbound-bucket", "key": "mail/ses-1", "name": "november.pdf", "kept_until": time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02")}
	if fmt.Sprint(draft.Timesheet) != fmt.Sprint(want) {
		t.Errorf("timesheet %v, want %v", draft.Timesheet, want)
	}
}

func TestKeptUntilCountsFromTheUTCDayBecauseTheBucketExpiresOnUTCDays(t *testing.T) {
	sofia := time.FixedZone("EET", 2*3600)
	got := keptTimesheet("b", "k", "n", time.Date(2026, 12, 4, 0, 30, 0, 0, sofia))
	if day := got.KeptUntil.Format("2006-01-02"); day != "2027-01-02" {
		t.Errorf("kept until %s, want 2027-01-02", day)
	}
}
