package timesheet

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
)

func datedDraft() *invoice.InvoiceJson {
	d := oneLineDraft()
	d.IssueDate = types.SerializableDate{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
	d.DueDate = types.SerializableDate{Time: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)}
	d.Doubts = []string{"the 2 could be a 7", "no period on the sheet"}
	return d
}

const addedTravel = `{"message":"Added the travel costs.","title":"Musterfirma / Oktober 2026","issue_date":"2026-12-01","due_date":"2026-12-15",
	"lines":[{"type":"text","description":"Leistungen"},
	         {"type":"item","description":"Betrieb und Weiterentwicklung","quantity":120,"unit":"hrs","unit_price":75},
	         {"type":"item","description":"Reisekosten","quantity":1,"unit":"pauschal","unit_price":240}],
	"doubts":["the 2 could be a 7","a doubt the model made up"]}`

func TestAnInstructionCanAddLinesAndKeepsWhatItDidNotTouch(t *testing.T) {
	d := datedDraft()
	r, err := DecodeInstructed(addedTravel)
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyInstructed(d, r); err != nil {
		t.Fatal(err)
	}
	if len(d.Lines) != 3 || d.Lines[0].Type != "text" {
		t.Fatalf("lines = %+v", d.Lines)
	}
	kept, travel := d.Lines[1], d.Lines[2]
	if kept.Description.Bg == nil || *kept.Description.Bg != "Експлоатация" {
		t.Error("an untouched line lost its Bulgarian translation")
	}
	if *travel.Quantity != 100 || *travel.UnitPrice != 24000 || *travel.Unit != "pauschal" || travel.VatRate == nil || *travel.VatRate != 0 {
		t.Errorf("the new line = %+v", travel)
	}
	if travel.Description.Bg != nil {
		t.Error("a new line carries a translation the pipeline should write")
	}
	if strings.Join(d.Doubts, "|") != "the 2 could be a 7" {
		t.Errorf("doubts = %v, want only the one the instruction left open, and none added", d.Doubts)
	}
}

func TestAnInstructionCannotLeaveAnItemWithoutQuantityOrPrice(t *testing.T) {
	for _, line := range []string{
		`{"type":"item","description":"Reisekosten","unit_price":240}`,
		`{"type":"item","description":"Reisekosten","quantity":1}`,
		`{"type":"item","description":"","quantity":1,"unit_price":240}`,
		`{"type":"discount","description":"Rabatt","quantity":1,"unit_price":240}`,
	} {
		d := datedDraft()
		r, err := DecodeInstructed(`{"title":"T","issue_date":"2026-12-01","due_date":"2026-12-15","lines":[` + line + `]}`)
		if err != nil {
			t.Fatal(err)
		}
		if err := ApplyInstructed(d, r); err == nil {
			t.Errorf("%s was accepted", line)
		}
		if len(d.Lines) != 1 {
			t.Errorf("a refused instruction still changed the lines: %+v", d.Lines)
		}
	}
}

func TestAnInstructionCannotPutTheDueDateBeforeTheIssueDate(t *testing.T) {
	d := datedDraft()
	r, _ := DecodeInstructed(`{"title":"T","issue_date":"2026-12-15","due_date":"2026-12-01","lines":[{"description":"x","quantity":1,"unit_price":1}]}`)
	if err := ApplyInstructed(d, r); err == nil {
		t.Error("a due date before the issue date was accepted")
	}
}

func TestTheInstructionMessageCarriesTheDraftInDecimalUnits(t *testing.T) {
	var state map[string]any
	if err := json.Unmarshal([]byte(InstructMessage(datedDraft(), "add travel")), &state); err != nil {
		t.Fatal(err)
	}
	line := state["lines"].([]any)[0].(map[string]any)
	if line["quantity"] != 120.0 || line["unit_price"] != 75.0 || state["instruction"] != "add travel" || state["issue_date"] != "2026-12-01" {
		t.Errorf("state = %v", state)
	}
}
