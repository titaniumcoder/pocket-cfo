package invoicemail

import (
	"reflect"
	"testing"
)

func TestUnknownPlaceholdersNamesEachTypoOnce(t *testing.T) {
	got := UnknownPlaceholders("{number} {nummer} {due} {nummer} {total} { not one }")
	if want := []string{"{due}", "{nummer}"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFillLeavesTextAroundPlaceholdersAlone(t *testing.T) {
	got := fill("Rechnung {number} – PO {4711} – {title}", map[string]string{"number": "INV-1", "title": "Nov"})
	if got != "Rechnung INV-1 – PO {4711} – Nov" {
		t.Errorf("got %q", got)
	}
}
