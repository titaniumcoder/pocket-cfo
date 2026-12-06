# UUID ids everywhere

- **Status**: approved, waiting for the squash-merge
- **Part**: `docs/plans/clients.md` (card 15)
- **Card**: crd_01M93K9A1AMSPSCTAF66PNT3Y4
- **Pull request**: titaniumcoder/pocket-cfo#75
- **Needs**: none

## Goal

Every record has a random id that reveals nothing (not how many users exist, not
which one came first), and every new table gets one without anyone having to
remember it.

## Approach

Done the way Phoenix generates an app with binary ids (`mix phx.new --binary-id`,
checked in the `phx.gen.auth` and `phx.gen.schema` templates), with no module or
setting of our own:

- **Schemas**: users, login tokens and connected logins get the two lines Phoenix
  writes into each schema, `@primary_key {:id, :binary_id, autogenerate: true}` and
  `@foreign_key_type :binary_id`; the client's `@foreign_key_type` becomes
  `:binary_id`.
- **Migrations**: the first migrations are edited to create those tables with a
  `:binary_id` primary key and `references(:users, type: :binary_id)`, as Phoenix
  writes them. Production holds no data yet, so there is no conversion migration;
  its database is rebuilt from the edited migrations.
- **New tables**: `generators: [binary_id: true]` was already set, so
  `phx.gen.schema`, `phx.gen.live` and friends write the same lines; the scope's
  `schema_type` is `:binary_id`, as `phx.gen.auth --binary-id` sets it.
- **Code that assumed whole numbers**: disconnecting a connected login parsed the id
  as an integer; it now checks for a UUID, so a wrong or foreign id is still "not
  found". Tests that used made-up integer ids use UUIDs.
- **Not here**: UUIDv7 (time-ordered) ids. Random v4 like the clients already have,
  so ids say nothing about when a record was made.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; card 14 marked done in the part plan, card 15 added.
- [x] 2. The migration that converts users, login tokens and connected logins to UUIDs
  and rewrites every `user_id`, together with `PocketCfoV2.Schema` in every schema
  (the two only work together); run over the dev database's real rows, with counts
  compared before and after. Disconnecting a connected login checks for a UUID, as
  the tests failed without it (was subtask 4).
- [x] 3. The Repo migration defaults, so new tables get UUIDs; the scope's
  `schema_type` for generators is `:binary_id` too.
- [x] 4. Pull request and guided review.

Review feedback (owner, 2026-12-06):

- [x] 5. No shared schema module and no Repo migration defaults: per-schema
  `@primary_key` lines and edited first migrations, as Phoenix generates them; the
  conversion migration goes, as production holds no data.
- [x] 6. Back to review: approved. Production database emptied by the owner first.

## Done when

- Users, login tokens, connected logins and clients have UUID ids and UUID `user_id`s.
- A database built from scratch with the edited migrations passes every test.
- Another user's connected login, an unknown id and a non-UUID id are "not found".
- `mix precommit` is green.

## Decisions

- 2026-12-06 Convert in place with one migration instead of rewriting the first
  migrations, as production already holds users and clients (Claude, for review).
- 2026-12-06 Random UUIDv4, the same as the clients (Claude, for review).
- 2026-12-06 No shared schema module or Repo defaults: per-schema lines and explicit
  migrations, as Phoenix generates them; the first migrations are edited instead of
  converting, as production holds no data (owner, review). This replaces the
  in-place conversion decision above.

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; card 14 done and card 15 added in the part plan
- 2026-12-06 · subtask 2 · `PocketCfoV2.Schema` in every schema and the in-place UUID migration; checked on a copy of the dev database with a second user added (tokens, connected logins and clients per user equal before and after); connected logins are looked up by UUID; old subtask 4 folded in, as the tests need it
- 2026-12-06 · subtask 3 · Repo migration defaults to UUID keys and utc_datetime timestamps; a plain probe migration got UUID `id` and `user_id`; a test database built from scratch still migrates and passes (the old migrations now start with UUIDs, and the conversion still works on them)
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#75 and guided review
- 2026-12-06 · subtask 5 · shared schema module, Repo migration defaults and conversion migration removed; schemas carry Phoenix's `@primary_key` lines and the first migrations create binary ids; test database rebuilt from scratch, 187 tests green
- 2026-12-06 · subtask 6 · back to review
- 2026-12-06 · subtask 6 · approved by the owner after the production database was emptied; squash-merge next
