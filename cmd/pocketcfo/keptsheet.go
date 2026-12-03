package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/inbound"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

const timesheetKeptDays = 30

var errTimesheetGone = errors.New("the timesheet has expired from the bucket")

func keptTimesheet(bucket, key, name string, stored time.Time) *invoice.Timesheet {
	day := time.Date(stored.Year(), stored.Month(), stored.Day(), 0, 0, 0, 0, time.UTC)
	return &invoice.Timesheet{
		Bucket: bucket, Key: key, Name: name,
		KeptUntil: types.SerializableDate{Time: day.AddDate(0, 0, timesheetKeptDays)},
	}
}

func timesheetGone(t *invoice.Timesheet, now time.Time) bool {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return today.After(t.KeptUntil.Time)
}

func (s *server) fetchTimesheet(ctx context.Context, t *invoice.Timesheet) (mail.Attachment, error) {
	if timesheetGone(t, time.Now()) {
		return mail.Attachment{}, errTimesheetGone
	}
	if s.inbound == nil {
		return mail.Attachment{}, errors.New("pocket-cfo has no S3 access here: INBOUND_SNS_TOPIC_ARN is unset")
	}
	raw, err := s.inbound.fetch(ctx, t.Bucket, t.Key)
	if err != nil {
		return mail.Attachment{}, err
	}
	contents, err := inbound.Read(raw)
	if err != nil {
		return mail.Attachment{}, err
	}
	for _, a := range contents.Attachments {
		if a.Name == t.Name {
			return mail.Attachment{Name: a.Name, ContentType: a.ContentType, Data: a.Data}, nil
		}
	}
	return mail.Attachment{}, fmt.Errorf("the stored mail has no attachment called %q", t.Name)
}

func (s *server) handleTimesheetDownload(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.uploadsSession(w, r); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), inboundTimeout)
	defer cancel()
	inv, _, err := s.committedInvoice(ctx, r.PathValue("number"))
	if errors.Is(err, fs.ErrNotExist) || (err == nil && inv.Timesheet == nil) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, "reading the invoice", err)
		return
	}
	a, err := s.fetchTimesheet(ctx, inv.Timesheet)
	if errors.Is(err, errTimesheetGone) {
		http.Error(w, fmt.Sprintf("%s was kept until %s and has expired from the bucket", inv.Timesheet.Name, inv.Timesheet.KeptUntil.Format("2006-01-02")), http.StatusGone)
		return
	}
	if err != nil {
		http.Error(w, "fetching the timesheet failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", a.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": a.Name}))
	w.Write(a.Data)
}
