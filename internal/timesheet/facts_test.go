package timesheet

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

var clients = []Client{{Number: 1, LegalName: "Example Client AG"}, {Number: 2, LegalName: "Musterfirma GmbH"}}

func TestTheFirstReadTakesTheSheetsTotalInHundredths(t *testing.T) {
	f, err := DecodeFirstRead("```json\n"+`{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30","total_hours":136.25,"doubts":[]}`+"\n```", clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.RecipientNumber != 2 || f.PeriodFrom != "2026-11-01" || f.Total() != 13625 || len(f.Doubts) != 0 {
		t.Errorf("facts = %+v", f)
	}
}

func TestAnUnknownClientIsLeftOpenNotGuessed(t *testing.T) {
	f, err := DecodeFirstRead(`{"client_name":"Acme","recipient_number":7,"total_hours":1}`, clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.RecipientNumber != 0 || len(f.Doubts) == 0 {
		t.Errorf("facts = %+v, want no client and a doubt", f)
	}
	f, _ = DecodeFirstRead(`{"client_name":"Acme","recipient_number":null,"total_hours":1}`, clients)
	if f.RecipientNumber != 0 || len(f.Doubts) == 0 || !strings.Contains(f.Doubts[0], "Acme") {
		t.Errorf("facts = %+v, want the unmatched name in a doubt", f)
	}
}

func TestABadPeriodIsADoubt(t *testing.T) {
	f, err := DecodeFirstRead(`{"recipient_number":1,"period_from":"Nov 2026","total_hours":2,"doubts":["no total printed; summed the lines"]}`, clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.PeriodFrom != "" || len(f.Doubts) != 2 {
		t.Errorf("facts = %+v", f)
	}
}

func TestASheetWithoutATotalFails(t *testing.T) {
	for _, answer := range []string{`{"client_name":"x"}`, `{"client_name":"x","total_hours":0}`, `I could not read this`} {
		if _, err := DecodeFirstRead(answer, clients); err == nil {
			t.Errorf("want an error for %s", answer)
		}
	}
}

func TestHoursPrintWithTwoDecimals(t *testing.T) {
	for h, want := range map[Hours]string{13600: "136.00", 75: "0.75", 5: "0.05", -150: "-1.50"} {
		if got := h.String(); got != want {
			t.Errorf("%d.String() = %s, want %s", int(h), got, want)
		}
	}
}

func TestASpreadsheetReadsAsCellText(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	part := func(name, body string) {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	part("xl/sharedStrings.xml", `<sst><si><t>Date</t></si><si><t>Hours</t></si><si><r><t>Muster</t></r><r><t>firma</t></r></si></sst>`)
	part("xl/worksheets/sheet1.xml", `<worksheet><sheetData>
		<row><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
		<row><c r="A2"><v>46329</v></c><c r="B2"><v>7.5</v></c><c r="C2" t="s"><v>2</v></c><c r="D2" t="inlineStr"><is><t>note</t></is></c></row>
	</sheetData></worksheet>`)
	z.Close()
	text, err := SpreadsheetText(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := "Sheet 1:\nA1=Date\tB1=Hours\nA2=46329\tB2=7.5\tC2=Musterfirma\tD2=note\n"
	if text != want {
		t.Errorf("text =\n%q\nwant\n%q", text, want)
	}
	if _, err := SpreadsheetText([]byte("not a zip")); err == nil {
		t.Error("want an error for a file that is not an xlsx")
	}
}

func TestTheContractorsOwnNameIsNeverTakenAsTheClient(t *testing.T) {
	clients := []Client{{Number: 2, LegalName: "Musterfirma GmbH"}}
	f, err := DecodeFirstRead(`{"client_name":"rico metzger","recipient_number":2,"total_hours":94.25,"doubts":[]}`, clients, "Titanium Coder EOOD", "Rico Metzger")
	if err != nil {
		t.Fatal(err)
	}
	if f.ClientName != "" || f.RecipientNumber != 0 || len(f.Doubts) != 0 {
		t.Errorf("facts %+v", f)
	}
}

func TestASheetWithoutAClearClientProposesTheClosestOneAsADoubt(t *testing.T) {
	clients := []Client{{Number: 2, LegalName: "Musterfirma GmbH"}, {Number: 4, LegalName: "Rico Metzger (Test)"}}
	f, err := DecodeFirstRead(`{"client_name":"","recipient_number":null,"closest_recipient_number":4,"total_hours":94.25,"doubts":[]}`, clients, "Rico Metzger")
	if err != nil {
		t.Fatal(err)
	}
	if f.RecipientNumber != 4 || !f.Proposed || len(f.Doubts) != 1 || !strings.Contains(f.Doubts[0], "names no client; Rico Metzger (Test) is only the closest match") {
		t.Errorf("facts %+v", f)
	}
}

func TestAClearMatchIsNotMarkedAsAProposal(t *testing.T) {
	clients := []Client{{Number: 2, LegalName: "Musterfirma GmbH"}}
	f, _ := DecodeFirstRead(`{"client_name":"Musterfirma","recipient_number":2,"closest_recipient_number":2,"total_hours":1}`, clients)
	if f.RecipientNumber != 2 || f.Proposed || len(f.Doubts) != 0 {
		t.Errorf("facts %+v", f)
	}
}

func TestAClientThatCannotBeInvoicedIsNeverProposed(t *testing.T) {
	clients := []Client{{Number: 2, LegalName: "Musterfirma GmbH"}, {Number: 4, LegalName: "Broken AG", NotInvoiceable: "no VAT ID"}}
	if list := ClientList(clients); !strings.Contains(list, "4 — Broken AG (cannot be invoiced, never propose it: no VAT ID)") {
		t.Errorf("list:\n%s", list)
	}
	f, _ := DecodeFirstRead(`{"client_name":"","recipient_number":null,"closest_recipient_number":4,"total_hours":1}`, clients)
	if f.RecipientNumber != 0 || f.Proposed {
		t.Errorf("facts %+v", f)
	}
}
