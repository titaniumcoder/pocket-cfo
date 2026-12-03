package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/inbound"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
)

const (
	inboundTopic   = "arn:aws:sns:eu-west-1:123456789012:pocket-cfo-inbound"
	inboundCertURL = "https://sns.eu-west-1.amazonaws.com/SimpleNotificationService-test.pem"
	ownerAddress   = "rico@example.com"
)

type mailDesk struct {
	t     *testing.T
	s     *server
	key   *rsa.PrivateKey
	mails map[string][]byte

	mu   sync.Mutex
	sent []mail.Message
}

func inboundServer(t *testing.T) *mailDesk {
	t.Helper()
	s := timesheetServer(t, "", nil)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sns.amazonaws.com"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	d := &mailDesk{t: t, s: s, key: key, mails: map[string][]byte{}}
	s.cfg.sesFromEmail = "noreply@example.com"
	s.inbound = &inboundDesk{
		verifier: &inbound.Verifier{TopicArn: inboundTopic, Fetch: func(context.Context, string) ([]byte, error) { return certPEM, nil }},
		senders:  []string{ownerAddress},
		notify:   ownerAddress,
		fetch: func(_ context.Context, bucket, key string) ([]byte, error) {
			raw, ok := d.mails[bucket+"/"+key]
			if !ok {
				return nil, fmt.Errorf("no object %s/%s", bucket, key)
			}
			return raw, nil
		},
	}
	s.sendMail = func(_ context.Context, m mail.Message) error {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.sent = append(d.sent, m)
		return nil
	}
	t.Cleanup(func() { waitForNoJobs(t, s) })
	return d
}

func waitForNoJobs(t *testing.T, s *server) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		s.uploadJobs.mu.Lock()
		busy := len(s.uploadJobs.active)
		s.uploadJobs.mu.Unlock()
		if busy == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("a job was still running when the test ended")
}

func (d *mailDesk) post(e inbound.Envelope) *httptest.ResponseRecorder {
	d.t.Helper()
	body, _ := json.Marshal(e)
	r := httptest.NewRequest(http.MethodPost, "/inbound/ses", strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	d.s.routes().ServeHTTP(w, r)
	return w
}

func (d *mailDesk) signed(e inbound.Envelope) inbound.Envelope {
	d.t.Helper()
	e.SignatureVersion, e.SigningCertURL = "2", inboundCertURL
	var fields []string
	switch e.Type {
	case inbound.TypeNotification:
		fields = []string{"Message", e.Message, "MessageId", e.MessageID, "Subject", e.Subject, "Timestamp", e.Timestamp, "TopicArn", e.TopicArn, "Type", e.Type}
	default:
		fields = []string{"Message", e.Message, "MessageId", e.MessageID, "SubscribeURL", e.SubscribeURL, "Timestamp", e.Timestamp, "Token", e.Token, "TopicArn", e.TopicArn, "Type", e.Type}
	}
	var canonical strings.Builder
	for i := 0; i < len(fields); i += 2 {
		canonical.WriteString(fields[i] + "\n" + fields[i+1] + "\n")
	}
	sum := sha256.Sum256([]byte(canonical.String()))
	sig, err := rsa.SignPKCS1v15(rand.Reader, d.key, crypto.SHA256, sum[:])
	if err != nil {
		d.t.Fatal(err)
	}
	e.Signature = base64.StdEncoding.EncodeToString(sig)
	return e
}

func (d *mailDesk) arrive(messageID, source, from string, raw string) *httptest.ResponseRecorder {
	d.t.Helper()
	key := "mail/" + messageID
	d.mails["inbound-bucket/"+key] = []byte(raw)
	receipt, _ := json.Marshal(map[string]any{
		"notificationType": "Received",
		"mail": map[string]any{"messageId": messageID, "source": source,
			"commonHeaders": map[string]any{"from": []string{from}, "subject": "Timesheet November"}},
		"receipt": map[string]any{
			"spamVerdict": map[string]string{"status": "PASS"}, "virusVerdict": map[string]string{"status": "PASS"},
			"spfVerdict": map[string]string{"status": "PASS"}, "dkimVerdict": map[string]string{"status": "PASS"},
			"dmarcVerdict": map[string]string{"status": "PASS"},
			"action":       map[string]string{"type": "S3", "bucketName": "inbound-bucket", "objectKey": key},
		},
	})
	return d.post(d.signed(inbound.Envelope{
		Type: inbound.TypeNotification, MessageID: "sns-" + messageID, TopicArn: inboundTopic,
		Subject: "Amazon SES Email Receipt Notification", Message: string(receipt), Timestamp: "2026-12-03T18:00:00.000Z",
	}))
}

func (d *mailDesk) waitForMail() mail.Message {
	d.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		d.mu.Lock()
		if len(d.sent) > 0 {
			m := d.sent[0]
			d.mu.Unlock()
			return m
		}
		d.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	d.t.Fatal("no notification was sent")
	return mail.Message{}
}

func (d *mailDesk) sentCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.sent)
}

