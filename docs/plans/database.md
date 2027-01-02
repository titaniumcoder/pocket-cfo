# Database

- **Status**: plan, reworked after the owner's first review, waits for the second
- **Card**: TIT-55
- **Needs**: nothing

## Goal

The app can store data safely: changes to the tables reach the live database by themselves, every test
runs against a real Postgres, and the app connects with a role that cannot get around the tenant locks. Two
first tables, companies and users, show that all parts work together.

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

- **Tool: goose** (proposal, see "Which tool for the table changes"). Used as a library.
- Numbered SQL files in `internal/db/migrations/`, such as `0001_companies_and_users.sql`. Each runs once,
  in order, each in its own transaction. Only forward: a mistake is fixed with the next file.
- A small program, `cmd/migrate`, starts goose with these files. Two runs at the same time wait for each
  other.
- GitHub runs it after the checks and before the deployment. If it fails, nothing is deployed and the old
  version keeps running.
- **A file that is already merged is never changed.** goose does not notice that, so the check on GitHub
  refuses such a pull request.
- **For a moment the old version works with the new tables.** So a column is first added and used, and
  removed only in a later pull request.

### 3. The connection

- `internal/db` opens the connections and runs something in a transaction. The areas use it; it knows no
  area itself.
- At most 5 connections per machine, and unused ones are closed after a minute, before Neon goes to sleep.
- Connects directly, not through Neon's pooler: the app has its own pool, and there are at most 10
  connections.
- No regular check that asks the database whether it is alive. It would keep Neon awake day and night.

### 4. Queries with sqlc

- We write SQL, and `sqlc` writes the Go functions and types for it. Each area has its own `queries.sql` and
  its own generated code.
- **The check on GitHub makes sure that code and database match.** It builds an empty database from the
  migrations, lets `sqlc` compare the generated code with it (`sqlc diff`), and has Postgres check every
  query (`sqlc vet`). If anything differs, the pull request cannot be merged.
- `sqlc` is not installed and not part of the app. It runs in its own container with a fixed version, the
  same here and on GitHub.

### 5. The first two tables

| Table | Columns | Postgres itself enforces |
|---|---|---|
| `companies` | id, name, created at | the name is not empty |
| `users` | id, WorkOS id, email, name, created at | each WorkOS id exists only once |

- They are in the new area `internal/companies`, with queries to add and find them.
- The app may read, add and change rows in them, not delete.
- No page uses them yet, and the login does not fill them (TIT-7).
- Who belongs to which company, and the row-level security, stay in TIT-6.

### 6. Tests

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

## Which tool for the table changes

| | goose | tern | golang-migrate |
|---|---|---|---|
| Plain SQL files, inside our program | yes | yes | yes |
| `sqlc` can read its files | yes | yes | yes |
| More packages in our program, besides `pgx` | 3 | 12 | not measured; its list has 207 |
| Latest version | November 2026 | August 2026 | not checked |

**Proposal: goose.** It is widely used, brings the least with it, and did what we need in the trial. The
first version of this plan counted 89 packages for it. That was its whole list, not what ends up in our
program.

Tried on 2027-01-02 with goose 3.30.2, sqlc 1.32.0 and Postgres 18, outside the project:

| Tried | Result |
|---|---|
| two migrations started at the same time | one did the work, the other found nothing to do |
| a file with a mistake in the second command | stopped, and nothing of that file stayed |
| generated code adds a company and reads it back | works, with an id made by Postgres |
| a company without a name | refused by Postgres |
| a new column in the migrations, but missing in the database | `sqlc diff` fails |

## Needs the owner's OK

| What | For | Without it | Removing it later |
|---|---|---|---|
| `pgx` (library) | talking to Postgres | Go has only a general interface and always needs a driver | hard: every area uses it |
| `goose` (library) | the table changes | about 100 lines of our own | easy: the files are plain SQL |
| `sqlc` (tool, in a container) | Go code from our SQL | writing that code by hand | easy: the generated code is ordinary Go |
| Postgres image, with Podman | tests here | installing Postgres on the computer | easy |
| Postgres as a service on GitHub | tests there | none | easy |

`pgx` brings five more packages: `pgpassfile`, `pgservicefile` and `puddle`, and from the Go team `x/sync` and
`x/text`. `goose` adds `interpolate` and `multierr`.

## Needed from the owner

- The OK for the five lines above.
- Making the role `pocketcfo_app` at Neon and putting the two addresses in place, on Fly and on GitHub. The
  agent prepares the commands; the passwords are never in the chat or the repo.

## What is not built

- No memberships, no row-level security and no business tables yet (TIT-6).
- No saving of users at the login (TIT-7).
- No copy of the live data on the computer.
- The other old secrets of the Elixir version on Fly stay, until the owner wants them gone.

## Test spec

The owner writes it. All existing cases must pass, now with a database behind the app. Suggested new cases,
for the simple test the owner asked for:

- A company that I add is there when I look for it
- A company without a name is refused
- The same login cannot become two users

No second company yet: nothing belongs to a company before TIT-6.

Suggested checks by hand, before and after the merge:

- [ ] With the address of the standard role, the app refuses to use the database
- [ ] A table change with a mistake stops the deployment, and the live app keeps running
- [ ] After the deployment, the live database has the list of table changes

## Open questions

1. **Is the generated code stored in the repo?** Either way, the check on GitHub compares it with the
   database.

   | | Stored | Not stored |
   |---|---|---|
   | Build and deployment | need only Go | also need `sqlc` and a database |
   | After a fresh copy of the repo | builds at once | generate first |
   | Review | shows what really runs, but is longer; GitHub can fold it up | shorter, but the code is not seen |
   | Forgotten to generate | the check fails | cannot happen |

   Recommended: stored, and folded up in reviews.

How far back live data can be restored, and the backup, are now TIT-56.

## Progress log

- 2027-01-02 · plan · written; the tenant lock and the test databases tried on Postgres 18
- 2027-01-02 · plan · the owner's review: a standard tool for the table changes (goose proposed), `sqlc` and two
  first tables in this card, restore and backup as their own card. Tried together on Postgres 18
