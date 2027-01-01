# Stylesheet, colours and component page

- **Status**: done, live since 2027-01-01 (#86); the owner confirmed the test spec and the two test tools on 2027-01-01
- **Card**: TIT-29 in Linear, part of TIT-5
- **Needs**: nothing

## Goal

The look of v2 is decided once and kept in one place. The owner can see every component on one
page, in light and dark mode, and a test fails when something on it is hard to read or to use.

## What is built

### Colours, with Stitch

- The colours in `DESIGN.md` come from v1 and are only a starting point.
- Stitch makes two or three complete proposals, each in light and dark mode, showing the same
  components. Only `DESIGN.md` is sent to it, no business data.
- I check every proposal for contrast before the owner sees it. The owner picks one.
- The chosen colours go into `DESIGN.md`, and from there into the stylesheet.

Contrast of the current colours. Needed are 4.5:1 for text and 3:1 for borders of fields and
for the focus ring:

| Where | Now | Needed |
|---|---|---|
| Border of a form field, light / dark | 1.6:1 / 1.6:1 | 3:1 |
| Red "overdue" badge, light | 3.9:1 | 4.5:1 |
| Blue link on the page background, light | 4.1:1 | 4.5:1 |
| Red text on the page background, light | 4.2:1 | 4.5:1 |
| Grey small text on the page background, light | 4.2:1 | 4.5:1 |
| Green "paid" badge, light | 4.4:1 | 4.5:1 |

### Stylesheet

- **One file, `app.css`**, next to `main.go` and built into the program. Plain CSS: no
  Tailwind, no build step. It replaces the `<style>` block in `main.go`.
- **Variables for everything**: colours, text sizes, distances, corners, lines. No fixed
  distances anywhere else. The values are relative (`rem`), so the whole app grows with the
  text size the user has set. `DESIGN.md` is changed from pixels to these values too.
- **Flexible layout** that adapts to the space there is, instead of fixed widths.
- **Light and dark mode** follow the system setting and change at once when it changes. Every
  colour has its light and dark value in one place (`light-dark()`), and all follow one
  setting. The later switch (TIT-39) changes only that.
- **High contrast** settings of the system keep working.
- **New versions show at once**: the file's address contains a short code made from its content.

### Components

- Each component is one template and its styles. The app and the component page use the same
  ones, so they cannot drift apart.
- **In this card**: text and headings, links, the three kinds of button (main, secondary,
  dangerous), the card, the error text and the data block of today's home page.
- Form fields, tables, badges and messages follow in TIT-38.

### Component page

- Address `/components`, behind the login, so it can also be reviewed on the phone.
- Light and dark mode side by side, independent of the system setting.
- All colours with name, value and contrast. Every component in every state: normal, hovered,
  pressed, reached by keyboard, switched off.

## What is not built

- No switch between light and dark (TIT-39).
- No print stylesheet (TIT-40). It is a separate file, the only one with fixed sizes.
- No new layout, top bar or menu (TIT-31).

## Two tools, only for tests (approved by the owner)

Contrast and accessibility can only be checked reliably in a real browser. Neither tool becomes
part of the app.

| | chromedp | axe-core |
|---|---|---|
| **What for** | Lets our Go tests open a page in Chrome | Checks the page for contrast, labels, headings and more |
| **Licence** | MIT | MPL 2.0 |
| **Last version** | December 2026 | November 2026 |
| **Without it** | Go has nothing to control a browser | We could calculate contrast from the colour values, but would not see which colours really meet on the page, and would check no other accessibility |
| **Removing it later** | Easy: only these tests use it | Easy: one file |

Chrome is already installed on the owner's computer. The checks on GitHub need it too.

axe-core does not check hovered and pressed buttons by itself, nor the contrast of borders and
the focus ring. Our test puts the components into these states and measures those itself.

## Test spec

Confirmed by the owner on 2027-01-01. No second company, because there is no real data yet.

> **Title:** Everything on the component page is readable
> **Situation:** I am logged in.
> **Action:** I open the component page.
> **Expected:** All text has a contrast of at least 4.5:1, large text at least 3:1, and borders
> of controls and the focus ring at least 3:1. This holds in light and in dark mode, and for
> every state of every component.
> **Must not happen:** A text whose contrast cannot be measured counts as passed.

> **Title:** The component page is accessible
> **Situation:** I am logged in.
> **Action:** I open the component page, in light and in dark mode.
> **Expected:** The automatic accessibility check finds no problem.
> **Must not happen:** A rule is switched off to make the check pass.

> **Title:** The app's own pages are readable and accessible too
> **Situation:** I use the app in light or in dark mode.
> **Action:** I open the login page, and the home page after logging in.
> **Expected:** Both pass the same two checks as the component page.

> **Title:** Everything can be used by keyboard
> **Situation:** I use the app without a mouse.
> **Action:** I go through a page with the Tab key.
> **Expected:** I reach every link and button, and always see where I am.

> **Title:** Large text breaks nothing
> **Situation:** I use a phone and have set the text to 200 %.
> **Action:** I open a page.
> **Expected:** Nothing is cut off, and I do not have to scroll sideways.

> **Title:** No fixed distances
> **Situation:** The web stylesheet is finished.
> **Action:** It is checked for fixed sizes.
> **Expected:** They appear only where a variable gets its value, or in the condition for a screen
> width. Such a width is relative and is one of those named in `DESIGN.md`. (Changed by the owner on
> 2027-01-01 for TIT-31.)

Added by the owner in the review on 2027-01-01:

> **Title:** Without login, the component page does not open
> **Situation:** I am not logged in.
> **Action:** I open the component page.
> **Expected:** I see the login page instead.
> **Must not happen:** Anything of the component page is shown.

> **Title:** The component page shows light and dark, whatever the system setting is
> **Situation:** I am logged in. My system is set to light, or to dark.
> **Action:** I open the component page.
> **Expected:** I see one part in light mode and one in dark mode, the same with both settings.

> **Title:** The login page with an error message is readable and accessible too
> **Situation:** My login did not work. I use light or dark mode.
> **Action:** I am sent back to the login page, which shows an error message.
> **Expected:** It passes the same two checks as the component page.

An automatic check finds only part of all accessibility problems. The rest is looked at in the
review.

## Subtasks

- [x] 1. Owner's OK for the test spec and the two tools
- [x] 2. Proposals in Stitch; the owner picks the colours; `DESIGN.md` updated
- [x] 3. `app.css`, the components and the component page, with the tests from the spec
- [x] 4. Login page and home page use them; screenshots before and after
- [x] 5. Review against `REVIEW.md`, then the owner's review

## Browsers

`light-dark()` works in Safari 17.5, Chrome 123 and Firefox 120 or newer, all out since May
2024. Older browsers would show the page without our colours.

## Open questions

- none

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · plan · owner's remark: the colours for v2 still have to be defined
- 2027-01-01 · plan · owner's review: Stitch for the design, the component page is the test page
  and moves into this card, no fixed distances, accessibility from the start; the switch and the
  print stylesheet get their own cards
- 2027-01-01 · plan · owner confirmed all six test cases, chromedp and axe-core
- 2027-01-01 · colours · three directions sent to the owner: Ledger Blue, Petrol, Plum & Paper; all pass the
  contrast rules by calculation. Stitch project "Pocket CFO v2" has screens for the first two
- 2027-01-01 · colours · the owner chose Petrol; `DESIGN.md` has the new colours and relative sizes
- 2027-01-01 · build · stylesheet, components, component page and all six tests; each test was seen
  failing in a copy with a fault built in on purpose
- 2027-01-01 · review · a fresh reviewer found two gaps in the tests (text made by the stylesheet, pages
  that cannot be scrolled) and smaller differences to `DESIGN.md`; fixed, and the gaps proved closed
- 2027-01-01 · review · the owner's comments: pressed secondary buttons differ clearly from hovered
  ones, three more test cases, pictures of more devices
- 2027-01-01 · review · owner confirmed the wording of the three new cases; cards are tried on a review
  server on the owner's computer before the merge; pull request opened
- 2027-01-01 · review · the owner's remark: text without a card now lines up with the text inside the
  cards; the rule is in `DESIGN.md`
- 2027-01-01 · merge · approved by the owner, merged and deployed (#86)
