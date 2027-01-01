# Login redirect and back

- **Status**: done, live since 2027-01-01 (#88)
- **Card**: TIT-32 in Linear, part of TIT-5
- **Needs**: TIT-29 and TIT-31 (done). It comes before splitting up `main.go`, TIT-30 (owner,
  2027-01-01), so the code stays in `main.go` for now.

## Goal

Whoever opens a page without being logged in gets the login page, and after the login is on the page
they wanted. New pages are protected without anybody having to think of it.

## How it works today

- Only the component page checks the login, with its own lines of code. A new page that forgets
  them would be open to everybody.
- After every login you land on the home page, whatever you wanted to open.

## What is built

### Every page needs a login
- The check is in one place, in front of all pages. A page is public only if it is on a short list:
  the start page, log in, the way back from WorkOS, log out, and the stylesheet.
- **The start page `/` is never protected** (owner). Later it is the marketing page, a one-pager.
  Until then it shows "Log in", or the WorkOS data after the login, as today.
- **More public pages come later** (owner): the legal ones that EU law requires, such as data
  privacy. Each is added to the list by its own card.
- Without a login, or after its 24 hours, the login page appears **at the address you opened**.
- An address that does not exist shows the login page too. After the login it says "not found", as
  today (the real page for that is TIT-36).

### Back to the page you wanted
- "Log in" remembers the page, with everything after the `?`, until you come back from WorkOS.
- It is remembered in our own short-lived cookie, which today already protects the login. WorkOS
  could carry it for us, but then it would learn which pages you open.
- If the login fails, the page with the error message still knows where you wanted to go. Only after
  10 minutes at WorkOS is it forgotten, and you land on the home page.

### Never to another site
- Only an address inside this app is accepted. Everything else, including tricks such as
  `//example.com`, leads to the home page. This is checked when you come back, right before the jump.

### A form sent after the login has expired
Confirmed by the owner. There is no such form yet, so this is the rule for later ones:
- Nothing is saved, and the login page appears. After the login you are on the home page.
- The form is **not** sent again by itself: after a break, or as somebody else on the same device,
  that could do something nobody wants.
- Keeping what was typed is decided with the first real form. Hours on the phone are safe anyway,
  because unsent messages are kept there.

## What is not built

- No 90-day session, and no signing out of a lost device (TIT-7).
- If a login is ended at WorkOS, our app does not notice until the 24 hours are over (TIT-7).
- No change to the look or to the WorkOS settings. No new library.

## Test spec

Confirmed by the owner on 2027-01-01. No second company, because there is no real data yet. As in the other tests, WorkOS is replaced; the real one is in the checklist below.

> **Title:** After logging in I am on the page I wanted
> **Situation:** I am not logged in.
> **Action:** I open the component page with `?from=mail` at the end, click "Log in" and log in.
> **Expected:** I first see the login page, then the component page, still with `?from=mail`.

> **Title:** When my login has expired, I log in and go on
> **Situation:** I logged in more than 24 hours ago.
> **Action:** I open the component page and log in again.
> **Expected:** I first see the login page, then the component page.

> **Title:** The way back never leads to another site
> **Situation:** Somebody prepares a login that should lead to example.com afterwards, written in
> different ways, such as `https://example.com`, `//example.com` and `/\example.com`.
> **Action:** I log in with it.
> **Expected:** I am on the home page of Pocket CFO.
> **Must not happen:** I am on another site.

> **Title:** Every address needs a login, unless it is public
> **Situation:** I am not logged in.
> **Action:** I open the component page, and an address that does not exist.
> **Expected:** Each shows the login page. The start page and the stylesheet open without a login.

> **Title:** When the login fails, I can try again and still get to my page
> **Situation:** I opened the component page and clicked "Log in", but WorkOS refuses the login.
> **Action:** I come back, see "The login did not work. Please try again." and log in again.
> **Expected:** I am on the component page.
> **Must not happen:** I am logged in after the refused attempt.

> **Title:** A login that was not started in this browser is refused
> **Situation:** I am not logged in, and I did not click "Log in".
> **Action:** I open a link that ends a login, such as one that somebody sent me.
> **Expected:** I see the login page with "This login has expired. Please log in again."
> **Must not happen:** I am logged in.

> **Title:** A form sent without a login does nothing
> **Situation:** I am not logged in.
> **Action:** A form is sent to a page that needs a login.
> **Expected:** I see the login page. After logging in, I am on the home page.
> **Must not happen:** The form is carried out, now or after the login.

One more, chosen by the owner on 2027-01-01 after the review:

> **Title:** After opening /login or /logout directly, I log in and am on the start page
> **Situation:** I am not logged in.
> **Action:** I open `/login`, or `/logout`, as if it were a page, and log in.
> **Expected:** I first see the login page, then the start page.
> **Must not happen:** "Not found" is shown.

## Checklist with the real WorkOS

For the owner, on the review server at http://localhost:8080, which uses WorkOS Staging:

- [x] Open `/components?from=mail` without a login, log in by email code: I am back there.
  (Tried on the live app, not in Staging.)
- [x] The same with GitHub.
- [x] Log out, then click the browser's back button and open the page again: the login page appears.
- [x] Click "Log in", go back from the WorkOS page without logging in, click "Log in" again: it works.
- [ ] On the phone, after the merge: open the component page of the live app and log in.

## Subtasks

- [x] 1. Owner's review of this plan, and the test spec
- [x] 2. The check in front of all pages, and the way back, with the tests from the spec
- [x] 3. Review against `REVIEW.md`, then the owner's review with the checklist

## Open questions

- none. The marketing page is on titaniumcoder.com (owner, 2027-01-01), so `/` stays the start page of
  the app, before and after the login.

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · plan · confirmed by the owner with all seven cases; `/` and the later legal pages are
  public, so the case "Every address needs a login" says so now
- 2027-01-01 · build · login check in front of all pages and the way back, with the seven tests; each
  was seen failing with a fault built in on purpose
- 2027-01-01 · review · a fresh reviewer found no security hole, but two tests that missed something
  and a page that was forgotten when its address had a backslash after the `?`; all fixed
- 2027-01-01 · review · the owner confirmed the login with the real WorkOS Staging and added the case for
  `/login` and `/logout`
- 2027-01-01 · done · merged and live (#88); the owner confirmed the login by email code on the live app
