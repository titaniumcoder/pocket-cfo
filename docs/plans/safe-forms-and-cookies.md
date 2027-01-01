# Safe forms and cookies

- **Status**: done, live since 2027-01-01 (#94)
- **Card**: TIT-35 in Linear, part of TIT-5
- **Needs**: TIT-34 (done)

## Goal

Another site cannot send our forms in the user's name, and cannot put a login into the user's
browser.

## What a user notices

- After this goes live, everybody is logged out once and logs in again. Today that is only the
  owner. Whoever is logging in at that moment sees "This login has expired" and starts again.
- A form that does not come from Pocket CFO shows the page "Form not accepted", with the link
  "Back to the start". Nothing is done.
- Nothing else. The app's own forms work as before.

## How it works today

- A page on another site can send the "Log out" form. The browser then throws the login away.
- Another app under titaniumcoder.com can set a cookie for all of titaniumcoder.com. With it, a
  person can be logged in to somebody else's account without noticing.

## What is built

### Forms
- Go's own protection, `http.CrossOriginProtection`, stands in front of every address, also
  `/login`, `/logout` and every later form. No new library.
- Its rules (Go 1.27):
  - Reading a page (GET, HEAD, OPTIONS) is always allowed.
  - A browser says where a form comes from with `Sec-Fetch-Site`. Only "our own address" and
    "typed by the user" are allowed. Another app under titaniumcoder.com is refused too.
  - Without that header (for example Safari before 16.4), `Origin` must name the same host as the
    one that was opened.
  - Without both headers the request is let through. It comes from a program, not from a
    current browser.
- Behind Fly the app speaks HTTP while the browser sees HTTPS. This works, because only the host
  names are compared, and Fly passes the host on. That Fly does so could not be tried here. Only
  older browsers depend on it.
- A refused form gets the page "Form not accepted" (403), with the security headers. It has no
  top bar: from another site the browser does not send the login along, so the app does not know
  who is asking.

### Cookies
- On the live app the two cookies are called `__Host-session` and `__Host-login_state`. A browser
  accepts such a name only over HTTPS, from exactly this address, for this address only.
- On http://localhost the names stay `session` and `login_state`.
- They stay hidden from scripts, and on the live app they are sent only over HTTPS.

## Decided in this card

Each point is open to change by the owner.

- **The old names are not accepted.** Accepting them would keep the hole open. So everybody is
  logged out once.
- **The old cookies are not deleted in browsers.** The app never reads them again, and the browser
  throws them away by itself: the login after 24 hours at most, the other after 10 minutes. Code
  to delete them would have to stay for one day of use.
- **No list of trusted sites and no exceptions.** Nothing outside sends forms to us.
- **The refused page uses only components that exist.** So its only control is the link.
- **The browser tests of the live app now use HTTPS.** The test kit puts a proxy in front of the
  app, as Fly does, and Chrome opens the real address through it. Nothing goes to the real
  servers. For a page with only links, the look check has its own name, `ExpectReadableLinks`.

## What later cards must know

- **A GET must never change anything.** The protection lets every GET through. One small
  exception was there before: the way back from WorkOS ends a login that is under way, so another
  site can make me start it again. It cannot log me in or out.
- A service that sends something to us from a browser, from another site, needs an exception.
- A new cookie gets the `__Host-` name on the live app in the same way.

## What is not built

- No hidden token in forms.
- A stolen cookie stays valid until its 24 hours are over, also after a logout. That is TIT-7.
- No new library.

## Test spec

The cases are in the [security spec](../specs/security.md) and the [auth spec](../specs/auth.md).
Approved by the owner with the merge on 2027-01-01. No second company, because there is no
real data yet.

## Checklist on the live app

For the owner, after the merge. Points without a tick were not reported when the card was closed.

- [ ] I am logged out once, and can log in again.
- [ ] "Log out" works.
- [ ] The same on the iPhone.

If "Log in" or "Log out" shows "Form not accepted": revert the merge.

## Subtasks

- [x] 1. The protection, the cookie names, the page, with the proposed tests
- [x] 2. Owner's review of this plan, the test spec and the code

## Open questions

- none

## Progress log

- 2027-01-01 · plan and build · written and built together, as the owner asked for the whole of
  TIT-5. Each test fails when a fault is built in on purpose
- 2027-01-01 · review · a fresh reviewer tried the attacks in Chrome and built in nine more faults; all
  were noticed. Two notes added to this plan
- 2027-01-01 · fix · after combining this card with TIT-34, a test sent two requests to the real live
  app: a login with a made-up code, which was refused. The tests now use an address under
  `titaniumcoder.test`, which cannot exist on the internet
- 2027-01-01 · merge · approved by the owner, and merged after they had logged in on the live app with
  the headers of TIT-34 (#94)
- 2027-01-01 · closed with TIT-5
