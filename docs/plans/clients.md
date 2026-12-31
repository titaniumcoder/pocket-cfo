# Clients · the first part of v2

- **Status**: stopped on 2026-12-31; replaced by `docs/plans/v2.md` on the new `v2` branch (v2 is rewritten in Go)
- **Initiative**: "v2 Clients" on the Board
- **Asked in**: Inbox thread "v2 clients backlog"

This is the living plan for the whole clients part. Each card below gets its own plan
(`docs/plans/<card>.md`, from `TEMPLATE.md`) before it is built. Every time a card
changes column, this file is updated in the same commit: its status in the table, its
box in the graph, and a line in the progress log.

Cards are kept small: one screen or one rule each.

## Goal

The owner keeps their clients in the app. The owner invites a client to their portal;
an invited client signs in with a magic link to the email the owner keeps for them,
sees their own portal, and can link their own account
so that one login reaches every company that invoices them. Invoices, and everything
else outside clients, are only placeholders for now.

## Scope

- **In**: the client form, the list, archiving, a page per client, a clients panel on
  the dashboard, portal invitations, client sign-in by magic link, the client
  portal, linking an own account, the invoices-from-others page, unlinking, revoking
  portal access.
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
  PI["6 · Portal invitation"]
  ML["7 · Client login by magic link (dropped)"]
  PP["8 · Client portal page"]
  LA["9 · Link own account in portal"]
  O["10 · Invoices from others page"]
  U["11 · Unlink own account"]
  RV["12 · Revoke portal access"]
  CC["13 · Card component"]
  SC["14 · Sidebar component"]
  UU["15 · UUID ids everywhere"]
  T["Tax regime per client (blocked)"]
  R3["Tax regimes and note templates (REF-3), not in this part"]
  M["Client invoice mail (much later)"]

  F --> L
  L --> AR
  L --> D
  F --> DB
  F --> PI
  L --> PI
  UU --> PI
  PI --> PP
  PP --> LA
  LA --> O
  LA --> U
  PI --> RV
  D -.-> T
  R3 -.-> T
  D -.-> M
  style ML stroke-dasharray: 5 5
  style T stroke-dasharray: 5 5
  style R3 stroke-dasharray: 5 5
  style M stroke-dasharray: 5 5
