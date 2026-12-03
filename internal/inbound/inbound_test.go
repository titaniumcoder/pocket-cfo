package inbound

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

const (
	testTopic   = "arn:aws:sns:eu-west-1:123456789012:pocket-cfo-inbound"
	testCertURL = "https://sns.eu-west-1.amazonaws.com/SimpleNotificationService-abc.pem"
)

type signer struct {
	key     *rsa.PrivateKey
	certPEM []byte
	fetched int
}

func newSigner(t *testing.T) *signer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sns.amazonaws.com"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &signer{key: key, certPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

func (s *signer) verifier() *Verifier {
	return &Verifier{TopicArn: testTopic, Fetch: func(_ context.Context, url string) ([]byte, error) {
		s.fetched++
		return s.certPEM, nil
	}}
}

func (s *signer) sign(t *testing.T, e Envelope) Envelope {
	t.Helper()
	e.SignatureVersion, e.SigningCertURL = "2", testCertURL
	canonical, err := canonicalString(e)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(canonical))
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	e.Signature = base64.StdEncoding.EncodeToString(sig)
	return e
}

func notification(message string) Envelope {
	return Envelope{Type: TypeNotification, MessageID: "m-1", TopicArn: testTopic, Subject: "Amazon SES Email Receipt Notification", Message: message, Timestamp: "2026-12-03T17:00:00.000Z"}
}

func TestASignedNotificationVerifiesAndTheCertificateIsFetchedOnce(t *testing.T) {
	s := newSigner(t)
	v := s.verifier()
	e := s.sign(t, notification(`{"notificationType":"Received"}`))
	for i := 0; i < 2; i++ {
		if err := v.Verify(context.Background(), e); err != nil {
			t.Fatalf("verify %d: %v", i, err)
		}
	}
	if s.fetched != 1 {
		t.Errorf("fetched the certificate %d times, want 1", s.fetched)
	}
}

func TestATamperedMessageIsRefused(t *testing.T) {
	s := newSigner(t)
	e := s.sign(t, notification(`{"notificationType":"Received"}`))
	e.Message = `{"notificationType":"Received","evil":true}`
	if err := s.verifier().Verify(context.Background(), e); err == nil {
		t.Fatal("a changed message verified")
	}
}

func TestAMessageForAnotherTopicIsRefused(t *testing.T) {
	s := newSigner(t)
	e := notification("{}")
	e.TopicArn = "arn:aws:sns:eu-west-1:999999999999:someone-else"
	e = s.sign(t, e)
	if err := s.verifier().Verify(context.Background(), e); err == nil || !strings.Contains(err.Error(), "topic") {
		t.Fatalf("got %v, want a topic refusal", err)
	}
}

func TestACertificateFromOutsideSNSIsNeverFetched(t *testing.T) {
	s := newSigner(t)
	e := s.sign(t, notification("{}"))
	for _, url := range []string{
		"http://sns.eu-west-1.amazonaws.com/cert.pem",
		"https://sns.eu-west-1.amazonaws.com.evil.example/cert.pem",
		"https://evil.example/sns.eu-west-1.amazonaws.com/cert.pem",
		"https://sns.eu-west-1.amazonaws.com:8443/cert.pem",
	} {
		e.SigningCertURL = url
		if err := s.verifier().Verify(context.Background(), e); err == nil {
			t.Errorf("%s was trusted", url)
		}
	}
	if s.fetched != 0 {
		t.Errorf("fetched %d untrusted certificates", s.fetched)
	}
}

func TestASubscriptionConfirmationVerifiesOverItsOwnFields(t *testing.T) {
	s := newSigner(t)
	e := s.sign(t, Envelope{
		Type: TypeSubscriptionConfirmation, MessageID: "m-2", Token: "tok", TopicArn: testTopic,
		Message: "You have chosen to subscribe", SubscribeURL: "https://sns.eu-west-1.amazonaws.com/?Action=ConfirmSubscription&Token=tok",
		Timestamp: "2026-12-03T17:00:00.000Z",
	})
	if err := s.verifier().Verify(context.Background(), e); err != nil {
		t.Fatal(err)
	}
}

func received(spf, spam, virus string) string {
	return `{"notificationType":"Received",
	 "mail":{"messageId":"ses-1","source":"Rico@Example.com","commonHeaders":{"from":["Rico <rico@example.com>"],"subject":"Timesheet November"}},
	 "receipt":{"spamVerdict":{"status":"` + spam + `"},"virusVerdict":{"status":"` + virus + `"},"spfVerdict":{"status":"` + spf + `"},"dkimVerdict":{"status":"PASS"},"dmarcVerdict":{"status":"PASS"},
	  "action":{"type":"S3","bucketName":"inbound","objectKey":"mail/ses-1"}}}`
}

