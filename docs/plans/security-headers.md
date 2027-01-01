# Security headers

- **Status**: done, live since 2027-01-01 (#93)
- **Card**: TIT-34 in Linear, part of TIT-5
- **Needs**: TIT-33 (done)

## Goal

Every answer of the app tells the browser to be strict: use only our own files, do not let other
sites use the app, and empty the app's storage after a logout.

## What a user notices

Nothing. Pages look and work as before. After "Log out" the browser also throws away what the app
stored in it.

## What is built

Every answer, also errors, redirects and the stylesheet, carries these headers
(`internal/app/headers.go`). Checked on 2027-01-01 against the OWASP list, MDN and MDN's browser
data (version 8.1.14).

| Header | Value | What it means |
|---|---|---|
| `Content-Security-Policy` | see below | what a page may load and do |
| `Integrity-Policy` | `blocked-destinations=(script style)` | no script or style without a checksum |
| `X-Content-Type-Options` | `nosniff` | a file is only what we say it is |
| `X-Frame-Options` | `DENY` | no other page shows the app inside it |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | other sites see only our address, not the page |
| `Permissions-Policy` | camera, microphone, location and other devices off | |
| `Cross-Origin-Opener-Policy` | `same-origin` | other windows get no hold on ours |
| `Cross-Origin-Embedder-Policy` | `require-corp` | a page loads nothing foreign that has not agreed |
| `Cross-Origin-Resource-Policy` | `same-origin` | other sites cannot load our files |

The content security policy:

    default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self';
    form-action 'self' https://api.workos.com https://*.authkit.app;
    base-uri 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'

- `script-src 'self'` came with TIT-38, for the close button of messages. Only our own script file
  runs. Script written into a page is still blocked.
- The stylesheet link has a checksum (`integrity`), made from the file itself.
- "Log out" also sends `Clear-Site-Data: "storage"`. Never `"cookies"`: that would delete
  the cookies of all of titaniumcoder.com. Our login cookie is deleted as before.
- `Cache-Control: no-store` on pages and `Strict-Transport-Security` stay as they are.

## Log in, log out and WorkOS

"Log in" and "Log out" are forms. Chrome and Safari's engine also check the redirects after a form.
A missing address means the button does nothing.

Seen on 2027-01-01 without logging in:

- Log in: our app, then `api.workos.com`, then the login page below `authkit.app`. Live and local
  use different names there.
- What happens after that starts on WorkOS's page, also GitHub. Our rule does not apply there.
- Log out: our app, then `api.workos.com`, then back to us. With a real login WorkOS may also pass
  the `authkit.app` address. That could not be tried; it is allowed too.

## Decided in this card

Each point is open to change by the owner.

- **Question for you: "Log out" clears only storage, not the cache.** This differs from the card,
  which names both. In Chrome 159, `"cache"` made "Log out" wait 1.4 to 1.7 seconds with 60,000
  cached files of other sites (measured in the review of this card). MDN also lists waits of several
  seconds (Chromium bug 40233601). It gains very little, because our pages are never cached
  (`no-store`). The stylesheet stays cached.
- **`*.authkit.app`, not the two exact names.** The names differ between live and local work, and
  can be changed in WorkOS. A wrong name locks everyone out. The cost: a form on our pages could
  also be sent to the login page of another WorkOS customer. An attacker would first have to put a
  form into our page. The exact names are the stricter choice.
- **`connect-src 'self'`.** Pages may ask our own app. Only a script can do that, and none does
  yet. Without it, a test of the login card that asks for the start page from inside a page cannot
  run. htmx will need it too.
- **`img-src 'self'`.** There are no pictures, but browsers ask for `/favicon.ico` by themselves.
- **No reporting.** Browsers do not tell us what they block. It needs an address that takes
  reports without a login, and somebody who reads them. Worth it when there are scripts.
- **Integrity for styles stays in the header**, although no browser uses it by default yet. Chrome
  says so in its console. Our stylesheet is protected by its checksum anyway.
- **`Cross-Origin-Resource-Policy: same-origin`** as on the card. OWASP shows the weaker
  `same-site`.
- **The permissions list** names devices and sensors and payment. Some browsers do not know each
  name and say so in the console, for example `bluetooth` in Chrome on Linux.

## During a deployment

For a short moment an old page can ask for its stylesheet and get the new one. Its checksum does
not match, so the browser refuses it, and the page has no styles until it is loaded again.

## What later cards must know

- Only script files of the app run. Each needs a checksum in its tag, as `app.js` has.
- htmx puts HTML into the page. With Trusted Types a browser refuses that unless htmx gets a rule
  for it. Check this before htmx is added.
- `style="..."` in a page does nothing. Styles go into `app.css`.
- Pictures from other sites, such as the profile picture from WorkOS, are blocked.
- "Log out" empties the browser's storage. A saved light or dark choice (TIT-39) would be lost if
  it is kept there. For the chat this is wanted.
- A custom domain for WorkOS (needed for passkeys) must be added to `form-action` first.

## What is not built

- No `X-XSS-Protection`, `Expect-CT`, `Public-Key-Pins` (outdated, as on the card).
- No reporting.
- No new library.
- Answers that the app never makes have no headers: Fly's step from HTTP to HTTPS, Fly's page when
  the app is down, and the Go server's answer to a request it cannot read.

## Test spec

Proposed by the agent. The owner confirms or changes them in the review; nothing is merged before.
No second company, because there is no real data yet.

> **Title:** Every answer of the app carries the security headers
> **Situation:** The app runs.
> **Action:** I open pages, an address that does not exist and the stylesheet, with and without a
> login, I log in and out, a login ends well, and WorkOS refuses one.
> **Expected:** Every answer carries all headers of this plan.

> **Title:** My browser blocks nothing of the app itself
> **Situation:** I use Pocket CFO.
> **Action:** I open every page, log in and log out.
> **Expected:** Every page looks as it should.
> **Must not happen:** The browser blocks something.

> **Title:** A script or style that somebody smuggles into a page does nothing
> **Situation:** Somebody manages to put scripts and styles into a page, written into it or from
> another site.
> **Action:** I open the page.
> **Expected:** None of them has an effect.

> **Title:** A script cannot turn text into parts of the page
> **Situation:** I am on a page.
> **Action:** A script tries to add text as HTML.
> **Expected:** The browser refuses.

> **Title:** A form on my pages cannot be sent to another site
> **Situation:** Somebody manages to put a form into a page that sends to another site.
> **Action:** I press its button.
> **Expected:** I stay on the page.
> **Must not happen:** The other site gets the form.

> **Title:** Another site cannot show my app inside its page
> **Situation:** Another site has a page with a frame for Pocket CFO.
> **Action:** I open that page.
> **Expected:** The frame does not show the app.

> **Title:** A stylesheet that was changed on the way is not used
> **Situation:** Somebody changes the stylesheet between the app and my browser.
> **Action:** I open the app.
> **Expected:** The changed stylesheet has no effect.

> **Title:** Log in and log out work when WorkOS leads me through its login page
> **Situation:** WorkOS sends me on to its login page, which has another address, as live and as
> on my own computer.
> **Action:** I log in, log out, and log in again while WorkOS still knows me.
> **Expected:** Each time I arrive where I should.

> **Title:** After I log out, nothing that the app stored stays in my browser
> **Situation:** The app has stored something in the browser, and there is another cookie.
> **Action:** I log out.
> **Expected:** What the app stored is gone.
> **Must not happen:** The other cookie is deleted.

Not covered by a test:

- Of the permissions list, the tests ask Chrome only about camera, microphone and location.
- That `Integrity-Policy` blocks anything. The policy on scripts blocks all scripts first, and
  Chrome does not apply it to stylesheets. The tests check that the header is sent, that the
  stylesheet has a checksum that counts, and that it is asked for in the needed mode.
- How long "Log out" takes.

## What was checked outside the tests

On 2027-01-01, with the real WorkOS addresses (Staging) and without logging in:

- Chrome 159: "Log in" reaches the login page of WorkOS. Without `*.authkit.app` in the policy the
  browser stays on our page.
- WebKitGTK 2.54 (the engine of Safari, on Linux, not Safari itself): the same, both ways.
- Firefox: not checked, it is not installed.

## Checklist with the real WorkOS

For the owner. Points without a tick were not reported when the card was closed.

"Still known to WorkOS" means: in the browser's developer tools, delete only our cookie `session`,
then click "Log in". WorkOS should send you straight back or ask again, and you end up logged in.

Before the merge, in Chrome at http://localhost:8080. It is the only address besides the live one
that WorkOS accepts.

- [ ] Log in by email code: I am on the page I wanted.
- [ ] Log in with GitHub.
- [ ] Log in while still known to WorkOS.
- [x] Log out: I am back on the login page, without a long wait.
- [x] Log in again right after.
- [ ] The component page looks as before, with its colour boxes.

Right after the merge, on the live app, in Chrome, Safari, Safari on the iPhone and Firefox. The owner
logged in there once on 2027-01-01, and it worked; the browser was not noted.

- [ ] Log in, by email code or GitHub.
- [ ] Log in while still known to WorkOS (not on the iPhone).
- [ ] Log out, and log in again.
- [ ] The component page looks as before.

If "Log in" or "Log out" does nothing or fails on the live app: revert the merge.

## Subtasks

- [x] 1. The headers, the checksum, the logout, with the proposed tests
- [x] 2. Owner's review of this plan, the test spec and the code
- [x] 3. The checklist: login and logout on the computer, login on the live app

## Open questions

- none. The owner decided on 2027-01-01: any address below `authkit.app`, and "Log out" clears only the
  storage of the browser. Reports of what browsers block are not built, and `X-DNS-Prefetch-Control`,
  which OWASP mentions, is left out: it is not a standard.

## Progress log

- 2027-01-01 · plan and build · written and built together, as the owner asked for the whole of
  TIT-5. Each test fails when a fault is built in on purpose
- 2027-01-01 · review · a fresh reviewer's findings fixed: "Log out" clears only storage; the end of
  a login is covered; the tests notice a broken permissions list and a stylesheet asked for in the
  wrong mode; checklist split into before and after the merge
- 2027-01-01 · merge · the owner logged in, out and in again on their computer, "Login test worked";
  merged and live (#93). The lines of the checklist without a tick were not reported one by one
- 2027-01-01 · closed with TIT-5
