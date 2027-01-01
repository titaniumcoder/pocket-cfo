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

	t.Run("A message covers neither the top bar nor anything I can use", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		check := func(where string) {
			t.Helper()
			b.Visit(realMessages)
			for _, p := range testkit.Value[[]string](b, `(() => {
				document.getAnimations().filter(a => a instanceof CSSTransition).forEach(a => a.finish());
				const overlap = (a, b) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
				const others = [...document.querySelectorAll("body > header, .modes-title, .mode, a, button")];
				const messages = [...document.querySelectorAll(".messages .message")];
				const problems = messages.flatMap(m => others.filter(o => !m.contains(o) && overlap(m.getBoundingClientRect(), o.getBoundingClientRect()))
					.map(o => m.innerText.trim() + " covers " + o.outerHTML.slice(0, 80)));
				const bar = document.querySelector("body > header").getBoundingClientRect();
				if (messages[0].getBoundingClientRect().top < bar.bottom) problems.push("the first message is not below the top bar");
				return problems;
			})()`) {
				t.Errorf("%s: %s", where, p)
			}
		}
		check("desktop")
		b.ExpectAccessible("page with messages")
		b.Visit(realMessages)
		b.ExpectKeyboard("page with messages")
		b.Do(
			chromedp.EmulateViewport(testkit.PhoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch),
			testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
		)
		check("phone with large text")
		b.ExpectNothingCutOff("page with messages", testkit.PhoneWidth)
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
