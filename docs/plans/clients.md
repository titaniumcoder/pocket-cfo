# Clients · the first part of v2

- **Status**: planned
- **Initiative**: "v2 Clients" on the Board
- **Asked in**: Inbox thread "v2 clients backlog"

This is the living plan for the whole clients part. Each card below gets its own plan
(`docs/plans/<card>.md`, from `TEMPLATE.md`) before it is built. Every time a card
changes column, this file is updated in the same commit: its status in the table, its
box in the graph, and a line in the progress log.

## Goal

The owner keeps their clients in the app. A client can sign in with their own account
and see every company that invoices them. Invoices, and everything else outside
clients, are only placeholders for now.

## Scope

- **In**: entering clients (v1 §4.2 fields), archiving them, a page per client, the
  tax regime per client, a clients panel on the dashboard, client logins (invite,
  invoices-from-others page, unlink), and the portal link.
- **Placeholder**: wherever invoices will go, a panel reading "Invoices". There is no
  invoice data, not even dummy data.
- **Later**: the client's invoice mail (CLI-3), once invoices are sent.
- **Stubbed inside the cards**: countries and EU membership (REF-2), languages
  (REF-1) and the company profile (CFG-1), as fixed lists or minimal fields until
  those parts are built.

## Graph

An arrow means "needs this first".

```mermaid
graph TD
  C1["1 · Client list and form (CLI-1)"]
  AR["2 · Archive and delete"]
  D["3 · Client detail page"]
  T["4 · Tax regime per client (CLI-2)"]
  DB["5 · Clients dashboard panel"]
  INV["6 · Invite client to log in"]
  O["7 · Invoices from others page"]
  U["8 · Unlink a client login"]
  P["9 · Portal link (CLI-4)"]
  M["Client invoice mail (CLI-3), later"]

  C1 --> AR
  C1 --> D
  C1 --> DB
  D --> T
  D --> INV
  INV --> O
  O --> U
  D --> P
  D -.-> M
  style M stroke-dasharray: 5 5
```

## Cards

| # | Card | Status | Needs | What it covers |
|---|---|---|---|---|
| 1 | Client list and form (CLI-1) | backlog | — | create, edit and list clients with v1 §4.2 fields; app-assigned number; contact email unique per company; tenancy test |
| 2 | Archive and delete | backlog | 1 | archive, restore, delete; archived ones behind a filter; any client can be deleted until real invoices exist |
| 3 | Client detail page | backlog | 1 | the record, Edit, the "Invoices" panel; the later panels land here |
| 4 | Tax regime per client (CLI-2) | backlog | 3 | v1 §6 resolver as a pure function, shown with the refusal reason |
| 5 | Clients dashboard panel | backlog | 1 | client count, recently changed clients, New client, the "Invoices" panel |
| 6 | Invite client to log in | backlog | 3 | the owner invites a contact email; the person confirms by mailed link; their account (new or existing) is linked to that client |
| 7 | Invoices from others page | backlog | 6 | a signed-in person sees every company that bills them, each with the "Invoices" panel |
| 8 | Unlink a client login | backlog | 7 | the client disconnects or the owner revokes; access ends at once |
| 9 | Portal link (CLI-4) | backlog | 3 | turn a client's link on or off and rotate it; a dummy portal page with the client's name and the "Invoices" panel |
| — | Client invoice mail (CLI-3) | later | 3 | per-client subject, body, Cc, attach-timesheet |

## Decisions

- 2026-12-05 One account for owners and clients: a person who runs their own company
  sees, on the same login, the companies that invoice them. This differs from
  V2-SPEC POR-2, which recommended a separate client login (owner).
- 2026-12-05 Linking a login to a client is always confirmed by the person through a
  mailed link, never automatic (owner, earlier rule for ACC-2).
- 2026-12-05 Invoices are a panel reading "Invoices" everywhere in this part; no
  dummy invoice data (owner).
- 2026-12-05 The portal link stays in this round; the client's invoice mail moves to
  later (owner).
- 2026-12-05 New cards are kept here and on the Board, not added to V2-SPEC.md, which
  is not a living document (owner).

## Open questions

- none

## Progress log

One line per change, newest last.

- 2026-12-05 · plan · backlog of nine cards and the graph written from the Inbox thread
