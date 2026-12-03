package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/titaniumcoder/pocket-cfo/internal/inbound"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
)

const (
	maxSNSBody      = 256 << 10
	maxInboundMail  = 40 << 20
	inboundTimeout  = 50 * time.Second
	inboundUploader = "mail "
)

type inboundOrigin struct {
	From    string
	Subject string
}

type inboundDesk struct {
	verifier *inbound.Verifier
	senders  []string
	notify   string
	region   string
	fetch    func(ctx context.Context, bucket, key string) ([]byte, error)
	mu       sync.Mutex
	taken    map[string]bool
}

func regionOfTopic(arn string) (string, error) {
	parts := strings.Split(arn, ":")
	if len(parts) != 6 || parts[0] != "arn" || parts[2] != "sns" || parts[3] == "" {
		return "", fmt.Errorf("INBOUND_SNS_TOPIC_ARN=%q is not an SNS topic ARN", arn)
	}
	return parts[3], nil
}

func newInboundDesk(cfg config, httpClient *http.Client) (*inboundDesk, error) {
	if cfg.inboundTopicArn == "" {
		return nil, nil
	}
	region, err := regionOfTopic(cfg.inboundTopicArn)
	if err != nil {
		return nil, err
	}
	if len(cfg.inboundSenders) == 0 {
		return nil, errors.New("INBOUND_SENDERS is empty, so pocket-cfo would take mail from nobody")
	}
	desk := &inboundDesk{
		senders: cfg.inboundSenders,
		notify:  cfg.inboundNotify,
		region:  region,
		taken:   map[string]bool{},
	}
	desk.verifier = &inbound.Verifier{TopicArn: cfg.inboundTopicArn, Fetch: func(ctx context.Context, url string) ([]byte, error) {
		return httpGet(ctx, httpClient, url, 64<<10)
	}}
	desk.fetch = func(ctx context.Context, bucket, key string) ([]byte, error) {
		return fetchS3(ctx, httpClient, region, bucket, key)
	}
	return desk, nil
}

func httpGet(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func fetchS3(ctx context.Context, httpClient *http.Client, region, bucket, key string) ([]byte, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region), awsconfig.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	out, err := s3.NewFromConfig(awsCfg).GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		return nil, fmt.Errorf("s3 GetObject %s/%s: %w", bucket, key, err)
	}
	defer out.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(out.Body, maxInboundMail+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxInboundMail {
		return nil, fmt.Errorf("the mail is larger than the %d MB pocket-cfo reads", maxInboundMail>>20)
	}
	return raw, nil
}

func (s *server) registerInbound(mux *http.ServeMux) {
	mux.HandleFunc("POST /inbound/ses", s.handleInboundSES)
}

