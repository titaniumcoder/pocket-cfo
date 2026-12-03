package inbound

import (
	"context"
	"crypto"
	"crypto/rsa"
	_ "crypto/sha1"
	_ "crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

const (
	TypeNotification             = "Notification"
	TypeSubscriptionConfirmation = "SubscriptionConfirmation"
	TypeUnsubscribeConfirmation  = "UnsubscribeConfirmation"
)

type Envelope struct {
	Type             string `json:"Type"`
	MessageID        string `json:"MessageId"`
	Token            string `json:"Token"`
	TopicArn         string `json:"TopicArn"`
	Subject          string `json:"Subject"`
	Message          string `json:"Message"`
	Timestamp        string `json:"Timestamp"`
	SignatureVersion string `json:"SignatureVersion"`
	Signature        string `json:"Signature"`
	SigningCertURL   string `json:"SigningCertURL"`
	SubscribeURL     string `json:"SubscribeURL"`
}

func DecodeEnvelope(body []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(body, &e); err != nil {
		return Envelope{}, fmt.Errorf("not an SNS message: %v", err)
	}
	if e.Type == "" || e.Signature == "" || e.SigningCertURL == "" {
		return Envelope{}, errors.New("not an SNS message: it carries no type or signature")
	}
	return e, nil
}

var awsSNSHost = regexp.MustCompile(`^sns\.[a-z0-9-]+\.amazonaws\.com(\.cn)?$`)

func TrustedSNSURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && awsSNSHost.MatchString(u.Hostname()) && u.Port() == ""
}

type Verifier struct {
	TopicArn string
	Fetch    func(ctx context.Context, url string) ([]byte, error)

	mu    sync.Mutex
	certs map[string]*x509.Certificate
}

func (v *Verifier) Verify(ctx context.Context, e Envelope) error {
	if v.TopicArn == "" || e.TopicArn != v.TopicArn {
		return fmt.Errorf("the message is for topic %q, not the configured one", e.TopicArn)
	}
	if !TrustedSNSURL(e.SigningCertURL) {
		return fmt.Errorf("the signing certificate %q is not served by SNS", e.SigningCertURL)
	}
	hash, err := signatureHash(e.SignatureVersion)
	if err != nil {
		return err
	}
	signature, err := base64.StdEncoding.DecodeString(e.Signature)
	if err != nil {
		return fmt.Errorf("the signature is not base64: %v", err)
	}
	canonical, err := canonicalString(e)
	if err != nil {
		return err
	}
	cert, err := v.certificate(ctx, e.SigningCertURL)
	if err != nil {
		return err
	}
	key, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return errors.New("the signing certificate holds no RSA key")
	}
	h := hash.New()
	h.Write([]byte(canonical))
	if err := rsa.VerifyPKCS1v15(key, hash, h.Sum(nil), signature); err != nil {
		return errors.New("the signature does not match the message")
	}
	return nil
}

func signatureHash(version string) (crypto.Hash, error) {
	switch version {
	case "1":
		return crypto.SHA1, nil
	case "2":
		return crypto.SHA256, nil
	}
	return 0, fmt.Errorf("signature version %q is not one SNS uses", version)
}

func canonicalString(e Envelope) (string, error) {
	var fields [][2]string
	switch e.Type {
	case TypeNotification:
		fields = [][2]string{{"Message", e.Message}, {"MessageId", e.MessageID}}
		if e.Subject != "" {
			fields = append(fields, [2]string{"Subject", e.Subject})
		}
		fields = append(fields, [2]string{"Timestamp", e.Timestamp}, [2]string{"TopicArn", e.TopicArn}, [2]string{"Type", e.Type})
	case TypeSubscriptionConfirmation, TypeUnsubscribeConfirmation:
		fields = [][2]string{
			{"Message", e.Message}, {"MessageId", e.MessageID}, {"SubscribeURL", e.SubscribeURL},
			{"Timestamp", e.Timestamp}, {"Token", e.Token}, {"TopicArn", e.TopicArn}, {"Type", e.Type},
		}
	default:
		return "", fmt.Errorf("message type %q is not one SNS sends", e.Type)
	}
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f[0] + "\n" + f[1] + "\n")
	}
	return b.String(), nil
}

func (v *Verifier) certificate(ctx context.Context, certURL string) (*x509.Certificate, error) {
	v.mu.Lock()
	cached := v.certs[certURL]
	v.mu.Unlock()
	if cached != nil {
		return cached, nil
	}
	raw, err := v.Fetch(ctx, certURL)
	if err != nil {
		return nil, fmt.Errorf("fetching the signing certificate: %v", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("the signing certificate is not PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing the signing certificate: %v", err)
	}
	v.mu.Lock()
	if v.certs == nil {
		v.certs = map[string]*x509.Certificate{}
	}
	v.certs[certURL] = cert
	v.mu.Unlock()
	return cert, nil
}
