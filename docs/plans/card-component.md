# Card component

- **Status**: in progress
- **Part**: `docs/plans/clients.md` (card 13)
- **Card**: crd_01M9438JSE1WT5XMX4PWG2SS9F
- **Pull request**: <link, once opened>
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
    an optional `:subtitle` slot gives the one line of explanation under it, and an
    optional `:actions` slot puts buttons on the right of the heading.
  - `collapsible` (default off) makes the heading a toggle. `open` (default on) is
    the starting state of a collapsible card.
- **Collapsing** uses the browser's own `<details>` and `<summary>`: keyboard and
  screen readers work without custom JavaScript, and a chevron turns with the state.
  `JS.ignore_attributes(["open"])` on mount keeps a card the owner opened or closed
  that way when LiveView re-renders the page.
- **Who moves onto it**: every titled card in the signed-in app today: the client
  page (Contact, Invoices), the client form (Company, Contact, Address, Invoicing)
  and account settings (Email, Connected logins). The login and link-account boxes
  are not titled cards and stay as they are.
- **Not here**: the sidebar (its own card, Sidebar component).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; card 4 marked done in the part plan.
- [ ] 2. `<.card>` with title, subtitle, actions, and the collapsible option;
  component tests.
- [ ] 3. The client page, the client form and account settings use `<.card>`.
- [ ] 4. Manual run in the browser, pull request and guided review.

## Done when

- `<.card>` renders a titled card; with `collapsible` it opens and closes from its
  heading, starting open or closed as asked.
- Component tests cover the plain card, subtitle and actions, and a collapsible card
  starting open and starting closed.
- The pages listed above render through `<.card>` and their existing tests still
  pass.
- `mix precommit` is green.

## Decisions

- 2026-12-06 Native `<details>` for collapsing instead of JS commands, so it works
  before LiveView connects and needs no extra script (Claude, for review).
- 2026-12-06 Card and sidebar are two Board cards, one component each (owner asked
  for both; split by the small-cards rule).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; card 4 done in the part plan, cards 13 and 14 added
