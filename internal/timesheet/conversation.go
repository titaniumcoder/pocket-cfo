package timesheet

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

const (
	FromApp  = "app"
	FromYou  = "you"
	FromNote = "note"

	KindAsked  = ""
	KindDoubt  = "doubt"
	KindClient = "client"

	CheckedOption = "Checked"
	maxTurns      = 60
)

type Question struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind,omitempty"`
	Text     string   `json:"text"`
	Options  []string `json:"options,omitempty"`
	Answer   string   `json:"answer,omitempty"`
	Resolved bool     `json:"resolved,omitempty"`
}

type Turn struct {
	From      string     `json:"from"`
	Text      string     `json:"text"`
	Questions []Question `json:"questions,omitempty"`
}

type Session struct {
	Facts     Facts                `json:"facts"`
	Draft     *invoice.InvoiceJson `json:"draft,omitempty"`
	Template  []invoice.Line       `json:"template,omitempty"`
	History   []Past               `json:"history,omitempty"`
	Turns     []Turn               `json:"turns,omitempty"`
	Stopped   string               `json:"stopped,omitempty"`
	Committed string               `json:"committed,omitempty"`
}

type Past struct {
	Number    string     `json:"number"`
	IssueDate string     `json:"issue_date"`
	Title     string     `json:"title"`
	Lines     []PastLine `json:"lines"`
}

type PastLine struct {
	Description string `json:"description"`
	Hours       string `json:"hours,omitempty"`
	Unit        string `json:"unit,omitempty"`
	Rate        string `json:"rate,omitempty"`
}

type Start struct {
	Draft   *invoice.InvoiceJson
	History []Past
	Clients []Client
	NoDraft string
}

func (s *Session) OpenQuestions() []Question {
	var open []Question
	for _, t := range s.Turns {
		for _, q := range t.Questions {
			if !q.Resolved {
				open = append(open, q)
			}
		}
	}
	return open
}

func (s *Session) ReadyToCommit() bool {
	return s.Draft != nil && s.Stopped == "" && s.Committed == "" && len(s.OpenQuestions()) == 0
}

func (s *Session) Say(from, text string, questions ...Question) {
	turn := Turn{From: from, Text: text}
	for i, q := range questions {
		q.ID = fmt.Sprintf("q%d-%d", len(s.Turns)+1, i+1)
		turn.Questions = append(turn.Questions, q)
	}
	s.Turns = append(s.Turns, turn)
	if len(s.Turns) > maxTurns {
		s.Turns = s.Turns[len(s.Turns)-maxTurns:]
	}
}

func (s *Session) question(id string) *Question {
	for ti := range s.Turns {
		for qi := range s.Turns[ti].Questions {
			if s.Turns[ti].Questions[qi].ID == id {
				return &s.Turns[ti].Questions[qi]
			}
		}
	}
	return nil
}

func (s *Session) Begin(start Start) {
	s.retireQuestionsAboutAnEarlierDraft()
	s.Draft, s.History, s.Template, s.Stopped = nil, start.History, nil, ""
	if start.NoDraft != "" {
		s.Stopped = start.NoDraft
		s.Say(FromApp, start.NoDraft)
		return
	}
	if start.Draft == nil {
		s.Say(FromApp, "Which client is this sheet for?", clientQuestion(s.Facts, start.Clients))
		return
	}
	s.Draft = start.Draft
	s.Template = cloneLines(start.Draft.Lines)
	s.Facts.RecipientNumber = start.Draft.Recipient.Number
	billable := billableIndexes(s.Draft.Lines)
	switch {
	case len(billable) == 1:
		q := int(s.Facts.Total())
		s.Draft.Lines[billable[0]].Quantity = &q
		s.Say(FromNote, fmt.Sprintf("Started from %s: one line, now %s h.", lastNumber(start.History), s.Facts.Total()))
	default:
		s.Say(FromNote, fmt.Sprintf("Started from %s, which has %d billed lines; their hours are still the old ones.", lastNumber(start.History), len(billable)))
		s.Say(FromApp, "", Question{Text: fmt.Sprintf("How should the %s h split over the %d lines?", s.Facts.Total(), len(billable))})
	}
	var doubts []Question
	asked := s.doubtsAlreadyAsked()
	for _, d := range s.Facts.Doubts {
		if !asked[d] {
			doubts = append(doubts, Question{Kind: KindDoubt, Text: d, Options: []string{CheckedOption}})
		}
	}
	if len(doubts) > 0 {
		s.Say(FromApp, "Please check these against your sheet. Correct any value above, then mark it checked.", doubts...)
	}
}

func (s *Session) retireQuestionsAboutAnEarlierDraft() {
	for ti := range s.Turns {
		for qi := range s.Turns[ti].Questions {
			q := &s.Turns[ti].Questions[qi]
			if !q.Resolved && q.Kind != KindDoubt {
				q.Resolved = true
			}
		}
	}
}

func (s *Session) doubtsAlreadyAsked() map[string]bool {
	asked := map[string]bool{}
	for _, t := range s.Turns {
		for _, q := range t.Questions {
			if q.Kind == KindDoubt {
				asked[q.Text] = true
			}
		}
	}
	return asked
}

func clientQuestion(f Facts, clients []Client) Question {
	text := "The sheet names no client I know."
	if f.ClientName != "" {
		text = fmt.Sprintf("The sheet says %q, which matches none of the clients.", f.ClientName)
	}
	q := Question{Kind: KindClient, Text: text}
	for _, c := range clients {
		q.Options = append(q.Options, ClientOption(c))
	}
	return q
}

