# Database

- **Status**: plan, waits for the owner's review
- **Card**: TIT-55
- **Needs**: nothing

## Goal

The app can store data safely: changes to the tables reach the live database by themselves, every test
runs against a real Postgres, and the app connects with a role that cannot get around the tenant locks.
The first tables come with TIT-6.

## What a user notices

Nothing. No page uses the database yet.

## How it is today

- There is a database at Neon, in Frankfurt, with Postgres 18. The plan of the phone trial
  says it was emptied on 2026-12-31; that was not checked again.
- It sleeps after 5 minutes without use and wakes up in a few hundred milliseconds (Neon's docs).
- Fly still has the `DATABASE_URL` of the Elixir version. The Go app does not read it.
- **The standard role at Neon gets around row-level security.** That is true for every role made in
  Neon's console ([docs](https://neon.com/docs/manage/roles)). With it, our second lock would do nothing,
  and nobody would notice.

## What is built

### 1. Two roles

| Role | Used by | May |
|---|---|---|
| the existing owner role | only the program that changes tables | everything |
| `pocketcfo_app`, new | the app and the tests | only what is granted for each table |

- `pocketcfo_app` is made with SQL, not in Neon's console, so it gets no special rights.
- **The app checks its own role on every new connection.** If the role can get around row-level security
  or owns a table, the app refuses to work with the database. So a wrong setting cannot switch the lock off
  unnoticed.
- The app never gets the address of the owner role. It is a secret on GitHub, not on Fly.

### 2. Changes to the tables

- Numbered SQL files in `internal/db/migrations/`, such as `0001_companies.sql`. Each runs once, in order,
  each in its own transaction. Only forward: a mistake is fixed with the next file.
- A small program, `cmd/migrate`, runs them. It remembers what has run, and stops if a file that has
  already run was changed. Two runs at the same time wait for each other.
- GitHub runs it after the checks and before the deployment. If it fails, nothing is deployed and the old
  version keeps running.
- **For a moment the old version works with the new tables.** So a column is first added and used, and
  removed only in a later pull request.

### 3. The connection

- `internal/db` opens the connections and runs something in a transaction. The areas use it; it knows no
  area itself.
- At most 5 connections per machine, and unused ones are closed after a minute, before Neon goes to sleep.
- Connects directly, not through Neon's pooler: the app has its own pool, and there are at most 10
  connections.
- No regular check that asks the database whether it is alive. It would keep Neon awake day and night.

### 4. Tests

- Every test gets its own empty database, a copy of one with all tables. Tests stay independent and run at
  the same time.
- The app in the tests uses `pocketcfo_app`, as it does live, so the locks are on in every test.
- Here, Postgres 18 runs in a container with Podman, which needs no `sudo`, and only in memory. On GitHub
  it is a service of the check.
- Without Postgres the tests fail with a message that says how to start it. They are never skipped.

## Rules for all later tables

They apply from TIT-6 on and go into `AGENTS.md`.

- **Ids** are UUIDs in version 7, which Postgres 18 makes itself. They cannot be guessed by counting, and
  new rows still end up next to each other.
- **Money** is a whole number in the smallest unit, always next to its currency. Nothing that can be
  calculated is stored.
- **Points in time** are stored with time zone; days, such as the date of an invoice, as a date only.
- **Every business table** has a `company_id`, and its key is the company and the id together. A reference
  always includes the company.
- **Rights are granted table by table.** A table that must never change, such as the change history, gets
  no right to change or delete.

## How the tenant lock works (built in TIT-6)

```mermaid
flowchart LR
  R[Request] --> S[Session: who is it?]
  S --> M{Member of<br/>this company?}
  M -- no --> N[Not found]
  M -- yes --> T[Transaction with<br/>this company set]
  T --> P[(Postgres shows only<br/>rows of this company)]
```

```sql
alter table clients enable row level security;
alter table clients force row level security;
create policy tenant on clients
  using (company_id = nullif(current_setting('app.company_id', true), '')::uuid);
```

The company is set only for the transaction, so the next request on the same connection cannot inherit it.

Tried on 2027-01-02 on a real Postgres 18, outside the project:

| Tried | Result |
|---|---|
| no company set | 0 rows |
| company A reads | only rows of A |
| company A adds a row for B | refused |
| company A changes a row of B | 0 rows changed |
| a record of A points to a client of B | refused |
| after the transaction, on the same connection | 0 rows |
| a role like Neon's standard role | **sees all rows** |
| 20 test databases, 8 at a time, in memory | 0.15 seconds |

Without `nullif`, the query after a transaction ends with an error instead of 0 rows, because Postgres
leaves an empty text behind.

## Needs the owner's OK

| What | For | Without it | Removing it later |
|---|---|---|---|
| `pgx` (library) | talking to Postgres | Go has only a general interface and always needs a driver | hard: every area uses it |
| Postgres image, with Podman | tests here | installing Postgres on the computer | easy |
| Postgres as a service on GitHub | tests there | none | easy |

`pgx` brings five more packages: `pgpassfile`, `pgservicefile` and `puddle`, and from the Go team `x/sync` and
`x/text`.

**Not in this card: `sqlc`**, which writes Go code from our SQL. It is useful from the first real queries on,
so it is decided with TIT-6.

**No library for the table changes.** We need about 100 lines of our own. `goose` lists 89 packages
and `golang-migrate` 207, mostly for databases we do not use; `tern` lists 23.

## Needed from the owner

- The OK for the three lines above.
- Making the role `pocketcfo_app` at Neon and putting the two addresses in place, on Fly and on GitHub. The
  agent prepares the commands; the passwords are never in the chat or the repo.

## What is not built

- No tables for users, companies or clients, and no row-level security yet (TIT-6).
- No copy of the live data on the computer.
- The other old secrets of the Elixir version on Fly stay, until the owner wants them gone.

## Test spec

The owner writes it. Suggestion: **no new cases**, because a user notices nothing. All existing cases must
pass, now with a database behind the app. No second company, because there is no data yet.

Suggested checks by hand, before and after the merge:

- [ ] With the address of the standard role, the app refuses to use the database
- [ ] A table change with a mistake stops the deployment, and the live app keeps running
- [ ] After the deployment, the live database has the list of table changes

## Open questions

1. **How far back can the live data be restored?** Neon keeps 1 day now; our plan allows up to 7, for
   $0.20 per GB a month. Recommended: 7 days, as soon as real data is in it.
2. **A second copy outside Neon?** Restoring works only as long as the Neon account does. Recommended: a card
   of its own, before the first real invoice.

## Progress log

- 2027-01-02 · plan · written; the tenant lock and the test databases tried on Postgres 18
