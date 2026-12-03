package inbound

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

const GmailForwardingSender = "forwarding-noreply@google.com"

type Received struct {
	MessageID string
	Source    string
	From      []string
	Subject   string
	Bucket    string
	Key       string
	Spam      string
	Virus     string
	SPF       string
	DKIM      string
	DMARC     string
}

type sesNotification struct {
	NotificationType string `json:"notificationType"`
	Mail             struct {
		MessageID     string `json:"messageId"`
		Source        string `json:"source"`
		CommonHeaders struct {
			From    []string `json:"from"`
			Subject string   `json:"subject"`
		} `json:"commonHeaders"`
	} `json:"mail"`
	Receipt struct {
		SpamVerdict  verdict `json:"spamVerdict"`
		VirusVerdict verdict `json:"virusVerdict"`
		SPFVerdict   verdict `json:"spfVerdict"`
		DKIMVerdict  verdict `json:"dkimVerdict"`
		DMARCVerdict verdict `json:"dmarcVerdict"`
		Action       struct {
			Type       string `json:"type"`
			BucketName string `json:"bucketName"`
			ObjectKey  string `json:"objectKey"`
		} `json:"action"`
	} `json:"receipt"`
}

type verdict struct {
	Status string `json:"status"`
}

func DecodeReceived(message string) (Received, error) {
	var n sesNotification
	if err := json.Unmarshal([]byte(message), &n); err != nil {
		return Received{}, fmt.Errorf("not an SES notification: %v", err)
	}
	if n.NotificationType != "Received" {
		return Received{}, fmt.Errorf("SES notification %q is not a received mail", n.NotificationType)
	}
	if n.Receipt.Action.Type != "S3" || n.Receipt.Action.BucketName == "" || n.Receipt.Action.ObjectKey == "" {
		return Received{}, errors.New("the receipt rule did not store the mail in S3")
	}
	return Received{
		MessageID: n.Mail.MessageID,
		Source:    strings.ToLower(strings.TrimSpace(n.Mail.Source)),
		From:      n.Mail.CommonHeaders.From,
		Subject:   n.Mail.CommonHeaders.Subject,
		Bucket:    n.Receipt.Action.BucketName,
		Key:       n.Receipt.Action.ObjectKey,
		Spam:      n.Receipt.SpamVerdict.Status,
		Virus:     n.Receipt.VirusVerdict.Status,
		SPF:       n.Receipt.SPFVerdict.Status,
		DKIM:      n.Receipt.DKIMVerdict.Status,
		DMARC:     n.Receipt.DMARCVerdict.Status,
	}, nil
}

const pass = "PASS"

func (r Received) Refusal(senders []string) error {
	if r.Virus != pass {
		return fmt.Errorf("the virus scan says %s", orNone(r.Virus))
	}
	if r.Spam != pass {
		return fmt.Errorf("the spam check says %s", orNone(r.Spam))
	}
	if r.SPF != pass {
		return fmt.Errorf("SPF says %s, so nothing vouches for the sender %s", orNone(r.SPF), r.Source)
	}
	for _, s := range senders {
		if strings.EqualFold(strings.TrimSpace(s), r.Source) {
			return nil
		}
	}
	return fmt.Errorf("%s is not one of the senders pocket-cfo takes mail from", r.Source)
}

func (r Received) GmailForwardingConfirmation() bool {
	if r.DMARC != pass || r.Virus != pass {
		return false
	}
	for _, from := range r.From {
		if addr, err := mail.ParseAddress(from); err == nil && strings.EqualFold(addr.Address, GmailForwardingSender) {
			return true
		}
	}
	return false
}

func orNone(status string) string {
	if status == "" {
		return "nothing"
	}
	return status
}