func TestAMailFromAnAllowedSenderThatPassesEveryCheckIsAccepted(t *testing.T) {
	r, err := DecodeReceived(received("PASS", "PASS", "PASS"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Bucket != "inbound" || r.Key != "mail/ses-1" || r.Source != "rico@example.com" || r.MessageID != "ses-1" {
		t.Fatalf("decoded %+v", r)
	}
	if err := r.Refusal([]string{"other@example.com", " rico@example.com"}); err != nil {
		t.Fatal(err)
	}
}

func TestAMailIsRefusedOnAnyFailedCheckOrAnUnknownSender(t *testing.T) {
	cases := map[string]struct {
		message string
		senders []string
	}{
		"spf":     {received("FAIL", "PASS", "PASS"), []string{"rico@example.com"}},
		"spam":    {received("PASS", "FAIL", "PASS"), []string{"rico@example.com"}},
		"virus":   {received("PASS", "PASS", "FAIL"), []string{"rico@example.com"}},
		"unknown": {received("PASS", "PASS", "PASS"), []string{"someone@example.com"}},
		"none":    {received("PASS", "PASS", "PASS"), nil},
	}
	for name, c := range cases {
		r, err := DecodeReceived(c.message)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Refusal(c.senders); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestOnlyADMARCAlignedMailFromGoogleIsAForwardingConfirmation(t *testing.T) {
	genuine := strings.Replace(received("PASS", "PASS", "PASS"), "Rico <rico@example.com>", "Gmail Team <forwarding-noreply@google.com>", 1)
	r, _ := DecodeReceived(genuine)
	if !r.GmailForwardingConfirmation() {
		t.Error("the genuine confirmation was not recognised")
	}
	r.DMARC = "FAIL"
	if r.GmailForwardingConfirmation() {
		t.Error("a mail that fails DMARC passed as Google's")
	}
}

const forwardedMail = "From: Rico <rico@example.com>\r\n" +
	"To: pocket-cfo@in.example.com\r\n" +
	"Subject: Fwd: Timesheet\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=\"outer\"\r\n" +
	"\r\n" +
	"--outer\r\n" +
	"Content-Type: multipart/alternative; boundary=\"alt\"\r\n" +
	"\r\n" +
	"--alt\r\n" +
	"Content-Type: text/plain; charset=utf-8\r\n" +
	"Content-Transfer-Encoding: quoted-printable\r\n" +
	"\r\n" +
	"Gr=C3=BCsse, here is November.\r\n" +
	"--alt\r\n" +
	"Content-Type: text/html; charset=utf-8\r\n" +
	"\r\n" +
	"<p>Grüsse</p>\r\n" +
	"--alt--\r\n" +
	"--outer\r\n" +
	"Content-Type: application/pdf; name=\"=?utf-8?q?Stunden_M=C3=A4rz.pdf?=\"\r\n" +
	"Content-Disposition: attachment\r\n" +
	"Content-Transfer-Encoding: base64\r\n" +
	"\r\n" +
	"JVBERi0x\r\nLjQK\r\n" +
	"--outer\r\n" +
	"Content-Type: message/rfc822\r\n" +
	"\r\n" +
	"From: client@example.org\r\n" +
	"Subject: Timesheet\r\n" +
	"Content-Type: multipart/mixed; boundary=\"inner\"\r\n" +
	"\r\n" +
	"--inner\r\n" +
	"Content-Type: text/plain\r\n" +
	"\r\n" +
	"attached\r\n" +
	"--inner\r\n" +
	"Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet\r\n" +
	"Content-Disposition: attachment; filename=\"hours.xlsx\"\r\n" +
	"Content-Transfer-Encoding: base64\r\n" +
	"\r\n" +
	"UEsDBA==\r\n" +
	"--inner--\r\n" +
	"--outer--\r\n"

func TestAttachmentsAreFoundAtAnyDepthIncludingAForwardedMail(t *testing.T) {
	c, err := Read([]byte(forwardedMail))
	if err != nil {
		t.Fatal(err)
	}
	if c.Text != "Grüsse, here is November." {
		t.Errorf("text %q", c.Text)
	}
	if len(c.Attachments) != 2 {
		t.Fatalf("found %d attachments, want 2: %+v", len(c.Attachments), c.Attachments)
	}
	pdf, xlsx := c.Attachments[0], c.Attachments[1]
	if pdf.Name != "Stunden März.pdf" || string(pdf.Data) != "%PDF-1.4\n" {
		t.Errorf("pdf %q %q", pdf.Name, pdf.Data)
	}
	if xlsx.Name != "hours.xlsx" || string(xlsx.Data) != "PK\x03\x04" {
		t.Errorf("xlsx %q %q", xlsx.Name, xlsx.Data)
	}
}
