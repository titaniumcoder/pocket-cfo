# Split up main.go

- **Status**: done, approved by the owner on 2027-01-01 (#91)
- **Card**: TIT-30 in Linear, part of TIT-5
- **Needs**: TIT-29 (done)

## Goal

Each area has its own folder, as `AGENTS.md` asks, so that the next cards have a clear place for
their code. Nothing changes for the user.

## How it works today

- `main.go` holds the settings, the server start, the list of addresses, all of the login, and the
  home and not found pages. `look.go` holds the stylesheet and the component page.
- All pages are in one file, `templates.html`.
- The tests already replace WorkOS, but by changing the inside of the app. That works only as long
  as everything is in one folder.

## What is built

The usual structure of a Go web app (owner), with our business areas inside it:

```
cmd/
  pocketcfo/       main.go: reads the settings and starts the server. Nothing else
internal/
  app/             puts the areas together: the list of addresses, which of them are public,
                   the home page and the not found page
  auth/            authentication, and later authorization: log in, the way back, log out, the
                   session cookie, the check in front of private pages, the login page. WorkOS has
                   its own file in it
  ui/              shared components such as buttons and the top bar, and the component page
  testkit/         only for tests: starts the app with a browser and a stub for WorkOS
web/               what all areas share: the stylesheet and icons, later logos
docs/, go.mod, Dockerfile, fly.toml, DESIGN.md ...   stay at the top
```

- **This is the structure the Go team recommends** for a server
  ([Organizing a Go module](https://go.dev/doc/modules/layout)): `cmd/` holds one folder per
  program, `internal/` the code of the app. Go itself makes sure that no other project can use what
  is in `internal/`.
- **Business areas stay the rule inside `internal/`.** Clients, hours and invoices each get their
  own folder there, not folders by technical layer such as `handlers/` or `models/`.
- **`web/` holds only what is shared** (owner). Pages stay in their area, as `AGENTS.md` asks.
- **Not used**, although often seen: `pkg/`, which is for code that other projects may use.
- **`AGENTS.md`**, "Structure", says that programs are in `cmd/`, areas in `internal/` and shared files
  in `web/`.
- **Who may use whom**: `app` uses `auth` and `ui`; `auth` uses `ui`; `ui` uses neither. A
  later area such as clients is added in `app`.
- **Pages** move into the folder they belong to. The shared components are in `ui`.
- **Other areas learn from `auth` only who is logged in.** How the cookie and WorkOS work stays
  inside.
- **The user has an `Avatar`** (owner): the address of the picture that WorkOS sends. It is only kept,
  not shown yet. Whoever is logged in when this goes live gets it with the next login.
- **The tests use a stub for WorkOS**: it gives fixed answers in place of the real one. The
  connection to WorkOS and the clock are handed to the app when it starts. The real start uses the
  real ones, the tests the stub and a clock they can set. There is no switch for it in the live app.
- **Tests** move to their area: login tests to `internal/auth/`, look tests to `internal/ui/`,
  layout and not found tests to `internal/app/`. Titles, steps and expectations stay as they are;
  only how they start the app and call the shared helpers changes.
- **`Dockerfile` and `.dockerignore`** have to include the new folders and build
  `cmd/pocketcfo`. Today they only take files from the top folder.

## What must stay the same

- All addresses, pages, texts and the look.
- The cookies: their names, their content and the key. Whoever is logged in stays logged in when
  this goes live.
- The settings on Fly and in WorkOS.

## What is not built

- No change to the security of forms, cookies or headers (TIT-33, TIT-34, TIT-35).
- No database, no new library, and no empty folders for later areas.

## Test spec

Confirmed by the owner on 2027-01-01. No second company, because there is no real data yet.

No new cases. Nothing new can be experienced, so the 32 existing cases are the spec and must all
pass unchanged: 9 in `stylesheet.md`, 8 in `page-layout.md`, 8 in `login-redirect.md`
and 7 in `not-found-page.md`.

### Checked by hand before the merge

- [ ] Log in at http://localhost:8080 with the version before this card, start the new version, and
  reload: still logged in
- [ ] Log out and in again with the real WorkOS (Staging)
- [x] The Docker image builds and starts. The checks on GitHub do not build it, so a mistake there
  would only show at the deployment

## Subtasks

- [x] 1. Owner's review of this plan, and the test spec
- [x] 2. Move the code and the tests, adapt the `Dockerfile`
- [x] 3. Review against `REVIEW.md`, then the owner's review

## Open questions

- none

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · spec · confirmed by the owner: the 32 existing cases, unchanged
- 2027-01-01 · plan · reworked after the owner's review: `cmd/` and `internal/`, with the business
  areas inside `internal/`
- 2027-01-01 · plan · approved by the owner with comments: `testkit` and `ui` instead of `apptest`
  and `look`, and `web/` for shared files
- 2027-01-01 · build · code and tests moved. All 32 cases pass, and apart from the calls to the
  helpers and the path to `DESIGN.md` their text is the same as before. Old and new version side by side gave the same answer to
  108 requests, also with a login cookie in the old format. The image was built with Podman
- 2027-01-01 · review · a fresh reviewer found no change for the user and one misplaced comment about
  the cookie; fixed
- 2027-01-01 · review · the owner's comments: `login` is now `auth`, the user has an `Avatar`, and the
  check of the way back is simpler. The new check gave the same result as the old one for 5 million
  random addresses
- 2027-01-01 · review · session cookie checked (owner): none of 1,323 forged versions was accepted, nor
  one with another key or after its 24 hours. Still open: it is not tied to exactly our address
  (TIT-35), and a stolen cookie works until it expires, even after logging out (TIT-7)
- 2027-01-01 · review · the owner's comments: comments that only said what the code does are gone.
  Unclear names and long functions were changed instead; `auth` has an `Authenticator`
- 2027-01-01 · done · approved by the owner (#91)
