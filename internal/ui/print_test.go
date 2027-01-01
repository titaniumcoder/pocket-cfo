package ui_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/print-stylesheet.md. Each test has the title of its case.

const longTableRows = 12

func TestPaper(t *testing.T) {
	onPaper := func(b *testkit.Browser, mode string) {
		b.Do(testkit.Send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Media:    "print",
			Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}},
		}))
	}
	// Every page: before the login, after it, and at an address that does not exist.
	everyPage := func(t *testing.T, mode string, check func(b *testkit.Browser, where string)) {
		t.Helper()
		b := testkit.Open(t)
		visit := func(path, where string) {
			b.Open(path, mode)
			onPaper(b, mode)
			check(b, where)
		}
		visit("/", "login page")
		b.LogIn()
		visit("/", "home page")
		visit("/components", "component page")
		b.Do(chromedp.Navigate(b.URL + "/does/not/exist"))
		check(b, "not found page")
	}
	// A page with a long table, made from the invoices of the component page. Each row has six lines.
	longTable := func(t *testing.T) *testkit.Browser {
		t.Helper()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/components", "light")
		b.MarkWords()
		testkit.Value[bool](b, fmt.Sprintf(`(() => {
			const table = document.querySelector(".mode.light table"), body = table.tBodies[0], example = body.rows[0];
			while (body.rows.length) body.rows[0].remove();
			for (let i = 0; i < %d; i++) {
				const row = example.cloneNode(true), client = row.cells[1];
				for (let line = 2; line <= 6; line++) client.append(document.createElement("br"), "Line " + line);
				mark(client, "top-" + i);
				markEnd(client, "bottom-" + i);
				body.append(row);
			}
			mark(table.tHead.rows[0].cells[0], "head");
			mark(table.tFoot.rows[0].cells[0], "total");
			return true;
		})()`, longTableRows))
		return b
	}
	const (
		atTheTop    = `document.querySelector(".mode.light")`
		inTheTable  = `document.querySelector(".mode.light table tbody tr:nth-last-child(2) td")`
		pageInSteps = 900
	)
	// Pushes everything after a place down in small steps, so a page ends once at every spot. A push
	// at the top moves only what is before the first page break in small steps, as later pages start
	// afresh. A push in the table does the same for its end and what follows it.
	// The tests that use it run one at a time: printing this often would starve the other tests.
	everyBreak := func(b *testkit.Browser, place string, check func(push int, sheets []testkit.Sheet)) {
		testkit.Value[bool](b, `(() => {
			window.push = document.createElement("div");
			`+place+`.prepend(window.push);
			return true;
		})()`)
		for push := 0; push <= pageInSteps; push += 24 {
			testkit.Value[bool](b, fmt.Sprintf(`push.style.blockSize = "%dpx", true`, push))
			check(push, b.Print())
		}
		testkit.Value[bool](b, `push.remove(), true`)
	}
	// A mark that runs over two pages is on both.
	sheetsWith := func(t *testing.T, sheets []testkit.Sheet, name string) (found []int) {
		t.Helper()
		for i, sheet := range sheets {
			if _, ok := sheet.Marks[name]; ok {
				found = append(found, i)
			}
		}
		if found == nil {
			t.Fatalf("%q is not printed", name)
		}
		return found
	}
	sheetOf := func(t *testing.T, sheets []testkit.Sheet, name string) int {
		t.Helper()
		found := sheetsWith(t, sheets, name)
		if len(found) > 1 {
			t.Fatalf("%q is printed on %d pages", name, len(found))
		}
		return found[0]
	}

	t.Run("On paper everything is light, whatever mode the app is in", func(t *testing.T) {
		t.Parallel()
		everyPage(t, "dark", func(b *testkit.Browser, where string) {
			t.Helper()
			for _, chosen := range []string{"", "dark"} {
				// The app has no switch yet, so the test sets the mode on the page itself.
				testkit.Value[bool](b, `document.documentElement.style.colorScheme = "`+chosen+`", true`)
				for _, p := range testkit.Value[[]string](b, `(() => {
					const sum = colour => colour.match(/[\d.]+/g).slice(0, 3).reduce((all, part) => all + +part, 0);
					const problems = [];
					if (getComputedStyle(document.documentElement).backgroundColor !== "rgb(255, 255, 255)") problems.push("the paper is not white");
					for (const e of document.body.querySelectorAll("*")) {
						if (!e.checkVisibility()) continue;
						const style = getComputedStyle(e), name = e.outerHTML.slice(0, 100);
						const words = [...e.childNodes].some(n => n.nodeType === Node.TEXT_NODE && n.data.trim());
						if (words && sum(style.color) > 450) problems.push("light text: " + name);
						if (style.backgroundColor !== "rgba(0, 0, 0, 0)" && sum(style.backgroundColor) < 600 && !e.matches(".swatch")) problems.push("dark background: " + name);
					}
					return problems;
				})()`) {
					t.Errorf("%s, chosen %q: %s", where, chosen, p)
				}
			}
		})
	})

	t.Run("On paper there are no menus and no buttons", func(t *testing.T) {
		t.Parallel()
		everyPage(t, "light", func(b *testkit.Browser, where string) {
			t.Helper()
			got := testkit.Value[string](b, `document.body.innerText`)
			for _, control := range []string{"Log in", "Log out", "Back to the start", "Dangerous", "Keyboard\t", "Top bar", "Buttons"} {
				if strings.Contains(got, control) {
					t.Errorf("%s: %q is printed:\n%s", where, control, got)
				}
			}
			if testkit.Value[bool](b, `[...document.querySelectorAll("button, .bar, .tip")].some(e => e.checkVisibility())`) {
				t.Errorf("%s: a button or a bar is printed", where)
			}
			if strings.TrimSpace(got) == "" {
				t.Errorf("%s: nothing is printed", where)
			}
		})
	})

	t.Run("The component page prints each component once", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/components", "light")
		onPaper(b, "light")
		got := testkit.Value[string](b, `document.body.innerText`)
		for _, once := range []string{"Page title with mark", "Client name", "2027-004", "Your access token expires in three days.", "warning-container"} {
			if n := strings.Count(got, once); n != 1 {
				t.Errorf("%q is printed %d times", once, n)
			}
		}
		for _, twice := range testkit.Value[[]string](b, `(() => {
			const seen = new Set(), twice = [];
			for (const e of document.querySelectorAll(".mode > * > *, .mode .row > *, .colours > li")) {
				if (!e.checkVisibility()) continue;
				const part = e.closest(".mode > *").querySelector("h3").textContent;
				const component = [part, e.tagName, e.className, e.innerText].join(" | ");
				if (seen.has(component)) twice.push(component);
				seen.add(component);
			}
			return seen.size ? twice : ["nothing was found"];
		})()`) {
			t.Errorf("printed more than once: %s", twice)
		}
	})

	t.Run("A status, a total and a message are clear without colours", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/components", "light")
		onPaper(b, "light")
		got := testkit.Value[struct {
			Badges, Nets, Signs []string
		}](b, `(() => {
			const shown = selector => [...document.querySelectorAll(selector)].filter(e => e.checkVisibility());
			return {
				badges: shown(".badge").map(e => {
					const style = getComputedStyle(e);
					return e.innerText + (style.borderTopStyle === "solid" && style.borderTopColor === style.color ? " framed" : " not framed");
				}),
				nets: shown("tr.positive, tr.negative").map(e => e.cells[0].innerText + " " + e.cells[2].innerText),
				signs: shown(".message svg").map(e => e.innerHTML),
			};
		})()`)
		if want := []string{"Draft framed", "Issued framed", "Paid framed", "Overdue framed"}; len(got.Badges) != 8 || !slices.Equal(got.Badges[:4], want) {
			t.Errorf("the badges are %q", got.Badges)
		}
		if want := []string{"Net, January 7,809.60 €", "Net, February −550.40 €"}; !slices.Equal(got.Nets, want) {
			t.Errorf("the net rows read %q", got.Nets)
		}
		if slices.Sort(got.Signs); len(slices.Compact(got.Signs)) != 3 {
			t.Error("the three kinds of message do not have three different signs")
		}
	})

	t.Run("A printed page is A4 with a margin on all sides", func(t *testing.T) {
		t.Parallel()
		b := longTable(t)
		sheets := b.Print()
		if len(sheets) < 3 {
			t.Fatalf("only %d pages", len(sheets))
		}
		const margin = 40 // 15 mm are 42.5 points
		// The amounts are not marked: Chrome shrinks a page that is too wide, so they never reach the margin.
		for i, sheet := range sheets {
			if math.Abs(sheet.Width-595) > 1 || math.Abs(sheet.Height-842) > 1 {
				t.Errorf("page %d is %v x %v points, not A4", i+1, sheet.Width, sheet.Height)
			}
			for name, m := range sheet.Marks {
				if m.Left < margin || m.Bottom < margin || m.Right > sheet.Width-margin || m.Top > sheet.Height-margin {
					t.Errorf("page %d: %s is in the margin: %+v", i+1, name, m)
				}
			}
		}
	})

	t.Run("A long table repeats its headings on each page and keeps every row whole", func(t *testing.T) {
		everyBreak(longTable(t), atTheTop, func(push int, sheets []testkit.Sheet) {
			t.Helper()
			for i := range longTableRows {
				top, bottom := sheetOf(t, sheets, fmt.Sprintf("top-%d", i)), sheetOf(t, sheets, fmt.Sprintf("bottom-%d", i))
				if top != bottom {
					t.Errorf("pushed %d: row %d is cut between pages %d and %d", push, i, top+1, bottom+1)
				}
				if _, ok := sheets[top].Marks["head"]; !ok {
					t.Errorf("pushed %d: page %d has rows without headings", push, top+1)
				}
			}
		})
	})

	t.Run("The total of a table is never alone on a page", func(t *testing.T) {
		everyBreak(longTable(t), inTheTable, func(push int, sheets []testkit.Sheet) {
			t.Helper()
			total, last := sheetOf(t, sheets, "total"), sheetOf(t, sheets, fmt.Sprintf("bottom-%d", longTableRows-1))
			if total != last {
				t.Errorf("pushed %d: the total is on page %d, the last row on page %d", push, total+1, last+1)
			}
		})
	})

	t.Run("A heading is never left alone at the end of a page", func(t *testing.T) {
		b := longTable(t)
		onPaper(b, "light")
		headings := testkit.Value[[]string](b, `[...document.querySelectorAll(".mode.light :is(h2, h3, caption)")].filter(e => e.checkVisibility()).map((heading, i) => {
			let next = heading.tagName === "CAPTION" ? heading.parentElement.tBodies[0].rows[0] : heading.nextElementSibling;
			while (!next.checkVisibility()) next = next.nextElementSibling;
			const name = heading.textContent;
			mark(next, "after-" + i);
			mark(heading, "heading-" + i);
			return name;
		})`)
		if len(headings) < 8 {
			t.Fatalf("only %q", headings)
		}
		check := func(push int, sheets []testkit.Sheet) {
			t.Helper()
			for i, name := range headings {
				heading, next := sheetOf(t, sheets, fmt.Sprintf("heading-%d", i)), sheetsWith(t, sheets, fmt.Sprintf("after-%d", i))[0]
				if heading != next {
					t.Errorf("pushed %d: %q is on page %d, what follows it on page %d", push, name, heading+1, next+1)
				}
			}
		}
		everyBreak(b, atTheTop, check)
		everyBreak(b, inTheTable, check)
	})

	t.Run("A narrow screen or large text does not give the phone layout on paper", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Do(
			chromedp.EmulateViewport(testkit.PhoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch),
			testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
		)
		b.Open("/components", "light")
		b.MarkWords()
		testkit.Value[bool](b, `(() => {
			const table = document.querySelector(".mode.light table"), row = table.tBodies[0].rows[0];
			mark(table.tHead.rows[0].cells[0], "head");
			mark(row.cells[0], "number");
			mark(row.cells[3], "amount");
			return true;
		})()`)
		sheets := b.Print()
		i := sheetOf(t, sheets, "number")
		number, amount := sheets[i].Marks["number"], sheets[i].Marks["amount"]
		if sheetOf(t, sheets, "head") != i || sheetOf(t, sheets, "amount") != i || math.Abs(number.Bottom-amount.Bottom) > 2 || amount.Left < number.Right {
			t.Errorf("not one line with headings above: %+v, %+v", number, amount)
		}
	})

	t.Run("A print stylesheet that was changed on the way is not used", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Alter("/print.css*", func(body string) string { return body + "\nh1 { text-indent: 7px }" })
		b.Visit("/")
		onPaper(b, "light")
		if got := testkit.Value[string](b, `getComputedStyle(document.querySelector("h1")).textIndent + getComputedStyle(document.querySelector("button")).display`); got != "0pxinline-flex" {
			t.Errorf("the changed stylesheet is used: %s", got)
		}
	})
}
