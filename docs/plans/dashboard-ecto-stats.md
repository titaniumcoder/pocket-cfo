# Dashboard Ecto stats

- **Status**: in progress
- **Part**: none
- **Card**: crd_01M94E4NDQEM9FWTEWVBA3RFYZ
- **Pull request**: <link, once opened>
- **Needs**: none

## Goal

The admin dashboard's Ecto Stats page shows the database's health: table and index
sizes, locks, long-running queries, cache hit rates.

## Approach

- **Dependency**: `{:ecto_psql_extras, "~> 0.8.8"}` in `mix.exs`. LiveDashboard
  turns the Ecto Stats page on when this optional package is present, and finds
  `PocketCfoV2.Repo` from the `ecto_repos` config, so the route needs no change.
- **Neon**: the queries read Postgres's own statistics. Those that need the
  `pg_stat_statements` extension stay empty until it is turned on in Neon; the rest
  work at once.
- **Not here**: turning on `pg_stat_statements` in Neon.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the UUID ids plan marked done.
- [ ] 2. `ecto_psql_extras` added; the Ecto Stats page loads on the dev dashboard.
- [ ] 3. Pull request and guided review.

## Done when

- The admin dashboard has an Ecto Stats page for `PocketCfoV2.Repo` that loads.
- `mix precommit` is green.

## Decisions

- 2026-12-06 Added as a reviewed pull request (owner).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; UUID ids plan marked done (00d7ae1)
