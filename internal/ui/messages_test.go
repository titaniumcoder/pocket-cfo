package ui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/animation"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/remaining-components.md. Each test has the title of its case.

const realMessages = "/components?messages"

func TestMessages(t *testing.T) {
	open := func(t *testing.T) *testkit.Browser {
		t.Helper()
		b := testkit.Open(t)
		b.LogIn()
		b.Visit(realMessages)
		return b
	}
	expectShown := func(t *testing.T, b *testkit.Browser, when, want string) {
		t.Helper()
		got := testkit.Value[string](b, `[...document.querySelectorAll(".messages .message")].filter(m => m.checkVisibility({ visibilityProperty: true })).map(m => m.innerText.trim()).join(" | ")`)
		if got != want {
			t.Errorf("%s: I see %q, want %q", when, got, want)
		}
	}
	const (
		saved   = "Saved."
		expires = "Your access token expires in three days."
		failed  = "Not saved. Please try again."
		all     = saved + " | " + expires + " | " + failed
		rest    = expires + " | " + failed
	)
	tabToTheFirstMessage := func(b *testkit.Browser) {
		for range 3 { // the product name, "Log out", then the first message
			b.Do(chromedp.KeyEvent(kb.Tab))
		}
	}

	t.Run("I close a message with its button", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		expectShown(t, b, "at first", all)
		if !testkit.Value[bool](b, `[...document.querySelectorAll(".message button")].every(button => {
			const r = button.getBoundingClientRect(), least = 2.5 * parseFloat(getComputedStyle(document.documentElement).fontSize);
			return r.width >= least && r.height >= least && button.querySelector("svg").checkVisibility();
		})`) {
			t.Error("a close button is smaller than 2.5rem or has no sign")
		}
		if got := heard(t, b, ".messages .warning button").name; got != "Close message" {
			t.Errorf("the button is called %q", got)
		}
		doubleClick(t, b, ".messages .warning button")
		expectShown(t, b, "after a double-click on the warning", saved+" | "+failed)
		b.Do(chromedp.Click(chromedp.CSS(".messages .success button")))
		expectShown(t, b, "after closing the success", failed)
		b.Do(chromedp.Click(chromedp.CSS(".messages .failure button")))
		expectShown(t, b, "after closing all", "")

		// The success is now the only neighbour of what was closed.
		b.Visit(realMessages)
		b.Do(chromedp.Click(chromedp.CSS(".messages .failure button")))
		b.Do(chromedp.Click(chromedp.CSS(".messages .warning button")))
		speed(b, 20)
		time.Sleep(1 * time.Second)
		expectShown(t, b, "some time after closing its neighbours", "")
	})

	t.Run("After I close a message by keyboard, I go on from where it was", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		tabToTheFirstMessage(b)
		expect := func(when, want string) {
			t.Helper()
			if got := testkit.Value[string](b, `(() => {
				const e = document.activeElement;
				return e.matches(":focus-visible") ? (e.closest(".message")?.innerText ?? e.tagName).trim() : "nothing marked";
			})()`); got != want {
				t.Errorf("%s: I am on %q, want %q", when, got, want)
			}
		}
		expect("at first", saved)
		b.Do(chromedp.KeyEvent(kb.Tab))
		b.Do(chromedp.KeyEvent(kb.Enter))
		expect("after closing the middle one", failed)
		b.Do(chromedp.KeyEvent(kb.Enter))
		expect("after closing the last one", saved)
		b.Do(chromedp.KeyEvent(kb.Enter))
		expect("after closing all", "MAIN")
		b.Do(chromedp.KeyEvent(kb.Tab))
		if got := testkit.Value[string](b, `document.activeElement.innerText`); got != "Back to the start" {
			t.Errorf("the next thing is %q", got)
		}

		b.Visit(realMessages)
		tabToTheFirstMessage(b)
		holdEnter(b)
		expectShown(t, b, "after holding Enter", rest)

		b.Visit(realMessages)
		speed(b, 20)
		time.Sleep(1 * time.Second)
		speed(b, 1)
		expectShown(t, b, "before closing", rest)
		tabToTheFirstMessage(b)
		b.Do(chromedp.KeyEvent(kb.Tab))
		b.Do(chromedp.KeyEvent(kb.Enter))
		expect("after closing the error", expires)
		b.Do(chromedp.KeyEvent(kb.Enter))
		expect("after closing the last one that is shown", "MAIN")
	})

	t.Run("A success message disappears by itself, warnings and errors stay", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		time.Sleep(5 * time.Second)
		expectShown(t, b, "after 5 seconds", all)
		time.Sleep(5 * time.Second)
		expectShown(t, b, "after 10 seconds", rest)
	})

	t.Run("A message does not disappear while I am on it", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		at := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector(".messages .success p").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(chromedp.MouseEvent("mouseMoved", at.X, at.Y))
		speed(b, 20)
		time.Sleep(1 * time.Second)
		expectShown(t, b, "with the mouse on it", all)
		b.Do(chromedp.MouseEvent("mouseMoved", 1, 500))
		time.Sleep(1 * time.Second)
		expectShown(t, b, "after the mouse left", rest)

		speed(b, 1)
		b.Visit(realMessages)
		tabToTheFirstMessage(b)
		speed(b, 20)
		time.Sleep(1 * time.Second)
		expectShown(t, b, "with the keyboard in it", all)
		b.Do(chromedp.KeyEvent(kb.Tab))
		time.Sleep(1 * time.Second)
		expectShown(t, b, "after the keyboard left", rest)
	})

	t.Run("With less motion asked for, a message is just there and still goes away", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		b.Do(
			testkit.Send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}}}),
			// Everything that moves or fades stands still at its beginning.
			testkit.Send(animation.SetPlaybackRate, animation.SetPlaybackRateParams{PlaybackRate: 0}),
		)
		b.Visit(realMessages)
		if got := testkit.Value[string](b, `[...document.querySelectorAll(".messages .message")].map(m => getComputedStyle(m).opacity).join()`); got != "1,1,1" {
			t.Errorf("the messages are not there at once: opacity %s", got)
		}
		b.Do(testkit.Send(animation.SetPlaybackRate, animation.SetPlaybackRateParams{PlaybackRate: 20}))
		time.Sleep(1 * time.Second)
		expectShown(t, b, "later", rest)
	})

	t.Run("Without JavaScript, or when the script does not arrive, a message has no button that does nothing", func(t *testing.T) {
		t.Parallel()
		for why, prevent := range map[string]func(b *testkit.Browser){
			"without JavaScript": func(b *testkit.Browser) {
				b.Do(testkit.Send(emulation.SetScriptExecutionDisabled, emulation.SetScriptExecutionDisabledParams{Value: true}))
			},
			// A changed script does not match its checksum, as for a moment during a deployment.
			"with a refused script": func(b *testkit.Browser) {
				b.Alter("/app.js*", func(body string) string { return body + "\n" })
			},
		} {
			b := testkit.Open(t)
			b.LogIn()
			prevent(b)
			b.Visit(realMessages)
			expectShown(t, b, why, all)
			if testkit.Value[bool](b, `[...document.querySelectorAll(".message button")].some(button => button.checkVisibility({ visibilityProperty: true }))`) {
				t.Errorf("%s: there is a close button", why)
			}
			speed(b, 20)
			time.Sleep(1 * time.Second)
			expectShown(t, b, why+", later", rest)
		}
	})

	t.Run("Messages float over the page and move nothing in it", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Do(chromedp.EmulateViewport(1280, 700))
		title := func() float64 {
			return testkit.Value[float64](b, `document.querySelector(".modes-title").getBoundingClientRect().top + scrollY`)
		}
		b.Visit("/components")
		without := title()
		b.Visit(realMessages)
		if with := title(); with != without {
			t.Errorf("the page starts at %v with messages and at %v without", with, without)
		}
		expect := func(when, script string) {
			t.Helper()
			if !testkit.Value[bool](b, `(() => {
				document.getAnimations().filter(a => a instanceof CSSTransition).forEach(a => a.finish());
				const boxes = [...document.querySelectorAll(".messages .message")].map(m => m.getBoundingClientRect());
				const bar = document.querySelector("body > header").getBoundingClientRect();
				const usable = e => { const r = e.getBoundingClientRect(); return e.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)) };
				return `+script+`;
			})()`) {
				t.Errorf("%s: not so: %s", when, script)
			}
		}
		expect("at the top", `boxes[0].top >= bar.bottom && boxes[0].top < bar.bottom + 30`)
		expect("at the top", `boxes.every((r, i) => innerWidth - r.right < 40 && (i === 0 || r.top >= boxes[i - 1].bottom))`)
		expect("at the top", `usable(document.querySelector("body > header button"))`)
		expect("beside a message", `!document.elementFromPoint(boxes[0].left - 40, boxes[0].top + 10).closest(".messages")`)
		testkit.Value[bool](b, `scrollTo(0, 1500), true`)
		expect("further down", `scrollY === 1500 && boxes[0].top >= 0 && boxes[0].top < 30`)
		testkit.Value[bool](b, `scrollTo(0, 0), true`)
		b.Do(chromedp.Click(chromedp.CSS(".messages .warning button")))
		if with := title(); with != without {
			t.Errorf("after closing a message the page starts at %v, before at %v", with, without)
		}

		b.Visit(realMessages)
		b.ExpectAccessiblePart(".messages", "the messages")
		b.Visit(realMessages)
		b.ExpectKeyboard("page with messages")

		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 640))
		b.Visit("/components")
		without = title()
		b.Visit(realMessages)
		if with := title(); with != without {
			t.Errorf("on a phone the page starts at %v with messages and at %v without", with, without)
		}
		const atTheBottom = `innerHeight - boxes.at(-1).bottom >= 0 && innerHeight - boxes.at(-1).bottom < 16 && boxes.every(r => r.left < 12 && innerWidth - r.right < 12)`
		expect("on a phone", atTheBottom)
		testkit.Value[bool](b, `scrollTo(0, 1500), true`)
		expect("further down on a phone", atTheBottom)
		testkit.Value[bool](b, `scrollTo(0, 0), true`)
		for _, kind := range []string{"warning", "success", "failure"} {
			b.Do(chromedp.Click(chromedp.CSS(".messages ." + kind + " button")))
			if with := title(); with != without {
				t.Errorf("on a phone, after closing the %s the page starts at %v, before at %v", kind, with, without)
			}
		}
		expectShown(t, b, "after closing each on a phone", "")

		b.Do(
			chromedp.EmulateViewport(testkit.PhoneWidth, 640),
			testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
		)
		// So low that the messages reach up to where the tooltip appears.
		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 460))
		b.Visit(realMessages)
		// The wide warning is now the first message.
		b.Do(chromedp.Click(chromedp.CSS(".messages .success button")))
		bar := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector("body > header button").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(chromedp.MouseEvent("mouseMoved", bar.X, bar.Y))
		if !testkit.Value[bool](b, `(() => {
			const tip = document.querySelector("body > header .tip"), r = tip.getBoundingClientRect();
			return r.height > 0 && [r.top + 12, r.bottom - 2].every(y => document.elementFromPoint(r.x + r.width / 2, y) === tip);
		})()`) {
			t.Error("a message covers the tooltip of the top bar")
		}
		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 640))
		b.Visit(realMessages)
		expect("on a phone with large text", `boxes[0].top >= bar.bottom`)
		expect("on a phone with large text", `document.documentElement.scrollWidth <= innerWidth && usable(document.querySelector("body > header button"))`)
		expect("on a phone", `boxes.every(r => r.left >= 0 && r.right <= innerWidth && Math.abs(r.left - (innerWidth - r.right)) < 2)`)
		stack := `document.querySelector(".message-stack")`
		if !testkit.Value[bool](b, stack+`.scrollHeight > `+stack+`.clientHeight`) {
			t.Fatal("the messages all fit, so nothing is proven about reaching them")
		}
		// As with a finger or a wheel on a message.
		at := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector(".messages .message p").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(testkit.Send(input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseWheel, X: at.X, Y: at.Y, DeltaX: 1, DeltaY: 5000}))
		time.Sleep(1 * time.Second)
		expect("after scrolling the messages", `usable([...document.querySelectorAll(".messages .close")].at(-1))`)
		b.Do(chromedp.Click(chromedp.CSS(".messages .failure button")))
		b.Do(chromedp.Click(chromedp.CSS(".messages .warning button")))
		b.Do(chromedp.Click(chromedp.CSS(".messages .success button")))
		expectShown(t, b, "after closing all on a phone", "")
	})

	t.Run("A success that has disappeared leaves no gap, and nothing moves while I am on a message", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		top := func() float64 {
			return testkit.Value[float64](b, `document.querySelector(".messages .warning").getBoundingClientRect().top`)
		}
		successTop := testkit.Value[float64](b, `document.querySelector(".messages .success").getBoundingClientRect().top`)
		before := top()
		at := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector(".messages .warning p").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(chromedp.MouseEvent("mouseMoved", at.X, at.Y))
		speed(b, 20)
		time.Sleep(1 * time.Second)
		expectShown(t, b, "with the mouse on the warning", rest)
		if got := top(); got != before {
			t.Errorf("the warning moved under the mouse from %v to %v", before, got)
		}
		b.Do(chromedp.MouseEvent("mouseMoved", 1, 500))
		time.Sleep(1 * time.Second)
		if got := top(); got != successTop {
			t.Errorf("after I left, the warning is at %v, not where the success was, %v", got, successTop)
		}

		speed(b, 1)
		b.Visit(realMessages)
		tabToTheFirstMessage(b)
		b.Do(chromedp.KeyEvent(kb.Tab))
		speed(b, 20)
		time.Sleep(1 * time.Second)
		expectShown(t, b, "with the keyboard on the warning", rest)
		if got := top(); got != before {
			t.Errorf("the warning moved under the keyboard from %v to %v", before, got)
		}
		b.Do(chromedp.KeyEvent(kb.Tab), chromedp.KeyEvent(kb.Tab)) // past the error, into the page
		time.Sleep(1 * time.Second)
		if got := top(); got != successTop {
			t.Errorf("after the keyboard left, the warning is at %v, not at %v", got, successTop)
		}

		// At the bottom of a phone the messages above a success are the ones that would move.
		speed(b, 1)
		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 740))
		b.Visit(realMessages)
		testkit.Value[bool](b, `document.querySelector(".message-stack").append(document.querySelector(".messages .success")), true`)
		before = top()
		at = testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector(".messages .warning p").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(chromedp.MouseEvent("mouseMoved", at.X, at.Y))
		speed(b, 20)
		time.Sleep(1 * time.Second)
		if got := top(); got != before {
			t.Errorf("on a phone, the warning above the success moved under the pointer from %v to %v", before, got)
		}
		b.Do(chromedp.MouseEvent("mouseMoved", 1, 1))
		time.Sleep(1 * time.Second)
		if got := top(); got <= before {
			t.Errorf("on a phone, the success left a gap: the warning stayed at %v", got)
		}
	})

	t.Run("What I reach by keyboard further down is not hidden under a message", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenPhone(t)
		b.LogIn()
		b.Visit(realMessages)
		const target = `document.querySelector(".mode.light .field input")`
		const shown = `(() => { const e = document.activeElement, r = e.getBoundingClientRect(); return e.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)) })()`
		tabUntil := func(reached string) {
			t.Helper()
			for range 100 {
				if testkit.Value[bool](b, reached) {
					return
				}
				b.Do(chromedp.KeyEvent(kb.Tab))
			}
			t.Fatalf("the Tab key does not lead to %s", reached)
		}
		// One before the field, so that the next Tab leads into it.
		tabUntil(`(() => {
			const all = [...document.querySelectorAll("a[href], button:enabled, input:enabled")];
			return all[all.indexOf(document.activeElement) + 1] === ` + target + `;
		})()`)
		// The field lies behind the warning.
		testkit.Value[bool](b, `scrollTo(0, `+target+`.getBoundingClientRect().top + scrollY - document.querySelector(".messages .warning").getBoundingClientRect().top - 10), true`)
		if testkit.Value[bool](b, `(() => { const e = `+target+`, r = e.getBoundingClientRect(); return document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2) === e })()`) {
			t.Fatal("no message is over the field, so nothing is proven")
		}
		b.Do(chromedp.KeyEvent(kb.Tab))
		if !testkit.Value[bool](b, `document.activeElement === `+target) {
			t.Fatal("the Tab key does not lead into the field")
		}
		if !testkit.Value[bool](b, shown) {
			t.Error("the field I am in is hidden under a message")
		}

		b.Visit(realMessages)
		tabUntil(`document.activeElement === document.querySelector("main a")`)
		testkit.Value[bool](b, `scrollTo(0, 1500), true`)
		before := testkit.Value[float64](b, `scrollY`)
		b.Do(chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(chromedp.ModifierShift)))
		if !testkit.Value[bool](b, `document.activeElement.closest(".message.failure") !== null`) {
			t.Fatal("Shift+Tab does not lead to the last message")
		}
		if got := testkit.Value[float64](b, `scrollY`); got != before {
			t.Errorf("reaching the button of a message scrolled the page from %v to %v", before, got)
		}

		// With large text the stack scrolls, so an earlier message is out of sight.
		b.Do(testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}))
		b.Visit(realMessages)
		testkit.Value[bool](b, `scrollTo(0, 1500), document.querySelector(".messages .failure button").focus(), true`)
		before = testkit.Value[float64](b, `scrollY`)
		for _, earlier := range []string{"warning", "success"} {
			b.Do(chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(chromedp.ModifierShift)))
			if !testkit.Value[bool](b, `(() => {
				const e = document.activeElement, r = e.getBoundingClientRect();
				return e.closest(".message.`+earlier+`") !== null && e.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2));
			})()`) {
				t.Errorf("Shift+Tab does not show me the button of the %s", earlier)
			}
		}
		if got := testkit.Value[float64](b, `scrollY`); got != before {
			t.Errorf("Shift+Tab in the messages scrolled the page from %v to %v", before, got)
		}

		b.Do(
			testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 16, Fixed: 13}}),
			chromedp.EmulateViewport(1000, 700),
		)
		b.Visit(realMessages)
		// A field near the top of the screen, clicked beside the messages.
		at := testkit.Value[struct{ X, Y float64 }](b, `(() => {
			const field = `+target+`;
			scrollTo(0, field.getBoundingClientRect().top + scrollY - 20);
			const r = field.getBoundingClientRect();
			return { x: r.x + 10, y: r.y + r.height / 2 };
		})()`)
		b.Do(chromedp.MouseClickXY(at.X, at.Y))
		before = testkit.Value[float64](b, `scrollY`)
		b.Do(chromedp.KeyEvent("a"))
		time.Sleep(500 * time.Millisecond)
		if got := testkit.Value[string](b, target+`.value`); got != "a" {
			t.Fatalf("I typed into something else, the field holds %q", got)
		}
		if got := testkit.Value[float64](b, `scrollY`); got != before {
			t.Errorf("typing moved the page from %v to %v", before, got)
		}

		// A field just above the messages of a phone.
		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 740))
		b.Visit(realMessages)
		at = testkit.Value[struct{ X, Y float64 }](b, `(() => {
			const field = `+target+`;
			scrollTo(0, field.getBoundingClientRect().bottom + scrollY - document.querySelector(".messages .success").getBoundingClientRect().top + 10);
			const r = field.getBoundingClientRect();
			return { x: r.x + 10, y: r.y + r.height / 2 };
		})()`)
		b.Do(chromedp.MouseClickXY(at.X, at.Y))
		before = testkit.Value[float64](b, `scrollY`)
		b.Do(chromedp.KeyEvent("b"))
		time.Sleep(500 * time.Millisecond)
		if got := testkit.Value[string](b, target+`.value`); got != "b" {
			t.Fatalf("I typed into something else, the field holds %q", got)
		}
		if got := testkit.Value[float64](b, `scrollY`); got != before {
			t.Errorf("typing above the messages of a phone moved the page from %v to %v", before, got)
		}
	})

	t.Run("A field with an error has a red border, also when reached by keyboard", func(t *testing.T) {
		t.Parallel()
		b := open(t)
		b.Open("/components", "light")
		look := func(mode string) (got struct {
			Wrong, Fine, Red, Ring string
			Gap                    float64
		}) {
			return testkit.Value[struct {
				Wrong, Fine, Red, Ring string
				Gap                    float64
			}](b, fmt.Sprintf(`(() => {
				const field = name => getComputedStyle(document.getElementById(%q + name)), wrong = field("-rate");
				return {
					wrong: wrong.borderTopColor, fine: field("-client").borderTopColor,
					red: getComputedStyle(document.getElementById(%[1]q + "-rate-error")).color,
					ring: wrong.outlineStyle === "none" ? "" : wrong.outlineColor, gap: parseFloat(wrong.outlineOffset),
				};
			})()`, mode))
		}
		for _, mode := range []string{"light", "dark"} {
			if got := look(mode); got.Wrong != got.Red || got.Fine == got.Red {
				t.Errorf("%s: the wrong field is not the only one with a red border: %+v", mode, got)
			}
			b.Do(chromedp.Click(chromedp.CSS("#" + mode + "-rate")))
			if got := look(mode); got.Wrong != got.Red || got.Ring == "" || got.Ring == got.Red || got.Gap < 2 {
				t.Errorf("%s: with the keyboard ring the red border is not to be seen: %+v", mode, got)
			}
		}
	})
}

