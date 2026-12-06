# Client list

- **Status**: in review
- **Part**: `docs/plans/clients.md` (card 2)
- **Card**: crd_01M936753K447TZXQFJJTGZCNC
- **Pull request**: titaniumcoder/pocket-cfo#77
- **Needs**: card 1 (Client form), done

## Goal

On `/clients` the owner sees all their clients in one table and opens any of them;
with no clients yet, the page says so and offers New client.

## Approach

- **Context**: `Clients.list_clients(scope)` returns the scope's clients, filtered by
  its user in the query, ordered by client number. A test proves a second company
  sees none of the first one's clients.
- **Page**: `ClientLive.Index` replaces its placeholder. Under the existing header
  with New client, a `<.table>` fed by a stream:
  - columns Number, Name, City, Contact email;
  - the name is a link to the client page, so the keyboard reaches it; a click
    anywhere on the row opens the page too;
  - rows ordered by number, as numbers are given in order.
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

## Done when

- `list_clients/1` returns only the scope's clients, by number; another company's
  scope gets an empty list (test).
- `/clients` lists each client with number, name, city and contact email, and the
  name opens the client page (test).
- With no clients, `/clients` shows the empty state with New client (test).
- `mix precommit` is green.

## Decisions

- none yet

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Dashboard Ecto stats plan marked done (3f5d2d9)
- 2026-12-06 · subtask 2 · `Clients.list_clients/1`, by number and filtered by the scope's user in the query; tests for order, the empty list and another company's list
- 2026-12-06 · subtask 3 · `/clients` lists the clients in a table (number, name, city, contact email) from a stream; the name links to the client page and the row opens it; empty state with New client; 4 new LiveView tests (order, link, tenancy, empty state)
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#77 and guided review
