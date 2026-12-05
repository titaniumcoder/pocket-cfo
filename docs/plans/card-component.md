# Card component

- **Status**: approved, waiting for the squash-merge
- **Part**: `docs/plans/clients.md` (card 13)
- **Card**: crd_01M9438JSE1WT5XMX4PWG2SS9F
- **Pull request**: titaniumcoder/pocket-cfo#73
- **Needs**: none

## Goal

Every card in the app looks and behaves the same, and a page can let the owner fold a
card away when it holds less important details.

## Approach

- **Component**: `<.card>` in `core_components.ex`, next to `<.header>`, so every
  LiveView and controller template has it.

  ```heex
  <.card id="client-contact" title="Contact">…</.card>
  <.card id="client-address" title="Address" collapsible open={false}>…</.card>
  ```

  - `title` (required) renders as the small uppercase heading the app already uses;
    an optional `:subtitle` slot gives the one line of explanation under it. No
    heading buttons yet: no page needs them, and a button inside a collapsible
    heading would also fold the card.
  - `level` (1, 2 or 3, default 2) is the title's heading level. 2 and 3 use the
    small uppercase title; 1 is the page heading of a page that is a single card
    (sign-in), large and centered.
  - `collapsible` (default off) makes the heading a toggle. `open` (default on) is
    the starting state of a collapsible card.
- **Collapsing** uses the browser's own `<details>` and `<summary>`: keyboard and
  screen readers work without custom JavaScript, and a chevron turns with the state.
  `JS.ignore_attributes(["open"])` on mount keeps a card the owner opened or closed
  that way when LiveView re-renders the page.
- **Who moves onto it**: every card in the app outside the marketing home page: the
  client page (Contact, Invoices), the client form (Company, Contact, Address,
  Invoicing), account settings (Email, Connected logins), the dashboard (Account),
  and, with `level={1}`, the login page and the link-account pages, each a narrow
  centered box with the card inside.
- **Not here**: the sidebar (its own card, Sidebar component).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; card 4 marked done in the part plan.
- [x] 2. `<.card>` with title, subtitle and the collapsible option; component tests.
  The link-account pages' own `card` becomes `auth_box`, which freed the name.
- [x] 3. The client page, the client form and account settings use `<.card>`; a card
  may have no content (the empty Invoices card).
- [x] 4. Pull request and guided review; the browser run waits for the owner, as the
  review server was stopped for low memory.

Review feedback (owner, 2026-12-06):

- [x] 5. `auth_box` becomes `auth_card` and is built on `<.card>`; a card's title is
  optional, so the sign-in style boxes (link-account pages, login) use the same card,
  and the dashboard's Account card moves onto it as well.
- [x] 6. Back to review.

Second review (owner, 2026-12-06):

- [x] 7. The title is required again and gets a heading `level` (1, 2 or 3, default 2);
  level 1 is a page heading, large and centered. `auth_card` is gone: the sign-in
  style pages are a narrow centered box holding a `level={1}` card.
- [x] 8. Back to review: approved.

## Done when

- `<.card>` renders a titled card; with `collapsible` it opens and closes from its
  heading, starting open or closed as asked.
- Component tests cover the plain card with its subtitle, and a collapsible card
  starting open and starting closed.
- The pages listed above render through `<.card>` and their existing tests still
  pass.
- `mix precommit` is green.

## Decisions

- 2026-12-06 Native `<details>` for collapsing instead of JS commands, so it works
  before LiveView connects and needs no extra script (Claude, for review).
- 2026-12-06 Card and sidebar are two Board cards, one component each (owner asked
  for both; split by the small-cards rule).
- 2026-12-06 No `:actions` slot until a page needs one (Claude, for review).
- 2026-12-06 The sign-in style boxes use `<.card>` too (owner, review).
- 2026-12-06 Instead of untitled cards, the title takes a heading level; the narrow
  centered box around a sign-in card is layout, not a card, so there is no
  `auth_card` (owner, second review).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; card 4 done in the part plan, cards 13 and 14 added
- 2026-12-06 · subtask 2 · `<.card>` in core components, plain or collapsible via `<details>`; 3 component tests; link-account `card` renamed `auth_box`
- 2026-12-06 · subtask 3 · client page, client form and settings render their cards through `<.card>`; content is optional, with a test
- 2026-12-06 · subtask 4 · pull request and guided review; no browser run, the server stays off until the owner asks
- 2026-12-06 · subtask 5 · `auth_card` on top of `<.card>`, card title optional (with a test); login and dashboard boxes use `<.card>`
- 2026-12-06 · subtask 7 · card title required again with a heading `level`; `auth_card` removed, sign-in pages use `level={1}` cards; level test replaces the untitled one
- 2026-12-06 · subtask 8 · approved by the owner; squash-merge next
