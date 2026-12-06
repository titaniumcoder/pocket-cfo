# Client archive and delete

- **Status**: done
- **Part**: `docs/plans/clients.md` (card 3)
- **Card**: crd_01M9358T0YGW62CATEBVHBXGW2
- **Pull request**: titaniumcoder/pocket-cfo#79
- **Needs**: card 2 (Client list), done

## Goal

The owner archives clients they no longer work with, restores them, and deletes a
client entirely; archived clients are out of the way behind a filter.

## Approach

- **Database**: `clients.archived_at` (`utc_datetime`, null while active). An index
  on `(user_id, archived_at, lower(legal_name), inserted_at)` serves the list and
  replaces the plain `user_id` index (owner, review).
- **Context**: `archive_client/2`, `restore_client/2` and `delete_client/2`, each
  taking the scope first and matching the client's `user_id` against it; another
  company's client is `{:error, :not_found}`. `list_clients/2` takes
  `archived: true | false` (default `false`). Tenancy tests for all three.
- **Client page**: in the header, next to Details and Edit, Archive (Restore when
  archived) and Delete. Delete confirms with `data-confirm` ("Delete <name>? This
  cannot be undone."), then goes to the list with a flash. An archived client shows an
  "Archived" badge next to its name.
- **List**: "Active" and "Archived" switches above the table, patched as
  `/clients?show=archived`; Active is the default. The archived view has its own empty
  line.
- **Rules**: any client can be deleted until real invoices exist, archived or not. An
  archived client keeps its contact email (still unique per company) and can still be
  edited.
- **Not here**: blocking deletion once invoices exist; the portal turning off when a
  client is archived (cards 6 and 12).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Client without address plan and part plan marked done.
- [x] 2. `archived_at` migration; archive, restore, delete and the archived filter in
  the context, with tenancy tests.
- [x] 3. Client page: Archive/Restore, Delete, the Archived badge; LiveView tests.
- [x] 4. Client list: Active/Archived switch; LiveView tests.
- [x] 5. Pull request and guided review.

Review feedback (owner, 2026-12-06):

- [x] 6. An index for the list now that it filters on `archived_at`; it replaces the
  plain `user_id` index.
- [x] 7. Back to review.

After approval (owner, 2026-12-06):

- [x] 8. The migration gets explicit `up` and `down` instead of `change`.
- [x] 9. The migration's comment goes (owner, review).

## Done when

- Archive, restore and delete work on the scope's own clients and give "not found" for
  another company's client (tests).
- `list_clients/2` returns active clients by default and only archived ones with
  `archived: true` (test).
- From the client page the owner archives, restores and deletes a client (tests).
- `/clients` shows active clients; `/clients?show=archived` shows archived ones (tests).
- `mix precommit` is green.

## Decisions

- 2026-12-06 Archive and delete sit in the client page's header; Delete confirms first
  (Claude, told to the owner in the Inbox).
- 2026-12-06 An archived client keeps its contact email and stays editable (Claude,
  told to the owner in the Inbox).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Client without address plan and part plan marked done (f7057e6)
- 2026-12-06 · subtask 2 · `archived_at` column; `archive_client/2`, `restore_client/2` and `delete_client/2` update or delete in a query filtered by the scope's user; `list_clients/2` takes `archived:`; 10 new context tests, 4 of them for tenancy
- 2026-12-06 · subtask 3 · client page: Archive or Restore and Delete (confirmed with `data-confirm`) in the header, an "Archived" badge; a client deleted meanwhile goes back to the list; 4 new LiveView tests
- 2026-12-06 · subtask 4 · client list: Active and Archived switch patched as `?show=archived`, loaded in `handle_params`; its own empty line for no archived clients; 3 new LiveView tests
- 2026-12-06 · subtask 5 · pull request titaniumcoder/pocket-cfo#79 and guided review; review server on localhost:4000 from this branch
- 2026-12-06 · subtask 6 · index on `(user_id, archived_at, lower(legal_name), inserted_at)` replaces the `user_id` index; checked with EXPLAIN on 10,000 test rows: both lists use it
- 2026-12-06 · subtask 7 · back to review
- 2026-12-06 · subtask 7 · approved by the owner; squash-merge next
- 2026-12-06 · subtask 8 · migration split into `up` and `down`; rollback checked in dev: the plain `user_id` index comes back and `archived_at` goes
- 2026-12-06 · subtask 9 · migration comment removed
- 2026-12-06 · subtask 9 · approved by the owner; squash-merge next
- 2026-12-06 · done · squash-merged as 8067125