func mailWithAttachment(name, content string) string {
	return "From: Rico <" + ownerAddress + ">\r\nTo: pocket-cfo@in.example.com\r\nSubject: Timesheet November\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=\"b\"\r\n\r\n--b\r\nContent-Type: text/plain\r\n\r\nHere it is.\r\n--b\r\n" +
		"Content-Type: application/pdf\r\nContent-Disposition: attachment; filename=\"" + name + "\"\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
		base64.StdEncoding.EncodeToString([]byte(content)) + "\r\n--b--\r\n"
}

func TestAClearSheetByMailIsCommittedAsADraftAndTheOwnerIsTold(t *testing.T) {
	d := inboundServer(t)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, d.s)
	d.s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok","changes":{"title":"Example Project / November 2026"}}`)

	if w := d.arrive("ses-1", ownerAddress, "Rico <"+ownerAddress+">", mailWithAttachment("november.pdf", "%PDF-1.4")); w.Code != http.StatusNoContent {
		t.Fatalf("POST /inbound/ses = %d %s", w.Code, w.Body)
	}
	note := d.waitForMail()
	meta := waitForStatus(t, d.s, importedStatus)
	if meta.Inbound == nil || meta.Inbound.MessageID != "ses-1" || meta.UploadedBy != "mail "+ownerAddress {
		t.Fatalf("meta = %+v", meta)
	}
	if len(repo.puts) != 1 || repo.puts[0].Path != "data/invoices/INV-0000000003.json" || !strings.Contains(repo.puts[0].Body, `"status": "draft"`) {
		t.Fatalf("puts = %+v", repo.puts)
	}
	if note.To[0] != ownerAddress || note.From != "noreply@example.com" || len(note.Cc)+len(note.Bcc) != 0 {
		t.Errorf("the note went to %v from %s", note.Recipients(), note.From)
	}
	for _, want := range []string{"INV-0000000003 drafted", "136.00 h"} {
		if !strings.Contains(note.Subject, want) {
			t.Errorf("subject %q misses %q", note.Subject, want)
		}
	}
	if !strings.Contains(note.Body, "/uploads/"+meta.ID) {
		t.Errorf("body misses the page link:\n%s", note.Body)
	}
	meta, _ = d.s.uploads.load(meta.ID)
	if !meta.Inbound.Notified {
		t.Error("the upload does not remember the note was sent")
	}
}

func TestASheetWithADoubtIsNotCommittedAndTheNoteNamesTheDoubt(t *testing.T) {
	d := inboundServer(t)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, d.s)
	d.s.llm, _ = sequenceParserStub(t, timesheetAnswer, `{"message":"ok"}`)

	d.arrive("ses-2", ownerAddress, ownerAddress, mailWithAttachment("november.pdf", "%PDF-1.4"))
	note := d.waitForMail()
	if len(repo.puts) != 0 {
		t.Fatalf("committed %+v despite a doubt", repo.puts)
	}
	if !strings.Contains(note.Subject, "needs you") || !strings.Contains(note.Body, "could be an 8") {
		t.Errorf("note:\n%s\n%s", note.Subject, note.Body)
	}
}

func TestMailFromAnUnknownSenderIsDroppedSilently(t *testing.T) {
	d := inboundServer(t)
	d.s.llm, _ = sequenceParserStub(t, cleanSheet)
	if w := d.arrive("ses-3", "client@example.org", "client@example.org", mailWithAttachment("november.pdf", "%PDF")); w.Code != http.StatusNoContent {
		t.Fatalf("POST = %d", w.Code)
	}
	if n := d.s.uploads.count(); n != 0 || d.sentCount() != 0 {
		t.Errorf("uploads %d, notes %d; want nothing", n, d.sentCount())
	}
}

func TestAForgedNotificationIsRefusedAndNothingIsRead(t *testing.T) {
	d := inboundServer(t)
	e := d.signed(inbound.Envelope{Type: inbound.TypeNotification, MessageID: "x", TopicArn: inboundTopic, Message: "{}", Timestamp: "t"})
	e.Message = `{"notificationType":"Received"}`
	if w := d.post(e); w.Code != http.StatusForbidden {
		t.Errorf("forged = %d, want 403", w.Code)
	}
	if w := d.post(inbound.Envelope{Type: "Notification", Message: "{}"}); w.Code != http.StatusBadRequest {
		t.Errorf("unsigned = %d, want 400", w.Code)
	}
}

