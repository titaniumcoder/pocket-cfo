# Not found page

- **Status**: done, live since 2027-01-01 (#89)
- **Card**: TIT-36 in Linear, part of TIT-5
- **Needs**: TIT-31 and TIT-32 (done)

## Goal

Whoever opens an address that does not exist sees a page of Pocket CFO that says so and leads back
to the start.

## How it works today

After the login, such an address shows the bare text "404 page not found", without the top bar and
without a way back.

## What is built

### The page
- The top bar as on every page, and below it one card in the middle of the screen:
  - **Page not found**
  - There is nothing at this address. Check it for typing errors, or go back to the start.
  - The link "Back to the start"
- It uses only components that exist already. The stylesheet gets one rule, so that a card in the
  middle also fits on the screen when the top bar is above it.
- The browser is told "not found" (404), not that everything is fine.

### Who sees it
- **Only people who are logged in.** Without a login the login page appears, and this page comes
  after it. This answers the question on the card, and follows from TIT-32: every address needs a
  login unless it is public. So nobody can find out from outside which addresses exist.
- It also appears for a form sent to an address that does not accept one, and for `/logout` typed
  into the browser by somebody who is logged in.
- **`/login` typed by somebody who is already logged in leads to the start page** (owner).

### Later: records of another company
- The same page is for a record that is missing and for one that belongs to another company, so
  nobody can tell the two apart. The text therefore says nothing about permissions.
- There are no records yet. The first card that has some uses this page and tests it with two
  companies.

## What is not built

- No page for other errors, such as a fault in the app.
- No search and no suggestions for similar addresses.
- No new library.

## Test spec

Confirmed by the owner on 2027-01-01. No second company, because there is no real data yet.

> **Title:** An address that does not exist shows our own page
> **Situation:** I am logged in as Ada Dunn.
> **Action:** I open `/does/not/exist`.
> **Expected:** I see "Page not found" and the top bar with my initials "AD". The browser is told
> "not found" (404).

> **Title:** From the not found page I get back to the start
> **Situation:** I am logged in and on the not found page.
> **Action:** I click "Back to the start".
> **Expected:** I am on the home page.

> **Title:** Without a login, an address that does not exist shows the login page first
> **Situation:** I am not logged in.
> **Action:** I open `/does/not/exist` and log in.
> **Expected:** I first see the login page, then "Page not found".
> **Must not happen:** I can tell before the login that the address does not exist.

> **Title:** The not found page is readable, accessible and usable by keyboard
> **Situation:** I am logged in, on a desktop or a phone, in light or dark mode.
> **Action:** I open `/does/not/exist`.
> **Expected:** It passes the same checks for contrast, accessibility and keyboard as the other
> pages, and nothing is cut off with large text.

Two more, chosen by the owner on 2027-01-01 after the review:

> **Title:** The not found page fits on the screen without scrolling
> **Situation:** I am logged in, on a desktop or a phone.
> **Action:** I open `/does/not/exist`.
> **Expected:** I see the whole page at once, without scrolling.

> **Title:** A form sent to an address that does not accept one shows the not found page
> **Situation:** I am logged in.
> **Action:** A form is sent to the component page, which accepts none.
> **Expected:** I see "Page not found" with the top bar.

One more, chosen by the owner on 2027-01-01 before the merge:

> **Title:** When I am logged in and open /login, I am on the start page
> **Situation:** I am logged in.
> **Action:** I open `/login`.
> **Expected:** I see the start page with my data.
> **Must not happen:** "Page not found" or the login page is shown.

## Subtasks

- [x] 1. Owner's review of this plan, and the test spec
- [x] 2. The page, with the tests from the spec
- [x] 3. Review against `REVIEW.md`, then the owner's review

## Open questions

- none

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · plan · confirmed by the owner with the look and all four cases
- 2027-01-01 · build · the page with its four tests; they fail when a fault is built in on purpose
- 2027-01-01 · review · a fresh reviewer found that large text was only tested on the phone; fixed.
  `DESIGN.md` now names the not found page as centred, as in the picture the owner confirmed
- 2027-01-01 · review · the owner added two cases and decided that `/login` leads to the start page
  for somebody who is logged in; that has its own case too
- 2027-01-01 · done · merged and live (#89)
