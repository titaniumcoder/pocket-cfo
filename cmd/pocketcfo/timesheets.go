package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
)

const timesheetKind = "timesheet"

var timesheetExtension = regexp.MustCompile(`(?i)\.(csv|txt|pdf|xlsx|png|jpe?g|webp|gif|heic)$`)

type timesheetUpload struct {
	Facts timesheet.Facts `json:"facts"`
}

func uploadKind(form string) string {
	if form == timesheetKind {
		return timesheetKind
	}
	return ""
}

func refuseUnreadable(name, kind string) error {
	if kind == timesheetKind {
		if !timesheetExtension.MatchString(name) {
			return fmt.Errorf("%s is not a timesheet pocket-cfo can read (pdf, xlsx, csv or a photo)", name)
		}
		return nil
	}
	if !uploadExtension.MatchString(name) {
		return fmt.Errorf("%s is not a statement pocket-cfo can read (csv, txt, pdf or a photo)", name)
	}
	return nil
}

func (s *server) timesheetClients() ([]timesheet.Client, error) {
	recipients, err := stats.LoadRecipients(recipientsDir)
	if err != nil {
		return nil, err
	}
	clients := make([]timesheet.Client, 0, len(recipients))
	for _, r := range recipients {
		clients = append(clients, timesheet.Client{Number: r.Number, LegalName: r.LegalName})
	}
	return clients, nil
}

func (s *server) readTimesheet(ctx context.Context, meta *uploadMeta) error {
	clients, err := s.timesheetClients()
	if err != nil {
		return fmt.Errorf("reading the clients: %v", err)
	}
	original, err := os.ReadFile(s.uploads.originalPath(*meta))
	if err != nil {
		return err
	}
	parts, err := timesheetParts(meta.Name, original, timesheet.ClientList(clients))
	if err != nil {
		return err
	}
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.FirstReadPrompt},
		{Role: "user", Parts: parts},
	}, nil)
	if err != nil {
		return err
	}
	facts, err := timesheet.DecodeFirstRead(out.Message.Content, clients)
	if err != nil {
		return err
	}
	meta.Timesheet = &timesheetUpload{Facts: facts}
	return nil
}

func timesheetParts(name string, original []byte, clients string) ([]llm.Part, error) {
	intro := "The clients:\n" + clients
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return []llm.Part{llm.TextPart(intro), llm.FilePart(name, "application/pdf", original)}, nil
	case ".xlsx":
		text, err := timesheet.SpreadsheetText(original)
		if err != nil {
			return nil, err
		}
		return []llm.Part{llm.TextPart(intro + "\n\nThe spreadsheet, one row per line, cells as REF=value:\n\n" + text)}, nil
	case ".csv", ".txt":
		return []llm.Part{llm.TextPart(intro + "\n\nThe sheet:\n\n" + string(original))}, nil
	}
	return []llm.Part{llm.TextPart(intro), llm.ImagePart(uploadMIME(name), original)}, nil
}

type timesheetView struct {
	Header  webui.Header
	Upload  uploadMeta
	Facts   timesheet.Facts
	Client  string
	Parsing bool
}

func (s *server) handleTimesheet(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.uploadsSession(w, r)
	if !ok {
		return
	}
	meta, err := s.uploads.load(r.PathValue("id"))
	if err != nil || meta.Kind != timesheetKind {
		http.NotFound(w, r)
		return
	}
	view := timesheetView{
		Header:  s.header(sess, webui.PageUploads, webui.ParsePeriod("", "")),
		Upload:  meta,
		Parsing: s.llm != nil,
	}
	if meta.Timesheet != nil {
		view.Facts = meta.Timesheet.Facts
		view.Client = s.clientName(view.Facts.RecipientNumber)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.timesheetTmpl.Execute(w, view); err != nil {
		serverError(w, r, "rendering the timesheet", err)
	}
}

func (s *server) clientName(number int) string {
	if number == 0 {
		return ""
	}
	clients, err := s.timesheetClients()
	if err != nil {
		return fmt.Sprintf("#%d", number)
	}
	for _, c := range clients {
		if c.Number == number {
			return fmt.Sprintf("%s (#%d)", c.LegalName, c.Number)
		}
	}
	return fmt.Sprintf("#%d", number)
}
