package testkit

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Sheet is one printed page, measured in points.
type Sheet struct {
	Width, Height float64
	Marks         map[string]Mark
}

// Mark is where a word that MarkWords marked stands on its sheet, counted from the bottom left.
type Mark struct {
	Left, Bottom, Right, Top float64
}

// MarkWords makes window.mark(element, name), which turns the first words of an element into a link,
// and window.markEnd for the last ones. A PDF keeps links readable, with their page and place.
func (b *Browser) MarkWords() {
	b.t.Helper()
	Value[bool](b, `(() => {
		const wrap = (element, name, last) => {
			const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT), texts = [];
			while (walker.nextNode()) if (walker.currentNode.data.trim()) texts.push(walker.currentNode);
			const text = texts.at(last ? -1 : 0), link = document.createElement("a");
			link.href = "https://mark.example/" + name;
			text.before(link);
			link.append(text);
		};
		window.mark = (element, name) => wrap(element, name, false);
		window.markEnd = (element, name) => wrap(element, name, true);
		return true;
	})()`)
}

// Print makes the PDF that the print dialog of Chrome would make: without background colours.
func (b *Browser) Print() []Sheet {
	b.t.Helper()
	ownPageSize := true
	pdf, err := chromedp.Run(b.Ctx, chromedp.Action[page.PrintToPDFResult](func(ctx context.Context, t *chromedp.Target) (page.PrintToPDFResult, error) {
		return cdp.Call(ctx, t, page.PrintToPDF, page.PrintToPDFParams{PreferCSSPageSize: &ownPageSize})
	}))
	if err != nil {
		b.t.Fatal(err)
	}
	return b.sheets(string(pdf.Data))
}

var (
	pdfRoot    = regexp.MustCompile(`/Pages (\d+) 0 R`)
	pdfList    = regexp.MustCompile(`/(Kids|Annots) \[([^\]]*)\]`)
	pdfItem    = regexp.MustCompile(`(\d+) 0 R`)
	pdfSize    = regexp.MustCompile(`/MediaBox \[0 0 ([\d.]+) ([\d.]+)\]`)
	pdfMark    = regexp.MustCompile(`/URI \(https://mark\.example/([^)]*)\)`)
	pdfOutline = regexp.MustCompile(`/Rect \[([\d.-]+) ([\d.-]+) ([\d.-]+) ([\d.-]+)\]`)
)

func (b *Browser) sheets(pdf string) []Sheet {
	b.t.Helper()
	// Cut by hand: a regular expression over the whole file is far too slow with the race detector.
	objects := map[string]string{}
	for chunk := range strings.SplitSeq(pdf, "\nendobj\n") {
		if head, body, ok := strings.Cut(chunk, " 0 obj\n"); ok {
			objects[head[strings.LastIndexByte(head, '\n')+1:]] = body
		}
	}
	number := func(text string) float64 {
		n, err := strconv.ParseFloat(text, 64)
		if err != nil {
			b.t.Fatal(err)
		}
		return n
	}
	listed := func(object, name string) (items []string) {
		for _, list := range pdfList.FindAllStringSubmatch(object, -1) {
			if list[1] == name {
				for _, item := range pdfItem.FindAllStringSubmatch(list[2], -1) {
					items = append(items, objects[item[1]])
				}
			}
		}
		return items
	}
	var sheets []Sheet
	var walk func(node string)
	walk = func(node string) {
		if kids := listed(node, "Kids"); kids != nil {
			for _, kid := range kids {
				walk(kid)
			}
			return
		}
		size := pdfSize.FindStringSubmatch(node)
		if size == nil {
			b.t.Fatalf("the PDF has a page without a size: %s", node)
		}
		sheet := Sheet{Width: number(size[1]), Height: number(size[2]), Marks: map[string]Mark{}}
		for _, annotation := range listed(node, "Annots") {
			name, r := pdfMark.FindStringSubmatch(annotation), pdfOutline.FindStringSubmatch(annotation)
			if name != nil && r != nil {
				sheet.Marks[name[1]] = Mark{number(r[1]), number(r[2]), number(r[3]), number(r[4])}
			}
		}
		sheets = append(sheets, sheet)
	}
	root := pdfRoot.FindStringSubmatch(pdf[strings.LastIndex(pdf, "/Type /Catalog"):])
	if root == nil {
		b.t.Fatal("this is no PDF that can be read")
	}
	walk(objects[root[1]])
	return sheets
}
