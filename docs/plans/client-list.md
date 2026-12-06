# Client list

- **Status**: done
- **Part**: `docs/plans/clients.md` (card 2)
- **Card**: crd_01M936753K447TZXQFJJTGZCNC
- **Pull request**: titaniumcoder/pocket-cfo#77
- **Needs**: card 1 (Client form), done

## Goal

On `/clients` the owner sees all their clients in one table and opens any of them;
with no clients yet, the page says so and offers New client.

## Approach

- **Context**: `Clients.list_clients(scope)` returns the scope's clients, filtered by
  its user in the query, ordered by name (ignoring case). A test proves a second company
  sees none of the first one's clients.
- **Page**: `ClientLive.Index` replaces its placeholder. Under the existing header
  with New client, a `<.table>` fed by a stream:
  - columns Name, City (with the country's flag), Contact email;
  - the name is a link to the client page, so the keyboard reaches it; a click
    anywhere on the row opens the page too;
  - rows ordered by name, ignoring case.
- **Empty state**: with no clients, the table gives way to a short line and a second
  New client button. Streams can't be counted, so the page keeps a
  `clients_empty?` assign.
- **Not here**: search, sorting by other columns, paging (the client count stays
  small for now), archived clients (card 3), portal status (card 6).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Dashboard Ecto stats plan marked done.
- [x] 2. `Clients.list_clients/1` with its tenancy test.
- [x] 3. The client list page: table, row links, empty state; LiveView tests.
- [x] 4. Pull request and guided review; no browser run, the review server stays off
  until the owner asks.

Review feedback (owner, 2026-12-06):

- [x] 5. Ordered by name instead of number; the country's flag next to the city; the
  review server runs on this branch. A client without an address is a separate
  backlog card (card 16).
- [x] 6. Back to review.

Second review (owner, 2026-12-06):

- [x] 7. The client number goes everywhere: schema, numbering on create, the form's
  subtitle and flash, the client page's subtitle, the list column; a migration drops
  the column with its unique index and check.
- [x] 8. Back to review.

Third review (owner, 2026-12-06):

- [x] 9. The client schema's moduledoc drops its line about `user_id`.
- [x] 10. Back to review.

## Done when

- `list_clients/1` returns only the scope's clients, by name; another company's
  scope gets an empty list (test).
- `/clients` lists each client with name, country flag, city and contact email, and the
  name opens the client page (test).
- With no clients, `/clients` shows the empty state with New client (test).
- `mix precommit` is green.

## Decisions

- 2026-12-06 Clients are listed by name; the number is internal (owner, review).
- 2026-12-06 Clients have no number at all: not in the list, the client page, the
  form or the database (owner, second review).
- 2026-12-06 The country shows as its flag, with the name as a tooltip and for screen
  readers (owner, review).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Dashboard Ecto stats plan marked done (3f5d2d9)
- 2026-12-06 · subtask 2 · `Clients.list_clients/1`, by number and filtered by the scope's user in the query; tests for order, the empty list and another company's list
- 2026-12-06 · subtask 3 · `/clients` lists the clients in a table (number, name, city, contact email) from a stream; the name links to the client page and the row opens it; empty state with New client; 4 new LiveView tests (order, link, tenancy, empty state)
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#77 and guided review
- 2026-12-06 · subtask 5 · ordered by name ignoring case, then number; `Countries.flag/1` and the flag next to the city (tooltip and screen-reader name); card 16 Client without address added to the backlog; dev server running on this branch
- 2026-12-06 · subtask 6 · back to review
- 2026-12-06 · subtask 7 · client number removed: schema field and unique constraint, numbering in `create_client/2`, form subtitle and flash (now the client's name), client page subtitle, list column; migration drops the column; tests updated, 195 green
- 2026-12-06 · subtask 8 · back to review
- 2026-12-06 · subtask 9 · `Client` moduledoc line about `user_id` removed (owner, review)
- 2026-12-06 · subtask 10 · back to review
- 2026-12-06 · subtask 10 · approved by the owner; squash-merge next
- 2026-12-06 · done · squash-merged as 8259d42
