# Page layout

- **Status**: done, live since 2027-01-01 (#87)
- **Card**: TIT-31 in Linear, part of TIT-5
- **Needs**: TIT-29 (done). It comes before splitting up `main.go`, TIT-30 (owner, 2027-01-01)

## Goal

Every page after the login has the same frame, on phone and desktop, so that later screens only
have to fill in their content.

## Decided by the owner on 2027-01-01

- **Frame C**: top bar; the menu is in the bar on the desktop and at the bottom on the phone.
- **Four kinds of page**, extended as needed: single card, form, list, overview.
- **"Log out" stays visible**, with text and the usual icon of a door and an arrow, taken from a
  free library.

## What is built

### Top bar
- Product name on the left, which leads to the start. Initials and "Log out" on the right.
- The bar's content starts and ends where the content of the cards does, as the rule in
  `DESIGN.md` asks.
- **Initials** come from first and last name. Without a name, it is the first letter of the email
  address. They are decoration only, so screen readers skip them.
- With very large text the bar wraps into two rows instead of cutting something off.
- On the phone "Log out" is only the icon, with the text as a tooltip (owner). Screen readers always
  say "Log out".
- It scrolls away with the page, so a phone keeps its space for the content.

### Pages
- **Login**: stays the single card in the middle, without a bar.
- **Home**: gets the bar, a title on the left and the WorkOS data in two cards below. "Log out"
  moves from the page into the bar.
- **Component page**: gets the bar too, and shows the bar and the button with an icon as new
  components, in light and dark mode.

### Icon
- "log-out" from **Lucide** (free for commercial use; ISC licence, and MIT for this drawing,
  which Lucide took over from Feather). Only this one drawing is
  copied into our templates, with both licence notices. Nothing is installed or loaded from
  elsewhere.
- Later icons come from Lucide too, so they fit together.

### `DESIGN.md`
- The menu on phones is at the bottom instead of a row that scrolls sideways.
- "Log out" is a secondary button with icon and text. The four kinds of page are described.

## What is not built

- No menu, neither in the bar nor at the bottom. It comes with the first real screens.
- No marketing page. It comes much later and gets a completely different menu (owner).
- No form, list or overview page. Each comes with the first screen that needs it.
- No switch between light and dark (TIT-39), no "not found" page (TIT-36).

## New dependency

| | Lucide |
|---|---|
| **What for** | Icons; now only "log out" |
| **Without it** | We would draw icons ourselves |
| **Removing it later** | Easy: replace one small drawing in a template |

Approved by the owner on 2027-01-01.

## Test spec

Confirmed by the owner on 2027-01-01. No second company, because there is no real
data yet.

> **Title:** Every page after the login has the top bar
> **Situation:** I am logged in as Ada Dunn.
> **Action:** I open the home page, and the component page.
> **Expected:** Both show "Pocket CFO", my initials "AD" and the button to log out at the top. On a
> phone, the button is only an icon.

> **Title:** The product name leads to the start
> **Situation:** I am logged in and on the component page.
> **Action:** I click "Pocket CFO".
> **Expected:** I am on the home page.

> **Title:** I can log out from every page
> **Situation:** I am logged in and on any page, also the not found page.
> **Action:** I click "Log out" in the top bar.
> **Expected:** I am logged out of Pocket CFO and of WorkOS. The start page shows "Log in".

> **Title:** The login page has no top bar
> **Situation:** I am not logged in.
> **Action:** I open the app.
> **Expected:** I see only the card with "Log in".
> **Must not happen:** "Log out" or initials are shown.

> **Title:** Someone without a name has an initial too
> **Situation:** WorkOS knows only my email address, ada@example.com.
> **Action:** I log in.
> **Expected:** The top bar shows "A".

Three more, chosen by the owner on 2027-01-01 after the review:

> **Title:** On the phone, "Log out" is only an icon, and the text appears as a tooltip
> **Situation:** I am logged in, on a screen as narrow as a phone.
> **Action:** I look at the top bar, then point at the icon, then reach it by keyboard.
> **Expected:** At first there is only the icon. Each time I point at it or reach it, "Log out"
> appears, and it goes away when I leave.

> **Title:** A screen reader says "Log out" on the phone too
> **Situation:** I am logged in, on a screen as narrow as a phone.
> **Action:** A screen reader reaches the icon in the top bar.
> **Expected:** It is announced as a button named "Log out".

> **Title:** The automatic accessibility check also runs at phone width
> **Situation:** The screen is as narrow as a phone, in light and in dark mode.
> **Action:** The check runs on the login page, the home page and the component page.
> **Expected:** It finds nothing.

The nine cases from TIT-29 stay as they are and now also cover the bar: contrast, accessibility,
keyboard, and large text on a phone.

## Subtasks

- [x] 1. Owner's review of this plan, and the test spec
- [x] 2. Top bar, icon and pages, with the tests from the spec; `DESIGN.md` updated
- [x] 3. Review against `REVIEW.md`, then the owner's review on the review server

## Open questions

- none

## Progress log

- 2027-01-01 · plan · three frames proposed; the owner chose C, the four kinds of page and a visible
  "Log out" with icon and text
- 2027-01-01 · plan · written
- 2027-01-01 · plan · the owner confirmed all five cases and Lucide; on phones only the icon
- 2027-01-01 · build · top bar, icon and both pages, with the five tests; each test was seen failing
  with a fault built in on purpose
- 2027-01-01 · spec · "No fixed distances" (TIT-29) now allows the breakpoints named in `DESIGN.md`,
  because CSS takes no variables there (owner)
- 2027-01-01 · review · a fresh reviewer found an incomplete licence notice, two tests that could be
  fooled, a small touch target and a tooltip that vanished when the mouse moved onto it; all fixed. The
  tooltip does not close with the Escape key, because that would need JavaScript
- 2027-01-01 · spec · the owner added three cases for the phone
- 2027-01-01 · done · reviewed by the owner, merged and live (#87)
- 2027-01-02 · TIT-48 · the owner approved clearer wording for the cases about the top bar and the log out