func (s *server) handleInboundSES(w http.ResponseWriter, r *http.Request) {
	if s.inbound == nil {
		http.NotFound(w, r)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxSNSBody))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	envelope, err := inbound.DecodeEnvelope(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), inboundTimeout)
	defer cancel()
	if err := s.inbound.verifier.Verify(ctx, envelope); err != nil {
		log.Printf("inbound: refused an SNS message: %v", err)
		http.Error(w, "the message is not signed by the configured topic", http.StatusForbidden)
		return
	}
	switch envelope.Type {
	case inbound.TypeSubscriptionConfirmation:
		err = s.confirmSubscription(ctx, envelope)
	case inbound.TypeNotification:
		err = s.takeInboundMail(ctx, envelope)
	default:
		log.Printf("inbound: %s for %s", envelope.Type, envelope.TopicArn)
	}
	if err != nil {
		log.Printf("inbound: %v", err)
		http.Error(w, "the mail could not be taken in; SNS will retry", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) confirmSubscription(ctx context.Context, e inbound.Envelope) error {
	if !inbound.TrustedSNSURL(e.SubscribeURL) {
		return fmt.Errorf("the subscribe URL %q is not served by SNS", e.SubscribeURL)
	}
	if _, err := httpGet(ctx, s.httpClient, e.SubscribeURL, 64<<10); err != nil {
		return fmt.Errorf("confirming the subscription: %v", err)
	}
	log.Printf("inbound: subscribed to %s", e.TopicArn)
	return nil
}

func (s *server) takeInboundMail(ctx context.Context, e inbound.Envelope) error {
	received, err := inbound.DecodeReceived(e.Message)
	if err != nil {
		log.Printf("inbound: ignored a notification: %v", err)
		return nil
	}
	if received.GmailForwardingConfirmation() {
		return s.passOnForwardingConfirmation(ctx, received)
	}
	if err := received.Refusal(s.inbound.senders); err != nil {
		log.Printf("inbound: dropped %s from %s: %v", received.MessageID, received.Source, err)
		return nil
	}
	s.inbound.mu.Lock()
	defer s.inbound.mu.Unlock()
	if s.inbound.taken[received.MessageID] {
		log.Printf("inbound: %s was taken in before", received.MessageID)
		return nil
	}
	raw, err := s.inbound.fetch(ctx, received.Bucket, received.Key)
	if err != nil {
		return err
	}
	s.inbound.taken[received.MessageID] = true
	contents, err := inbound.Read(raw)
	if err != nil {
		return s.tellOwner(ctx, "pocket-cfo could not read a mail", fmt.Sprintf("The mail %q from %s does not parse: %v", received.Subject, received.Source, err))
	}
	origin := inboundOrigin{From: received.Source, Subject: received.Subject}
	taken := 0
	for _, a := range contents.Attachments {
		if !timesheetExtension.MatchString(a.Name) || len(a.Data) > maxUploadFile {
			continue
		}
		taken++
		name := a.Name
		log.Printf("inbound: reading %s from %s", name, received.Source)
		kept := keptTimesheet(received.Bucket, received.Key, name, time.Now())
		s.startSheet(name, a.Data, kept, inboundUploader+received.Source, func(o sheetOutcome) { s.reportSheet(origin, name, o) })
	}
	if taken == 0 {
		return s.tellOwner(ctx, "pocket-cfo found no timesheet in "+quoteSubject(received.Subject),
			fmt.Sprintf("The mail %q from %s has no attachment pocket-cfo reads as a timesheet (pdf, xlsx, csv or a photo, at most %d MB). Nothing was drafted.", received.Subject, received.Source, maxUploadFile>>20))
	}
	return nil
}

func quoteSubject(subject string) string {
	if strings.TrimSpace(subject) == "" {
		return "a mail without subject"
	}
	return fmt.Sprintf("%q", subject)
}

func (s *server) passOnForwardingConfirmation(ctx context.Context, r inbound.Received) error {
	raw, err := s.inbound.fetch(ctx, r.Bucket, r.Key)
	if err != nil {
		return err
	}
	contents, err := inbound.Read(raw)
	if err != nil {
		return err
	}
	log.Printf("inbound: passed Gmail's forwarding confirmation on to %s", s.inbound.notify)
	return s.tellOwner(ctx, "pocket-cfo: Gmail asks you to confirm forwarding",
		"Gmail sent this to pocket-cfo's address. Confirm it with the code or link below:\n\n"+contents.Text)
}

func (s *server) tellOwner(ctx context.Context, subject, body string) error {
	if s.cfg.sesFromEmail == "" || s.inbound == nil || s.inbound.notify == "" {
		log.Printf("inbound: no notification sent (%s): SES_FROM_EMAIL or INBOUND_NOTIFY_EMAIL is unset", subject)
		return nil
	}
	return s.sendMail(ctx, mail.Message{
		From: s.cfg.sesFromEmail, To: []string{s.inbound.notify}, Subject: subject, Body: body,
	})
}

func (s *server) reportSheet(origin inboundOrigin, name string, o sheetOutcome) {
	ctx, cancel := context.WithTimeout(context.Background(), inboundTimeout)
	defer cancel()
	subject, body := s.sheetReport(origin, name, o)
	if err := s.tellOwner(ctx, subject, body); err != nil {
		log.Printf("inbound: telling the owner about %s: %v", name, err)
	}
}

func (s *server) sheetReport(origin inboundOrigin, name string, o sheetOutcome) (string, string) {
	if !o.drafted() {
		return "pocket-cfo: " + name + " was not drafted",
			fmt.Sprintf("%s from the mail %q was not turned into a draft:\n\n%s\n\nNothing was committed.", name, origin.Subject, o.Refusal)
	}
	link := s.cfg.baseURL + "/invoicing/drafts/" + o.Number
	doubts := ""
	if len(o.Doubts) > 0 {
		doubts = "\n\nCheck these against the sheet before you issue:\n- " + strings.Join(o.Doubts, "\n- ")
	}
	return fmt.Sprintf("pocket-cfo: %s drafted — %s, %s h", o.Number, o.Client, o.Hours),
		fmt.Sprintf("%s is committed as a draft from %s.\n\nClient: %s\nTitle: %s\nHours: %s\nTotal: %s %s%s\n\nThe data pipeline renders the draft PDF in a few minutes. Check and edit the draft here, then issue it when it is right:\n\n%s",
			o.Number, name, o.Client, o.Title, o.Hours, render.FormatAmount(o.Total), o.Currency, doubts, link)
}