func ClientOption(c Client) string { return fmt.Sprintf("%s (#%d)", c.LegalName, c.Number) }

func ClientFromOption(option string, clients []Client) (Client, bool) {
	for _, c := range clients {
		if ClientOption(c) == option {
			return c, true
		}
	}
	return Client{}, false
}

func lastNumber(history []Past) string {
	if len(history) == 0 {
		return "the last invoice"
	}
	return history[0].Number
}

type Answered struct {
	Question Question
	NeedsApp bool
}

func (s *Session) Answer(id, answer string) (Answered, error) {
	q := s.question(id)
	if q == nil {
		return Answered{}, fmt.Errorf("no question %s", id)
	}
	if q.Resolved {
		return Answered{}, fmt.Errorf("question %s is already settled", id)
	}
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return Answered{}, fmt.Errorf("an empty answer settles nothing")
	}
	q.Answer, q.Resolved = answer, true
	settled := *q
	s.Say(FromYou, answer)
	return Answered{Question: settled, NeedsApp: settled.Kind == KindAsked}, nil
}

type Reply struct {
	Message   string `json:"message"`
	Questions []struct {
		Text    string   `json:"text"`
		Options []string `json:"options"`
	} `json:"questions"`
	Resolved []string `json:"resolved"`
	Changes  Changes  `json:"changes"`
}

type Changes struct {
	Title *string      `json:"title"`
	Lines []LineChange `json:"lines"`
}

type LineChange struct {
	Description string  `json:"description"`
	Hours       float64 `json:"hours"`
}

func DecodeReply(answer string) (Reply, error) {
	var r Reply
	if err := json.Unmarshal([]byte(jsonObjectIn(answer)), &r); err != nil {
		return Reply{}, fmt.Errorf("the answer does not parse as a reply: %v", err)
	}
	return r, nil
}

func (s *Session) TakeReply(r Reply) {
	for _, id := range r.Resolved {
		if q := s.question(id); q != nil && q.Kind == KindAsked && !q.Resolved {
			q.Resolved = true
		}
	}
	notes := s.apply(r.Changes)
	var asked []Question
	for _, q := range r.Questions {
		if text := strings.TrimSpace(q.Text); text != "" {
			asked = append(asked, Question{Text: text, Options: q.Options})
		}
	}
	message := strings.TrimSpace(r.Message)
	if message != "" || len(asked) > 0 {
		s.Say(FromApp, message, asked...)
	}
	for _, n := range notes {
		s.Say(FromNote, n)
	}
}

func (s *Session) apply(c Changes) []string {
	if s.Draft == nil {
		return nil
	}
	var notes []string
	if c.Title != nil {
		if title := strings.TrimSpace(*c.Title); title != "" && title != s.Draft.Title {
			s.Draft.Title = title
			notes = append(notes, "Title: "+title)
		}
	}
	if len(c.Lines) > 0 {
		lines, dropped := s.linesFrom(c.Lines)
		if len(lines) > 0 {
			s.Draft.Lines = lines
			notes = append(notes, fmt.Sprintf("Lines updated: %d billed, %s h in total.", len(billableIndexes(lines)), billedHours(lines)))
		}
		notes = append(notes, dropped...)
	}
	return notes
}

func (s *Session) linesFrom(changes []LineChange) ([]invoice.Line, []string) {
	var dropped []string
	var wanted []LineChange
	for i, c := range changes {
		if HoursOf(c.Hours) <= 0 {
			dropped = append(dropped, fmt.Sprintf("Proposed line %d had no hours and was left out.", i+1))
			continue
		}
		wanted = append(wanted, c)
	}
	template := s.Template
	billable := billableIndexes(template)
	if len(wanted) == 0 || len(billable) == 0 {
		return nil, dropped
	}
	var out []invoice.Line
	next := 0
	for i, l := range template {
		if l.Type == invoice.LineTypeText {
			out = append(out, cloneLine(l))
			continue
		}
		if next >= len(wanted) {
			continue
		}
		out = append(out, s.billedLine(template[i], wanted[next]))
		next++
		if i == billable[len(billable)-1] {
			for ; next < len(wanted); next++ {
				out = append(out, s.billedLine(template[i], wanted[next]))
			}
		}
	}
	return out, dropped
}

func (s *Session) billedLine(base invoice.Line, c LineChange) invoice.Line {
	line := cloneLine(base)
	q := int(HoursOf(c.Hours))
	line.Quantity = &q
	description := strings.TrimSpace(c.Description)
	if current, _ := base.Description.Get(s.Draft.Language); description != "" && description != current {
		line.Description = invoice.LocalizedString{}
		line.Description.Set(s.Draft.Language, description)
	}
	return line
}

func billableIndexes(lines []invoice.Line) []int {
	var idx []int
	for i, l := range lines {
		if l.Type != invoice.LineTypeText {
			idx = append(idx, i)
		}
	}
	return idx
}

func billedHours(lines []invoice.Line) Hours {
	var sum Hours
	for _, l := range lines {
		if l.Type != invoice.LineTypeText && l.Quantity != nil {
			sum += Hours(*l.Quantity)
		}
	}
	return sum
}

func cloneLines(lines []invoice.Line) []invoice.Line {
	out := make([]invoice.Line, len(lines))
	for i, l := range lines {
		out[i] = cloneLine(l)
	}
	return out
}

func cloneLine(l invoice.Line) invoice.Line {
	raw, _ := json.Marshal(l)
	var c invoice.Line
	json.Unmarshal(raw, &c)
	return c
}
