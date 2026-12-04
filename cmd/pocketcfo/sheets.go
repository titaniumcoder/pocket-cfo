package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/api"
	"github.com/titaniumcoder/pocket-cfo/internal/draft"
	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/issuer"
	"github.com/titaniumcoder/pocket-cfo/internal/timesheet"
)

const sheetReadTimeout = 3 * time.Minute

const sheetJobsKept = time.Hour

type sheetOutcome struct {
	Number   string
	Client   string
	Title    string
	Hours    timesheet.Hours
	Total    int64
	Currency string
	Doubts   []string
	Refusal  string
}

func (o sheetOutcome) drafted() bool { return o.Number != "" }

type sheetJob struct {
	ID       string
	Name     string
	By       string
	Started  time.Time
	Done     bool
	Outcome  sheetOutcome
	finished time.Time
}

type sheetJobs struct {
	mu   sync.Mutex
	jobs map[string]*sheetJob
}

func newSheetJobs() *sheetJobs {
	return &sheetJobs{jobs: map[string]*sheetJob{}}
}

func (j *sheetJobs) add(name, by string) *sheetJob {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.forgetOldJobs()
	job := &sheetJob{ID: randomID(), Name: name, By: by, Started: time.Now()}
	j.jobs[job.ID] = job
	return job
}

func (j *sheetJobs) finish(job *sheetJob, outcome sheetOutcome) {
	j.mu.Lock()
	defer j.mu.Unlock()
	job.Done, job.Outcome, job.finished = true, outcome, time.Now()
}

func (j *sheetJobs) list() []sheetJob {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.forgetOldJobs()
	out := make([]sheetJob, 0, len(j.jobs))
	for _, job := range j.jobs {
		out = append(out, *job)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Started.After(out[b].Started) })
	return out
}

func (j *sheetJobs) busy() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	n := 0
	for _, job := range j.jobs {
		if !job.Done {
			n++
		}
	}
	return n
}

func (j *sheetJobs) forgetOldJobs() {
	for id, job := range j.jobs {
		if job.Done && time.Since(job.finished) > sheetJobsKept {
			delete(j.jobs, id)
		}
	}
}

func randomID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (s *server) startSheet(name string, data []byte, kept *invoice.Timesheet, by string, then func(sheetOutcome)) {
	job := s.sheets.add(name, by)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), sheetReadTimeout)
		defer cancel()
		outcome := s.draftFromSheet(ctx, name, data, kept)
		s.sheets.finish(job, outcome)
		if outcome.drafted() {
			log.Printf("sheets: %s from %s is draft %s", name, by, outcome.Number)
		} else {
			log.Printf("sheets: %s from %s not drafted: %s", name, by, outcome.Refusal)
		}
		if then != nil {
			then(outcome)
		}
	}()
}

func (s *server) draftFromSheet(ctx context.Context, name string, data []byte, kept *invoice.Timesheet) sheetOutcome {
	if s.llm == nil {
		return sheetOutcome{Refusal: "nothing reads timesheets: OPENAI_API_KEY is unset"}
	}
	store := s.apiService().Store
	if store == nil {
		return sheetOutcome{Refusal: "nothing can commit the draft: GITHUB_DATA_TOKEN is unset"}
	}
	facts, clients, err := s.firstRead(ctx, name, data)
	if err != nil {
		return sheetOutcome{Refusal: "the sheet could not be read: " + err.Error()}
	}
	if facts.RecipientNumber == 0 {
		return sheetOutcome{Refusal: unknownClientRefusal(facts)}
	}
	session := &timesheet.Session{Facts: facts}
	session.Begin(s.timesheetStart(facts.RecipientNumber, clients))
	if session.Draft == nil {
		return sheetOutcome{Refusal: session.Stopped}
	}
	doubts := []string{}
	if err := s.fitLines(ctx, session); err != nil {
		doubts = append(doubts, "The model could not fit the lines to the sheet ("+err.Error()+"); check every line's hours.")
	}
	session.Draft.Doubts = append(doubts, openDoubts(session)...)
	session.Draft.Timesheet = kept
	if err := s.commitNewDraft(ctx, store, session.Draft, "from timesheet "+name); err != nil {
		return sheetOutcome{Refusal: "committing the draft failed: " + err.Error()}
	}
	v := describeDraft(session.Draft, s.clientName(facts.RecipientNumber))
	return sheetOutcome{
		Number: session.Draft.Number, Client: v.Client, Title: v.Title, Hours: facts.Total(),
		Total: v.Total, Currency: v.Currency, Doubts: session.Draft.Doubts,
	}
}

func unknownClientRefusal(f timesheet.Facts) string {
	if strings.TrimSpace(f.ClientName) == "" {
		return "client not recognised: the sheet names no client. Add the client to data/recipients and send the sheet again."
	}
	return fmt.Sprintf("client not recognised: %s. Add the client to data/recipients (or correct its legal name) and send the sheet again.", f.ClientName)
}

func (s *server) firstRead(ctx context.Context, name string, data []byte) (timesheet.Facts, []timesheet.Client, error) {
	clients, err := s.timesheetClients()
	if err != nil {
		return timesheet.Facts{}, nil, fmt.Errorf("reading the clients: %v", err)
	}
	contractor := s.contractorNames()
	parts, err := timesheetParts(name, data, timesheet.ClientList(clients)+"\n\n"+timesheet.ContractorLine(contractor))
	if err != nil {
		return timesheet.Facts{}, nil, err
	}
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.FirstReadPrompt},
		{Role: "user", Parts: parts},
	}, nil)
	if err != nil {
		return timesheet.Facts{}, nil, err
	}
	facts, err := timesheet.DecodeFirstRead(out.Message.Content, clients, contractor...)
	return facts, clients, err
}

func (s *server) contractorNames() []string {
	var iss issuer.IssuerJson
	if err := readJSON(filepath.Join(dataDir, "issuer.json"), &iss); err != nil {
		return nil
	}
	names := []string{iss.LegalName}
	if iss.MailSignature != nil {
		names = append(names, iss.MailSignature.Name)
	}
	return names
}

func (s *server) fitLines(ctx context.Context, session *timesheet.Session) error {
	out, err := s.llm.Complete(ctx, []llm.Message{
		{Role: "system", Content: timesheet.TurnPrompt},
		{Role: "user", Content: session.TurnMessage(s.clientName(session.Facts.RecipientNumber))},
	}, nil)
	if err != nil {
		return err
	}
	reply, err := timesheet.DecodeReply(out.Message.Content)
	if err != nil {
		return err
	}
	session.TakeReply(reply)
	return nil
}

func openDoubts(session *timesheet.Session) []string {
	var doubts []string
	seen := map[string]bool{}
	for _, q := range session.OpenQuestions() {
		text := strings.TrimSpace(q.Text)
		if text != "" && !seen[text] {
			seen[text] = true
			doubts = append(doubts, text)
		}
	}
	return doubts
}

func (s *server) commitNewDraft(ctx context.Context, store api.Store, inv *invoice.InvoiceJson, origin string) error {
	s.draftCommits.Lock()
	defer s.draftCommits.Unlock()
	taken, err := store.List(ctx, repoInvoicesDir)
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		return err
	}
	inv.Number = draft.NextNumberAfter(taken)
	raw, err := checkedDraft(inv)
	if err != nil {
		return fmt.Errorf("the draft would not validate: %v", err)
	}
	if _, err = store.Put(ctx, draftPath(inv.Number), raw, "", fmt.Sprintf("invoices: draft %s %s", inv.Number, origin)); err != nil {
		return err
	}
	s.forgetWhatIsDeployed()
	return nil
}
