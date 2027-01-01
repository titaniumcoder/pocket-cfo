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

The cases are in the [pages spec](../specs/pages.md) and the [auth spec](../specs/auth.md).
Confirmed by the owner on 2027-01-01. No second company, because there is no
real data yet.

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
