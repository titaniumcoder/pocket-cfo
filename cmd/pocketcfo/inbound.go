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
	"github.com/titaniumcoder/pocket-cfo/internal/api"
	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/inbound"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
)

const (
	maxSNSBody      = 256 << 10
	maxInboundMail  = 40 << 20
	inboundTimeout  = 50 * time.Second
	inboundUploader = "mail "
)

type inboundOrigin struct {
	MessageID string `json:"message_id"`
	From      string `json:"from"`
	Subject   string `json:"subject"`
	Notified  bool   `json:"notified,omitempty"`
}

type inboundDesk struct {
	verifier *inbound.Verifier
	senders  []string
	notify   string
	region   string
	fetch    func(ctx context.Context, bucket, key string) ([]byte, error)
	mu       sync.Mutex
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
	if s.alreadyTaken(received.MessageID) {
		log.Printf("inbound: %s was taken in before", received.MessageID)
		return nil
	}
	raw, err := s.inbound.fetch(ctx, received.Bucket, received.Key)
	if err != nil {
		return err
	}
	contents, err := inbound.Read(raw)
	if err != nil {
		return s.tellOwner(ctx, "pocket-cfo could not read a mail", fmt.Sprintf("The mail %q from %s does not parse: %v", received.Subject, received.Source, err))
	}
	origin := inboundOrigin{MessageID: received.MessageID, From: received.Source, Subject: received.Subject}
	taken := 0
	for _, a := range contents.Attachments {
		if !timesheetExtension.MatchString(a.Name) || len(a.Data) > maxUploadFile {
			continue
		}
		meta, err := s.uploads.save(a.Name, a.Data, timesheetKind, "", inboundUploader+received.Source)
		if err != nil {
			log.Printf("inbound: %s: %v", a.Name, err)
			continue
		}
		meta.Inbound = &origin
		if err := s.uploads.saveMeta(meta); err != nil {
			return err
		}
		taken++
		log.Printf("inbound: %s from %s is upload %s", meta.Name, received.Source, meta.ID)
		s.maybeStartParse(meta)
	}
	if taken == 0 {
		return s.tellOwner(ctx, "pocket-cfo found no timesheet in "+quoteSubject(received.Subject),
			fmt.Sprintf("The mail %q from %s has no attachment pocket-cfo reads as a timesheet (pdf, xlsx, csv or a photo, at most %d MB). Nothing was drafted.", received.Subject, received.Source, maxUploadFile>>20))
	}
	if s.llm == nil {
		return s.tellOwner(ctx, "pocket-cfo cannot read timesheets yet",
			"A timesheet arrived by mail, but OPENAI_API_KEY is unset, so nothing reads it. It waits on the uploads page: "+s.cfg.baseURL+"/uploads")
	}
	return nil
}

func (s *server) alreadyTaken(messageID string) bool {
	uploads, err := s.uploads.list()
	if err != nil {
		return false
	}
	for _, u := range uploads {
		if u.Inbound != nil && u.Inbound.MessageID == messageID {
			return true
		}
	}
	return false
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

func (s *server) finishInbound(meta uploadMeta) {
	if meta.Inbound == nil || meta.Inbound.Notified || meta.Kind != timesheetKind {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), inboundTimeout)
	defer cancel()
	session := meta.Timesheet
	if meta.Status == "parsed" && session != nil && session.ReadyToCommit() {
		if err := s.commitArrivedDraft(ctx, &meta); err != nil {
			session.Say(timesheet.FromNote, "Committing failed: "+err.Error()+". Confirm on this page to retry.")
		}
	}
	subject, body := s.inboundReport(meta)
	if err := s.tellOwner(ctx, subject, body); err != nil {
		log.Printf("inbound: telling the owner about %s: %v", meta.ID, err)
		s.saveMetaOrLog(meta)
		return
	}
	meta.Inbound.Notified = true
	s.saveMetaOrLog(meta)
}

func (s *server) commitArrivedDraft(ctx context.Context, meta *uploadMeta) error {
	svc := s.apiService()
	if svc.Store == nil {
		return errors.New("writes are not configured (GITHUB_DATA_TOKEN is unset)")
	}
	taken, err := svc.Store.List(ctx, repoInvoicesDir)
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		return err
	}
	session := meta.Timesheet
	if next := draft.NextNumberAfter(taken); next != session.Draft.Number {
		session.Say(timesheet.FromNote, fmt.Sprintf("%s was taken in the meantime, so the draft is %s.", session.Draft.Number, next))
		session.Draft.Number = next
	}
	return s.commitDraft(ctx, svc, meta)
}

func (s *server) inboundReport(meta uploadMeta) (string, string) {
	link := s.cfg.baseURL + "/uploads/" + meta.ID
	session := meta.Timesheet
	switch {
	case meta.Status == "failed":
		return "pocket-cfo could not read " + meta.Name,
			fmt.Sprintf("Reading %s from the mail %q failed:\n\n%s\n\nTry again from the page: %s", meta.Name, meta.Inbound.Subject, meta.Error, link)
	case session != nil && session.Committed != "":
		v := describeDraft(session.Draft, s.clientName(session.Facts.RecipientNumber))
		return fmt.Sprintf("pocket-cfo: %s drafted — %s, %s h", session.Committed, v.Client, session.Facts.Total()),
			fmt.Sprintf("%s is committed as a draft from %s.\n\nClient: %s\nTitle: %s\nHours: %s\nTotal: %s %s\n\nThe data pipeline renders the draft PDF in a few minutes. Check it, and issue the invoice when it is right.\n\n%s",
				session.Committed, meta.Name, v.Client, v.Title, session.Facts.Total(), render.FormatAmount(v.Total), v.Currency, link)
	}
	var open []string
	if session != nil {
		if session.Stopped != "" {
			open = append(open, session.Stopped)
		}
		for _, q := range session.OpenQuestions() {
			if text := strings.TrimSpace(q.Text); text != "" {
				open = append(open, text)
			}
		}
		for i := len(session.Turns) - 1; i >= 0 && len(open) == 0; i-- {
			if t := session.Turns[i]; t.From == timesheet.FromNote && strings.HasPrefix(t.Text, "Committing failed") {
				open = append(open, t.Text)
			}
		}
	}
	if len(open) == 0 {
		open = append(open, "The draft waits for your confirmation.")
	}
	return "pocket-cfo: a timesheet needs you — " + meta.Name,
		fmt.Sprintf("%s from the mail %q is read, but not drafted yet:\n\n- %s\n\nSettle it on the page: %s", meta.Name, meta.Inbound.Subject, strings.Join(open, "\n- "), link)
}

func (s *server) resumeUnfinishedUploads() {
	uploads, err := s.uploads.list()
	if err != nil {
		log.Printf("uploads: resuming: %v", err)
		return
	}
	for _, u := range uploads {
		switch {
		case u.Status == "pending" || u.Status == "parsing":
			log.Printf("uploads: resuming %s (%s)", u.ID, u.Status)
			s.maybeStartParse(u)
		case u.Status == thinkingStatus:
			u.Status = "parsed"
			s.saveMetaOrLog(u)
			s.startTurn(u)
		case u.Inbound != nil && !u.Inbound.Notified:
			go s.finishInbound(u)
		}
	}
}