func TestTheSameMailDeliveredTwiceIsReadOnce(t *testing.T) {
	d := inboundServer(t)
	d.s.llm, _ = sequenceParserStub(t, timesheetAnswer, `{"message":"ok"}`)
	raw := mailWithAttachment("november.pdf", "%PDF")
	d.arrive("ses-4", ownerAddress, ownerAddress, raw)
	d.arrive("ses-4", ownerAddress, ownerAddress, raw)
	if n := d.s.uploads.count(); n != 1 {
		t.Errorf("uploads = %d, want 1", n)
	}
}

func TestAMailWithoutATimesheetTellsTheOwner(t *testing.T) {
	d := inboundServer(t)
	d.s.llm, _ = sequenceParserStub(t, cleanSheet)
	d.arrive("ses-5", ownerAddress, ownerAddress, mailWithAttachment("virus.exe", "MZ"))
	note := d.waitForMail()
	if d.s.uploads.count() != 0 || !strings.Contains(note.Subject, "no timesheet") {
		t.Errorf("uploads %d, note %q", d.s.uploads.count(), note.Subject)
	}
}

func TestGmailsForwardingConfirmationIsPassedOnToTheOwner(t *testing.T) {
	d := inboundServer(t)
	raw := "From: Gmail Team <forwarding-noreply@google.com>\r\nSubject: Gmail Forwarding Confirmation\r\nContent-Type: text/plain\r\n\r\nConfirmation code: 123456789\r\n"
	d.arrive("ses-6", "forwarding-noreply@google.com", "Gmail Team <forwarding-noreply@google.com>", raw)
	note := d.waitForMail()
	if note.To[0] != ownerAddress || !strings.Contains(note.Body, "123456789") || d.s.uploads.count() != 0 {
		t.Errorf("note %+v, uploads %d", note, d.s.uploads.count())
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestASignedSubscriptionIsConfirmedAtSNSOnly(t *testing.T) {
	d := inboundServer(t)
	var visited []string
	d.s.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		visited = append(visited, r.URL.String())
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("<ok/>")), Header: http.Header{}}, nil
	})}
	confirm := inbound.Envelope{Type: inbound.TypeSubscriptionConfirmation, MessageID: "m", Token: "tok", TopicArn: inboundTopic,
		Message: "subscribe", SubscribeURL: "https://sns.eu-west-1.amazonaws.com/?Action=ConfirmSubscription&Token=tok", Timestamp: "t"}
	if w := d.post(d.signed(confirm)); w.Code != http.StatusNoContent || len(visited) != 1 {
		t.Fatalf("confirm = %d, visited %v", w.Code, visited)
	}
	confirm.SubscribeURL = "https://evil.example/?Action=ConfirmSubscription"
	if w := d.post(d.signed(confirm)); w.Code == http.StatusNoContent || len(visited) != 1 {
		t.Errorf("a foreign subscribe URL = %d, visited %v", w.Code, visited)
	}
}

func TestAnInboundSheetInterruptedByARestartIsReadAndReportedOnStart(t *testing.T) {
	d := inboundServer(t)
	repo := &repoStub{invoices: []string{"INV-0000000001.json", "INV-0000000002.json"}}
	repo.serve(t, d.s)
	d.s.llm, _ = sequenceParserStub(t, cleanSheet, `{"message":"ok","changes":{"title":"Example Project / November 2026"}}`)
	meta, err := d.s.uploads.save("november.pdf", []byte("%PDF"), timesheetKind, "", "mail "+ownerAddress)
	if err != nil {
		t.Fatal(err)
	}
	meta.Status, meta.Inbound = "parsing", &inboundOrigin{MessageID: "ses-7", From: ownerAddress, Subject: "Timesheet"}
	d.s.saveMetaOrLog(meta)

	d.s.resumeUnfinishedUploads()
	note := d.waitForMail()
	if !strings.Contains(note.Subject, "drafted") || len(repo.puts) != 1 {
		t.Errorf("note %q, puts %d", note.Subject, len(repo.puts))
	}
}

func TestInboundMailIsOffWithoutATopic(t *testing.T) {
	s := timesheetServer(t, "", nil)
	r := httptest.NewRequest(http.MethodPost, "/inbound/ses", strings.NewReader("{}"))
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("POST /inbound/ses without a topic = %d, want 404", w.Code)
	}
	if _, err := regionOfTopic("arn:aws:sns:eu-west-1:123:topic"); err != nil {
		t.Error(err)
	}
	if _, err := regionOfTopic("not-an-arn"); err == nil {
		t.Error("a broken ARN was accepted")
	}
}
