# HTTPS only

- **Status**: done, live since 2027-01-01 (#92)
- **Card**: TIT-33 in Linear, part of TIT-5
- **Needs**: nothing. TIT-34 adds the other security headers in the same place.

## Goal

The live app is reachable only over HTTPS, and the browser remembers that. So even the first
request of a later visit is not sent unprotected.

## How it works today

Fly sends whoever opens `http://pocket-cfo.titaniumcoder.com` on to HTTPS (`force_https` in
`fly.toml`). That first request still travels over HTTP, and somebody on the same network could
answer it. The browser is not told to remember HTTPS.

## What is built

- Every answer of the live app says "use only HTTPS for this address for one year"
  (`Strict-Transport-Security: max-age=31536000`). That includes pages, errors, redirects and the
  stylesheet. Each visit starts the year again.
- A user sees no difference. A browser that knows the rule goes to HTTPS by itself, and does not
  offer to go on when the certificate is wrong.
- The app knows it is live because its own address (`BASE_URL`) starts with `https://`.
- On your own computer the app stays on HTTP and sends no rule.
- One small place in `internal/app/headers.go` sets headers for all answers. TIT-34 adds there.

## What is not built

- No other security headers (TIT-34).
- No change in `fly.toml`. Fly keeps sending HTTP on to HTTPS.
- No new library.

## Decided in this card

Each point is open to change by the owner.

- **One year.** It is a common value, `titaniumcoder.com` already sends it, and it is the shortest
  the preload list would accept. OWASP's example uses two years.
- **One year at once, without trying shorter times first.** The address has one server behind it
  and HTTPS already works. A mistake is hard to undo: a browser keeps the rule until it expires or
  until it gets `max-age=0` over HTTPS.
- **No `includeSubDomains`.** The card says the rule covers only this address.
- **No `preload`.** The preload list needs `includeSubDomains` on the main domain, and leaving the
  list takes months.
- **The app sets the header, not Fly.** So it is tested here and stays when the host changes.

## Test spec

Proposed by the agent. The owner confirms or changes them in the review; nothing is merged before.
No second company, because there is no real data yet.

The tests run the app with its live address. The step from HTTP to HTTPS is done by Fly and is not
tested here.

> **Title:** The live app tells my browser to use only HTTPS for one year
> **Situation:** The app runs with its https address.
> **Action:** I open the start page, the component page, an address that does not exist and the
> stylesheet, also without a login, I log in and out, and a login fails.
> **Expected:** Every answer tells the browser to use only HTTPS for one year.

> **Title:** The rule is only for the address of the app
> **Situation:** The app runs with its https address.
> **Action:** The same as above.
> **Expected:** The rule is for this address only.
> **Must not happen:** The rule reaches other addresses (`includeSubDomains`) or asks to be built
> into browsers (`preload`).

> **Title:** On my own computer the app stays on HTTP
> **Situation:** The app runs with an http address.
> **Action:** The same as above.
> **Expected:** No answer tells the browser to use HTTPS.

## Subtasks

- [x] 1. The header, with the proposed tests
- [x] 2. Owner's review of this plan, the test spec and the code

## Open questions

None. The owner chose one year on 2027-01-01.

## Progress log

- 2027-01-01 · plan and build · written and built together, as the owner asked for the whole of
  TIT-5. Each test fails when a fault is built in on purpose
- 2027-01-01 · review · approved by the owner. At the owner's wish the settings of Fly were compared
  with its documentation: `force_https` is still the documented way, and the live app sends every HTTP
  address that was tried on to HTTPS
- 2027-01-01 · live · merged (#92); the live app sends the rule
