# Working rules for Pocket CFO v2

v2 is a durable application. The owner is involved in every step. The plan as a whole is
in `docs/plans/v2.md`, the design in `DESIGN.md`. The open cards are
in `docs/plans/backlog.md`.

## How a card is built

1. The agent writes a short plan for the card in `docs/plans/`. No code yet.
2. The owner reviews the plan and writes its cases into the spec of the area, in `docs/specs/`, on the
   branch of the card.
3. The agent implements the test spec and the code.
4. The change is reviewed against `REVIEW.md`, and real findings are fixed.
5. The owner reviews the code. Every card, also small ones.
6. The owner decides when it is merged. One pull request per card, squash-merged into one
   commit on `v2`.

GitHub accepts changes to `v2` only through a pull request whose checks are green: formatting
(`gofmt`), linting (`golangci-lint`) and all tests. Every merge into `v2` runs them again and
is then deployed to https://pocket-cfo.titaniumcoder.com.

Nothing is added that the plan does not name. If the work shows that something is missing,
the agent asks.

## Tests

- **The owner writes the test spec, always.** The agent only implements it. It does not
  add, drop or reinterpret cases.
- If a case is unclear, contradictory or seems to be missing, the agent asks before
  implementing. It may suggest a case; the owner decides and writes it.
- **Business tests only**: a test describes what a user or company experiences, such as
  "three entries of 20 minutes on one day are reported as 1 h". No tests that repeat the
  structure of the code.
- **Tests are mandatory.** A card without a test spec is not started, and it is done only
  when every case in the spec passes.
- All cases that are valid now are in `docs/specs/`, one file per business area. The overview is
  `docs/specs/README.md`. Plans only link to them.
- Links go in both directions: a spec links to its tests and plans, and they link to the spec.
- Each case has a title, and the test has the same title. The skill `/check-specs`, which only the owner
  starts, compares them. An area has rules with MUST, and each rule has its cases:

  ```markdown
  ### Requirement: Rounding
  The report MUST round the hours of a day, not single entries.

  #### Scenario: Short entries add up before rounding
  - **GIVEN** Acme has three entries of 20 minutes on 5 January, and rounding is on
  - **WHEN** I open the hours report for January
  - **THEN** 5 January shows 1 h for Acme
  - **AND** the entries themselves do not change
  ```

- Exception: the phone trial (TIT-4) has a checklist for the owner instead of tests.
- The look is tested on the component page, which shows every component: contrast and
  accessibility are checked automatically, in light and dark mode.
- Tests go through the app the way a user does, against a real Postgres
  database. Only outside services (WorkOS, AI, mail) are replaced.
- A failing test is never changed to make it pass. Either the code is wrong,
  or the owner changes the spec.

## Tenants

- The company is the tenant. The rules are in `docs/plans/v2.md`, "How tenants are kept
  apart", and apply to every card.
- Every test spec contains at least one case with a second company. If it is
  missing, the agent asks for it. Not needed as long as there is no access to real data
  (until TIT-6).

## Database

- **Only migrations change the structure of a database**: live, in development and in the tests. Never by
  hand, and never by the app.

## Dependencies

- Every new library, tool or outside service needs the owner's OK first, also for tests and
  development.
- The request says what it is for, what the standard library offers instead, and how hard it
  would be to remove later.
- The libraries named in `docs/plans/v2.md` are suggestions until each one is approved.

## Structure

- Programs are in `cmd/`, the code of the app in `internal/`, and files that all areas share, such as
  the stylesheet and icons, in `web/`.
- One folder per business area in `internal/`, such as hours, clients and invoices. Not by technical
  layer.
- An area holds everything it needs: rules, database access, pages and tests.
  It uses another area only through what that area offers, never through its tables.

## Version 1 and the Elixir version

- No code is copied from v1 (`main`).
- The Elixir version (`v2-elixir-unused`) is a reference. Nothing is taken over unless the
  owner asks for it.

## Code style

- Code explains itself: small functions and clear names. A comment only gives a reason that the code
  cannot show, never what the code does.