```

## Cards

| # | Card | Status | Needs | What it covers |
|---|---|---|---|---|
| 1 | Client form | done (#71) | — | create and edit one client with v1 §4.2 fields; contact email unique per company; validation; tenancy test |
| 2 | Client list | done (#77) | 1 | the company's clients in a table, each opening its page; empty state; tenancy test |
| 3 | Archive and delete | done (#79) | 2 | archive, restore, delete; archived ones behind a filter; any client can be deleted until real invoices exist |
| 4 | Client detail page | done (#72) | 2 | opened from the list: the record and the empty "Invoices" card; needs only the list, so QA can test it alone |
| 5 | Clients dashboard panel | backlog | 1 | client count, recently changed clients, New client, the empty "Invoices" card |
| 6 | Portal invitation | done (#80) | 1, 2, 15 | portal off by default; from the client form and the client list the owner sends an invitation (mail with a magic link), which turns it on; inviting again turns it back on; the link signs the client in, onto a placeholder portal page |
| 7 | Client login by magic link | dropped | 6 | was: an invited client asks for a new link with their contact email. Dropped: a client whose link stopped working asks the owner, who invites again |
| 8 | Client portal page | backlog | 6 | the client's own page at one company: the details the owner keeps about them, read only, and the empty "Invoices" card |
| 9 | Link own account in portal | backlog | 8 | from the portal the client links their own account, confirmed by mailed link, never automatic |
| 10 | Invoices from others page | backlog | 9 | an account linked to several clients sees every company that bills it, each with the empty "Invoices" card |
| 11 | Unlink own account | backlog | 9 | the client unlinks their account from a company's portal; access through it ends at once |
| 12 | Revoke portal access | backlog | 6 | from the client form and the client list the owner turns a portal off; sessions and linked accounts lose access at once; back on only by inviting again |
| 13 | Card component | done (#73) | — | one `<.card>` for every titled card, optionally collapsible; the client page, client form and settings use it |
| 14 | Sidebar component | done (#74) | — | one sidebar opened from a trigger (focus in, Escape, backdrop and close button close it); the client Details sidebar uses it |
| 15 | UUID ids everywhere | done (#75) | — | users, login tokens, connected logins and clients get random UUID ids, written the way Phoenix generates binary ids; must land before Portal invitation |
| 16 | Client without address | done (#78) | 1 | a client without street and postal code is valid and can be saved; city, country and the contact email stay required |
| — | Tax regime per client | blocked | 4, REF-3 | v1 §6 resolver shown on the client page |
| — | Client invoice mail | much later | 4 | per-client subject, body, Cc |

## Decisions

- 2026-12-05 One account for owners and clients: a person who runs their own company
  sees, on the same login, the companies that invoice them. This differs from
  V2-SPEC POR-2, which recommended a separate client login (owner).
- 2026-12-05 A client signs in with a magic link to the contact email the owner
  entered (owner).
- 2026-12-05 Linking an own account happens in the portal and is confirmed by the
  person through a mailed link, never automatic (owner).
- 2026-12-05 Invoices are an empty card reading "Invoices" everywhere in this part; no
  dummy invoice data (owner).
- 2026-12-05 The tax regime per client stays in the backlog, blocked on tax regimes
  and their note templates (owner).
- 2026-12-05 The client's invoice mail is much later (owner).
- 2026-12-06 Clients have no number; the list is ordered by name (owner, client list
  review).
- 2026-12-05 Tasks stay small: the client form and the client list are two cards
  (owner).
- 2026-12-05 A magic-link sign-in is a client-only session that reaches only that
  client's portal, until the person links an own account (owner).
- 2026-12-05 No token link for the portal: the magic link is enough (owner).
- 2026-12-05 A client's portal is off until the owner sends an invitation; revoking
  turns it off, and inviting again is the only way back on. Both controls sit in the
  client form and the client list (owner).
- 2026-12-05 The client detail page needs only the client list, so QA can test it on
  its own (owner).
- 2026-12-05 Each card is one pull request, reviewed per card and squash-merged into
  one commit on v2; subtask commits live on the card's branch (owner).
- 2026-12-05 A client has one language and an on/off switch for printing the company's
  second language; the company names that language later. After creating or editing a
  client, the form goes to the client's page, `/clients/<id>` (card 4) (owner, reviews
  of #71).
- 2026-12-05 For later, when the company's own language exists (CFG-1, REF-1): if a
  client's invoice language already is the company's own language, "print our own
  language additionally" has nothing to add; the effective-language rule must skip it
  and the form should say so (owner).
- 2026-12-06 Portal invitation comes before Client login by magic link; the
  invitation link already signs the client in, onto a placeholder portal page, and
  card 7 only adds asking for a new link (owner).
- 2026-12-06 Clients cannot ask for a new link themselves: there is no inflow of
  client emails, and it is too risky. A client whose link stopped working asks the
  owner, who invites again. Card 7 is dropped (owner, review of #81).
- 2026-12-05 New cards are kept here and on the Board, not added to V2-SPEC.md, which
  is not a living document (owner).

## Open questions

- none

## Progress log

One line per change, newest last.

- 2026-12-05 · plan · backlog of nine cards and the graph written from the Inbox thread
- 2026-12-05 · plan · owner's review: form and list split, magic-link sign-in replaces the invite, portal page and linking an own account added, tax regime blocked, invoice mail much later
- 2026-12-05 · plan · owner's answers: client-only session until an own account is linked; no token link
- 2026-12-05 · plan · owner's review: detail page needs only the list; portal off until invited, invitation and revoke in the client form and list
- 2026-12-05 · plan · one pull request per card, squash-merged (rules in README.md)
- 2026-12-05 · card 1 · Client form in review as PR #71
- 2026-12-05 · card 1 · review feedback taken; address lookup becomes its own card
- 2026-12-05 · card 1 · second review: the form goes to the client's page after saving; card 4 moved to to do
- 2026-12-05 · card 1 · a placeholder client page at /clients/:id; card 4 replaces it
- 2026-12-05 · card 1 · approved; waiting for the squash-merge of #71
- 2026-12-05 · card 4 · Client detail page started, before the list (owner); card 1 done
- 2026-12-05 · card 4 · Client detail page in review as PR #72
- 2026-12-05 · card 4 · review: placeholder client list at /clients and navigation; card 2 replaces the list
- 2026-12-05 · card 4 · second review: contact first, collapsible address and tax ids, own-language wording; note for CFG-1/REF-1 recorded
- 2026-12-05 · card 4 · third review: details sidebar on the client page
- 2026-12-05 · card 4 · approved; waiting for the squash-merge of #72
- 2026-12-06 · card 4 · squash-merged as 5309189
- 2026-12-06 · cards 13, 14 · Card component and Sidebar component added (owner); card 13 started
- 2026-12-06 · card 13 · Card component in review
- 2026-12-06 · card 13 · approved; waiting for the squash-merge of #73
- 2026-12-06 · card 13 · squash-merged as c8c7ada
- 2026-12-06 · card 14 · Sidebar component started
- 2026-12-06 · card 14 · Sidebar component in review
- 2026-12-06 · card 14 · approved; waiting for the squash-merge of #74
- 2026-12-06 · card 14 · squash-merged as 109315b
- 2026-12-06 · card 15 · UUID ids everywhere added (owner's card) and started; Portal invitation needs it
- 2026-12-06 · card 15 · UUID ids everywhere in review
- 2026-12-06 · card 15 · approved; production database emptied; waiting for the squash-merge of #75
- 2026-12-06 · card 15 · squash-merged as 00d7ae1; production rebuilt with UUID ids; its row no longer mentions the shared schema module, which the review removed
- 2026-12-06 · card 2 · Client list started
- 2026-12-06 · card 2 · Client list in review
- 2026-12-06 · card 16 · Client without address added to the backlog (owner, client list review)
- 2026-12-06 · card 2 · review: the client number is removed everywhere (card 1's row no longer mentions it)
- 2026-12-06 · card 2 · squash-merged as 8259d42
- 2026-12-06 · card 16 · Client without address started
- 2026-12-06 · card 16 · Client without address in review
- 2026-12-06 · card 16 · review: city and country stay required, only street and postal code are optional
- 2026-12-06 · card 16 · second review: required fields get a star on their label instead of a subtitle
- 2026-12-06 · card 16 · third review: a plain star in the client form's required labels, no component change
- 2026-12-06 · card 16 · fourth review: `.input` adds the star to a required input's label
- 2026-12-06 · card 16 · approved; squash-merge next
- 2026-12-06 · card 16 · squash-merged as f7057e6
- 2026-12-06 · card 3 · Archive and delete started
- 2026-12-06 · card 3 · Archive and delete in review
- 2026-12-06 · card 3 · review: an index for the client list
- 2026-12-06 · card 3 · approved; squash-merge next
- 2026-12-06 · card 3 · owner: the migration gets explicit up and down
- 2026-12-06 · card 3 · approved again after the migration changes; squash-merge next
- 2026-12-06 · card 3 · squash-merged as 8067125
- 2026-12-06 · card 6 · Portal invitation started, before card 7 (owner)
- 2026-12-06 · cards 6, 7 · the client session moves from card 7 to card 6 (owner)
- 2026-12-06 · card 7 · dropped: clients ask the owner for a new link (owner, review of #81)
- 2026-12-31 · plan · stopped: v2 is rewritten in Go; the open cards are planned anew in `docs/plans/v2.md` on the new `v2` branch (owner)
