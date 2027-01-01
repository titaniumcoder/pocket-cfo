package ui_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/accessibility"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/remaining-components.md. Each test has the title of its case.

func TestComponents(t *testing.T) {
	open := func(t *testing.T) *testkit.Browser {
		t.Helper()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/components", "light")
		return b
	}

	t.Run("A screen reader says what a field is for and what is wrong with it", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		for _, mode := range []string{"light", "dark"} {
			field := heard(t, b, "#"+mode+"-rate")
			if field.name != "Hourly rate" || field.description != "In euros. Enter a number, such as 95." || !field.invalid {
				t.Errorf("%s: heard as %+v", mode, field)
			}
			if fine := heard(t, b, "#"+mode+"-client"); fine.name != "Client name" || fine.description != "As it is on invoices." || fine.invalid {
				t.Errorf("%s: the field without an error is heard as %+v", mode, fine)
			}
		}
		if !testkit.Value[bool](b, `[...document.querySelectorAll(".mode")].every(mode => {
			const field = mode.querySelector("[aria-invalid]"), error = [...mode.querySelectorAll("p")].find(p => p.innerText === "Enter a number, such as 95.");
			const sign = error.querySelector("svg"), drawn = sign.getBoundingClientRect();
			return error.checkVisibility() && error.getBoundingClientRect().top >= field.getBoundingClientRect().bottom &&
				sign.checkVisibility({ visibilityProperty: true, opacityProperty: true }) && drawn.width > 0 && drawn.height > 0;
		})`) {
			t.Error("the error is not shown below its field with a sign")
		}
	})

	t.Run("A click on a label puts the cursor into its field", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		for _, mode := range []string{"light", "dark"} {
			for label, name := range map[string]string{"Client name": "client", "Email": "email", "Reached by keyboard": "keyboard", "Hourly rate": "rate"} {
				testkit.Value[bool](b, `[...document.querySelectorAll(".`+mode+` label")].find(l => l.innerText === "`+label+`").id = "`+mode+`-label-`+name+`", true`)
				b.Do(chromedp.Click(chromedp.CSS("#" + mode + "-label-" + name)))
				if got, want := testkit.Value[string](b, `document.activeElement.id`), mode+"-"+name; got != want {
					t.Errorf("clicked %q, the cursor is in %q, want %q", label, got, want)
				}
			}
		}
	})

	t.Run("On a desktop, amounts stand under their heading and line up on the right", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Do(chromedp.EmulateViewport(1280, 900))
		b.LogIn()
		b.Open("/components", "light")
		for _, p := range testkit.Value[[]string](b, `[...document.querySelectorAll("table")].flatMap(table => {
			const right = cell => { const r = document.createRange(); r.selectNodeContents(cell); return Math.round(r.getBoundingClientRect().right) };
			const name = table.caption.innerText, heading = table.tHead.rows[0].cells;
			const amount = heading[heading.length - 1];
			const problems = [...table.rows].map(row => row.cells[row.cells.length - 1])
				.filter(cell => right(cell) !== right(amount))
				.map(cell => name + ": " + cell.innerText + " does not line up");
			if (!amount.checkVisibility() || amount.innerText !== "Amount") problems.push(name + ": no heading Amount");
			return problems;
		})`) {
			t.Error(p)
		}
		if n := testkit.Value[int](b, `document.querySelectorAll("table").length`); n != 4 {
			t.Errorf("%d tables, want two in each mode", n)
		}
	})

	t.Run("On a phone, each row of a table is a block that names its values", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenPhone(t)
		b.LogIn()
		b.Open("/components", "light")
		got := testkit.Value[struct {
			Headings       bool
			Values         []string
			Stacked        bool
			PageWidth      int
			EmptyCellShown bool
		}](b, `(() => {
			const table = document.querySelector("table"), row = table.tBodies[0].rows[0];
			const cells = [...row.cells];
			return {
				headings: table.tHead.checkVisibility(),
				values: cells.map(c => [getComputedStyle(c, "::before").content.replace(/^none$/, "").replaceAll('"', ""), c.innerText].filter(Boolean).join(" ")),
				stacked: cells.every((c, i) => i === 0 || c.getBoundingClientRect().top >= cells[i - 1].getBoundingClientRect().bottom),
				pageWidth: document.documentElement.scrollWidth,
				emptyCellShown: [...document.querySelectorAll("td")].some(td => !td.innerText && td.checkVisibility()),
			};
		})()`)
		if want := []string{"2027-004", "Client Acme", "Status Draft", "Amount 950.00 €"}; !slices.Equal(got.Values, want) {
			t.Errorf("the first row reads %q, want %q", got.Values, want)
		}
		if got.Headings || !got.Stacked || got.EmptyCellShown || got.PageWidth > testkit.PhoneWidth {
			t.Errorf("not one block for each row: %+v", got)
		}
		cells := testkit.Value[[]struct{ Name, Column, Value string }](b, `[...document.querySelectorAll("table")].flatMap(table =>
			[...table.querySelectorAll("td")].filter(cell => cell.innerText).map(cell => ({
				cell, column: table.tHead.rows[0].cells[cell.cellIndex].textContent,
			}))).map(({ cell, column }, i) => {
				cell.id = "cell-" + i;
				return { name: getComputedStyle(cell, "::before").content.replaceAll('"', ""), column, value: cell.innerText };
			})`)
		if len(cells) == 0 {
			t.Fatal("no values in the tables")
		}
		for i, cell := range cells {
			if cell.Name != cell.Column || !nameStandsBeside(t, b, fmt.Sprintf("#cell-%d", i)) {
				t.Errorf("beside %q I do not see %q, the name of its column", cell.Value, cell.Column)
			}
		}
	})

	t.Run("A status badge says its status in words", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		for _, mode := range []string{"light", "dark"} {
			got := testkit.Value[[]string](b, `[...document.querySelector(".`+mode+` table").tBodies[0].rows].map(row => row.cells[2].innerText)`)
			if want := "Draft|Issued|Paid|Overdue"; strings.Join(got, "|") != want {
				t.Errorf("%s: the badges say %q, want %q", mode, got, want)
			}
		}
	})

	t.Run("A message says what kind it is, also to a screen reader", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		for _, mode := range []string{"light", "dark"} {
			for _, want := range []struct{ kind, role, sign, text string }{
				{"success", "status", "Success", "Saved."},
				{"warning", "status", "Warning", "Your access token expires in three days."},
				{"failure", "alert", "Error", "Not saved. Please try again."},
			} {
				message := "." + mode + " .message." + want.kind
				if got := heard(t, b, message).role; got != want.role {
					t.Errorf("%s: %s has the role %q, want %q", mode, want.kind, got, want.role)
				}
				if got := heard(t, b, message+" [role=img]").name; got != want.sign {
					t.Errorf("%s: the sign of %s is called %q, want %q", mode, want.kind, got, want.sign)
				}
				if !testkit.Value[bool](b, `(() => {
					const sign = document.querySelector("`+message+` [role=img] svg"), drawn = sign.getBoundingClientRect();
					return sign.checkVisibility({ visibilityProperty: true, opacityProperty: true }) && drawn.width > 0 && drawn.height > 0;
				})()`) {
					t.Errorf("%s: the sign of %s is not shown", mode, want.kind)
				}
				if got := testkit.Value[string](b, `document.querySelector("`+message+`").innerText.trim()`); got != want.text {
					t.Errorf("%s: %s says %q, want %q", mode, want.kind, got, want.text)
				}
			}
		}
	})
}

