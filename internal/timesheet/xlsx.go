package timesheet

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const maxSpreadsheetPart = 16 << 20

type sharedStrings struct {
	Items []struct {
		Text string `xml:"t"`
		Runs []struct {
			Text string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}

type worksheet struct {
	Rows []struct {
		Cells []struct {
			Ref    string `xml:"r,attr"`
			Type   string `xml:"t,attr"`
			Value  string `xml:"v"`
			Inline struct {
				Text string `xml:"t"`
			} `xml:"is"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

var worksheetPart = regexp.MustCompile(`^xl/worksheets/sheet(\d+)\.xml$`)

func SpreadsheetText(data []byte) (string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("not a readable .xlsx file: %w", err)
	}
	parts := map[string]*zip.File{}
	var sheets []int
	for _, f := range archive.File {
		parts[f.Name] = f
		if m := worksheetPart.FindStringSubmatch(f.Name); m != nil {
			n, _ := strconv.Atoi(m[1])
			sheets = append(sheets, n)
		}
	}
	if len(sheets) == 0 {
		return "", fmt.Errorf("the .xlsx file holds no worksheet")
	}
	sort.Ints(sheets)
	shared, err := readShared(parts["xl/sharedStrings.xml"])
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for _, n := range sheets {
		var ws worksheet
		if err := decodePart(parts[fmt.Sprintf("xl/worksheets/sheet%d.xml", n)], &ws); err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "Sheet %d:\n", n)
		for _, row := range ws.Rows {
			var cells []string
			for _, c := range row.Cells {
				if text := cellText(c.Type, c.Value, c.Inline.Text, shared); text != "" {
					cells = append(cells, c.Ref+"="+text)
				}
			}
			if len(cells) > 0 {
				out.WriteString(strings.Join(cells, "\t") + "\n")
			}
		}
	}
	return out.String(), nil
}

func cellText(kind, value, inline string, shared []string) string {
	switch kind {
	case "s":
		i, err := strconv.Atoi(value)
		if err != nil || i < 0 || i >= len(shared) {
			return ""
		}
		return shared[i]
	case "inlineStr":
		return inline
	}
	return value
}

func readShared(f *zip.File) ([]string, error) {
	if f == nil {
		return nil, nil
	}
	var ss sharedStrings
	if err := decodePart(f, &ss); err != nil {
		return nil, err
	}
	out := make([]string, len(ss.Items))
	for i, item := range ss.Items {
		if item.Text != "" {
			out[i] = item.Text
			continue
		}
		var b strings.Builder
		for _, r := range item.Runs {
			b.WriteString(r.Text)
		}
		out[i] = b.String()
	}
	return out, nil
}

func decodePart(f *zip.File, into any) error {
	if f == nil {
		return fmt.Errorf("the .xlsx file is missing a part it refers to")
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, maxSpreadsheetPart+1))
	if err != nil {
		return err
	}
	if len(raw) > maxSpreadsheetPart {
		return fmt.Errorf("%s is larger than a timesheet can be", f.Name)
	}
	return xml.Unmarshal(raw, into)
}
