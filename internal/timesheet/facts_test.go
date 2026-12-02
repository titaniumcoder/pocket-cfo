package timesheet

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

var clients = []Client{{Number: 1, LegalName: "Example Client AG"}, {Number: 2, LegalName: "Musterfirma GmbH"}}

func TestTheFirstReadKeepsHoursInHundredths(t *testing.T) {
	f, err := DecodeFirstRead("```json\n"+`{"client_name":"Musterfirma","recipient_number":2,"period_from":"2026-11-01","period_to":"2026-11-30",
		"entries":[{"date":"2026-11-03","description":"Ops","hours":7.5},{"date":"2026-11-04","description":"","hours":0.75}],"total_hours":8.25,"doubts":[]}`+"\n```", clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.RecipientNumber != 2 || f.PeriodFrom != "2026-11-01" || len(f.Entries) != 2 {
		t.Fatalf("facts = %+v", f)
	}
	if f.Entries[0].Hours != 750 || f.Entries[1].Hours != 75 || f.Total() != 825 {
		t.Errorf("hours = %v %v total %v, want 750 75 825", f.Entries[0].Hours, f.Entries[1].Hours, f.Total())
	}
	if len(f.Doubts) != 0 {
		t.Errorf("doubts = %v, want none for a sheet that adds up", f.Doubts)
	}
}

func TestATotalTheLinesDoNotReachIsADoubt(t *testing.T) {
	f, err := DecodeFirstRead(`{"recipient_number":1,"entries":[{"hours":60},{"hours":74}],"total_hours":136}`, clients)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Doubts) != 1 || !strings.Contains(f.Doubts[0], "136.00") || !strings.Contains(f.Doubts[0], "134.00") {
		t.Errorf("doubts = %v, want the 136 vs 134 mismatch named", f.Doubts)
	}
	if f.Total() != 13600 {
		t.Errorf("total = %v, want the stated 136.00 until the person decides", f.Total())
	}
}

func TestAnUnknownClientIsLeftOpenNotGuessed(t *testing.T) {
	f, err := DecodeFirstRead(`{"client_name":"Acme","recipient_number":7,"entries":[{"hours":1}]}`, clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.RecipientNumber != 0 || len(f.Doubts) == 0 {
		t.Errorf("facts = %+v, want no client and a doubt", f)
	}
	f, _ = DecodeFirstRead(`{"client_name":"Acme","recipient_number":null,"entries":[{"hours":1}]}`, clients)
	if f.RecipientNumber != 0 || len(f.Doubts) == 0 || !strings.Contains(f.Doubts[0], "Acme") {
		t.Errorf("facts = %+v, want the unmatched name in a doubt", f)
	}
}

func TestBadDatesAndEmptyLinesBecomeDoubts(t *testing.T) {
	f, err := DecodeFirstRead(`{"recipient_number":1,"period_from":"Nov 2026","entries":[{"date":"03.11.","hours":2},{"hours":0}]}`, clients)
	if err != nil {
		t.Fatal(err)
	}
	if f.PeriodFrom != "" || f.Entries[0].Date != "" || len(f.Entries) != 1 || len(f.Doubts) != 3 {
		t.Errorf("facts = %+v", f)
	}
}

func TestASheetWithoutHoursFails(t *testing.T) {
	if _, err := DecodeFirstRead(`{"client_name":"x","entries":[]}`, clients); err == nil {
		t.Error("want an error for a sheet with no hours")
	}
	if _, err := DecodeFirstRead(`I could not read this`, clients); err == nil {
		t.Error("want an error for prose")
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