// A browser tells the content of a pseudo element even when nothing is drawn, so its box is asked for.
func nameStandsBeside(t *testing.T, b *testkit.Browser, cell string) bool {
	t.Helper()
	nodes, err := chromedp.Run(b.Ctx, chromedp.Nodes(chromedp.CSS(cell)))
	if err != nil {
		t.Fatal(err)
	}
	var box *dom.BoxModel
	err = chromedp.Do(b.Ctx, func(ctx context.Context, target *chromedp.Target) (done chromedp.Void, err error) {
		described, err := cdp.Call(ctx, target, dom.DescribeNode, dom.DescribeNodeParams{BackendNodeID: nodes[0].BackendNodeID})
		if err != nil || len(described.Node.PseudoElements) == 0 {
			return done, err
		}
		// A pseudo element that is not displayed has no box, and asking for it fails.
		if got, err := cdp.Call(ctx, target, dom.GetBoxModel, dom.GetBoxModelParams{BackendNodeID: described.Node.PseudoElements[0].BackendNodeID}); err == nil {
			box = got.Model
		}
		return done, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if box == nil || box.Width == 0 || box.Height == 0 {
		return false
	}
	name := box.Border // the corners, clockwise from the top left
	return testkit.Value[bool](b, fmt.Sprintf(`(() => {
		const cell = document.querySelector(%q), style = getComputedStyle(cell, "::before");
		const value = document.createRange();
		value.selectNodeContents(cell);
		const r = value.getBoundingClientRect(), right = %f, top = %f, bottom = %f;
		return style.visibility === "visible" && style.opacity === "1" && right <= r.left && top < r.bottom && bottom > r.top;
	})()`, cell, name[2], name[1], name[5]))
}

type spoken struct {
	role, name, description string
	invalid                 bool
}

func heard(t *testing.T, b *testkit.Browser, selector string) spoken {
	t.Helper()
	nodes, err := chromedp.Run(b.Ctx, chromedp.Nodes(chromedp.CSS(selector)))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := chromedp.Run(b.Ctx, chromedp.Action[accessibility.GetPartialAXTreeResult](func(ctx context.Context, target *chromedp.Target) (accessibility.GetPartialAXTreeResult, error) {
		return cdp.Call(ctx, target, accessibility.GetPartialAXTree, accessibility.GetPartialAXTreeParams{BackendNodeID: nodes[0].BackendNodeID})
	}))
	if err != nil {
		t.Fatal(err)
	}
	node := tree.Nodes[0]
	text := func(v *accessibility.Value) (s string) {
		if v != nil && len(v.Value) > 0 {
			if err := json.Unmarshal(v.Value, &s); err != nil {
				t.Fatal(err)
			}
		}
		return s
	}
	result := spoken{role: text(node.Role), name: text(node.Name), description: text(node.Description)}
	for _, p := range node.Properties {
		if p.Name == "invalid" {
			result.invalid = text(p.Value) != "false"
		}
	}
	return result
}
