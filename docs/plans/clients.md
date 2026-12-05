# Clients · the first part of v2

- **Status**: planned
- **Initiative**: "v2 Clients" on the Board
- **Asked in**: Inbox thread "v2 clients backlog"

This is the living plan for the whole clients part. Each card below gets its own plan
(`docs/plans/<card>.md`, from `TEMPLATE.md`) before it is built. Every time a card
changes column, this file is updated in the same commit: its status in the table, its
box in the graph, and a line in the progress log.

Cards are kept small: one screen or one rule each.

## Goal

The owner keeps their clients in the app. A client signs in with a magic link to the
email the owner keeps for them, sees their own portal, and can link their own account
so that one login reaches every company that invoices them. Invoices, and everything
else outside clients, are only placeholders for now.

## Scope

- **In**: the client form, the list, archiving, a page per client, a clients panel on
  the dashboard, client sign-in by magic link, the client portal, linking an own
  account, the invoices-from-others page, unlinking, portal access on or off.
- **Placeholder**: wherever invoices will go, an empty card reading "Invoices". There
  is no invoice data, not even dummy data.
- **Blocked**: the tax regime per client needs tax regimes and their note templates
  (REF-3), which this part does not build. The card stays in the backlog.
- **Much later**: the client's invoice mail.
- **Stubbed inside the cards**: countries (REF-2), languages (REF-1) and the company
  profile (CFG-1), as fixed lists or minimal fields until those parts are built.

## Graph

An arrow means "needs this first". Dashed: blocked or much later.

```mermaid
graph TD
  F["1 · Client form"]
  L["2 · Client list"]
  AR["3 · Archive and delete"]
  D["4 · Client detail page"]
  DB["5 · Clients dashboard panel"]
  ML["6 · Client login by magic link"]
  PP["7 · Client portal page"]
  LA["8 · Link own account in portal"]
  O["9 · Invoices from others page"]
  U["10 · Unlink a client login"]
  PA["11 · Portal access on/off"]
  T["Tax regime per client (blocked)"]
  R3["Tax regimes and note templates (REF-3), not in this part"]
  M["Client invoice mail (much later)"]

  F --> L
  L --> AR
  F --> D
  F --> DB
  F --> ML
  ML --> PP
  PP --> LA
  LA --> O
  LA --> U
  PP --> PA
  D -.-> T
  R3 -.-> T
  D -.-> M
  style T stroke-dasharray: 5 5
  style R3 stroke-dasharray: 5 5
  style M stroke-dasharray: 5 5
```

## Cards

| # | Card | Status | Needs | What it covers |
|---|---|---|---|---|
| 1 | Client form | backlog | — | create and edit one client with v1 §4.2 fields; app-assigned number; contact email unique per company; validation; tenancy test |
| 2 | Client list | backlog | 1 | the company's clients in a table, each opening its page; empty state; tenancy test |
| 3 | Archive and delete | backlog | 2 | archive, restore, delete; archived ones behind a filter; any client can be deleted until real invoices exist |
| 4 | Client detail page | backlog | 1 | the record, Edit, the empty "Invoices" card; later panels land here |
| 5 | Clients dashboard panel | backlog | 1 | client count, recently changed clients, New client, the empty "Invoices" card |
| 6 | Client login by magic link | backlog | 1 | a client asks for a magic link with the contact email the owner entered; it opens a client-only session for that client's portal; no invite step |
| 7 | Client portal page | backlog | 6 | the client's own page at one company: the details the owner keeps about them, read only, and the empty "Invoices" card |
| 8 | Link own account in portal | backlog | 7 | from the portal the client links their own account, confirmed by mailed link, never automatic |
| 9 | Invoices from others page | backlog | 8 | an account linked to several clients sees every company that bills it, each with the empty "Invoices" card |
| 10 | Unlink a client login | backlog | 8 | the client unlinks, or the owner revokes; access ends at once |
| 11 | Portal access on/off | backlog | 7 | the owner turns a client's portal on or off; off ends sign-in and linked access at once; no token link |
| — | Tax regime per client | blocked | 4, REF-3 | v1 §6 resolver shown on the client page |
| — | Client invoice mail | much later | 4 | per-client subject, body, Cc |

## Decisions

- 2026-12-05 One account for owners and clients: a person who runs their own company
  sees, on the same login, the companies that invoice them. This differs from
  V2-SPEC POR-2, which recommended a separate client login (owner).
- 2026-12-05 A client signs in with a magic link to the contact email the owner
  entered; there is no invite step (owner).
- 2026-12-05 Linking an own account happens in the portal and is confirmed by the
  person through a mailed link, never automatic (owner).
- 2026-12-05 Invoices are an empty card reading "Invoices" everywhere in this part; no
  dummy invoice data (owner).
- 2026-12-05 The tax regime per client stays in the backlog, blocked on tax regimes
  and their note templates (owner).
- 2026-12-05 The client's invoice mail is much later (owner).
- 2026-12-05 Tasks stay small: the client form and the client list are two cards
  (owner).
- 2026-12-05 A magic-link sign-in is a client-only session that reaches only that
  client's portal, until the person links an own account (owner).
- 2026-12-05 No token link for the portal: the magic link is enough, and the owner only
  turns a client's portal on or off (owner).
- 2026-12-05 New cards are kept here and on the Board, not added to V2-SPEC.md, which
  is not a living document (owner).

## Open questions

- none

## Progress log

One line per change, newest last.

- 2026-12-05 · plan · backlog of nine cards and the graph written from the Inbox thread
- 2026-12-05 · plan · owner's review: form and list split, magic-link sign-in replaces the invite, portal page and linking an own account added, tax regime blocked, invoice mail much later
- 2026-12-05 · plan · owner's answers: client-only session until an own account is linked; no token link