// speed makes the clock of everything that moves or waits in CSS run faster.
func speed(b *testkit.Browser, rate float64) {
	b.Do(testkit.Send(animation.SetPlaybackRate, animation.SetPlaybackRateParams{PlaybackRate: rate}))
}

// doubleClick presses twice at the same place, whatever is there the second time.
func doubleClick(t *testing.T, b *testkit.Browser, selector string) {
	t.Helper()
	at := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector("`+selector+`").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
	b.Do(chromedp.MouseClickXY(at.X, at.Y), chromedp.MouseClickXY(at.X, at.Y, chromedp.ClickCount(2)))
}

// holdEnter sends what a keyboard sends while Enter stays down.
func holdEnter(b *testkit.Browser) {
	enter := input.DispatchKeyEventParams{Type: input.DispatchKeyEventTypeKeyDown, Key: "Enter", Code: "Enter", Text: "\r", WindowsVirtualKeyCode: 13}
	b.Do(testkit.Send(input.DispatchKeyEvent, enter))
	enter.AutoRepeat = new(true)
	for range 3 {
		b.Do(testkit.Send(input.DispatchKeyEvent, enter))
	}
	b.Do(testkit.Send(input.DispatchKeyEvent, input.DispatchKeyEventParams{Type: input.DispatchKeyEventTypeKeyUp, Key: "Enter", Code: "Enter", WindowsVirtualKeyCode: 13}))
}
