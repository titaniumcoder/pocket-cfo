# Database

- **Status**: done, live since 2027-01-02 (#106)
- **Spec**: [companies](../specs/companies.md)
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

## Decided by the owner (2027-01-02)

- The plan, the four new dependencies, the three cases of the spec, and that the generated code is stored in the
  repo.
- The live database gets one company and one user, the owner, so that the work can start.
- Who may log in is decided by WorkOS, where sign-up is off. Our app saves everyone who logs in as a user and refuses
  nobody itself.
- First name, last name and picture are columns of their own, and all three may be missing.
- **The name is not taken from WorkOS**, which should know as little as possible. It stays empty until it can be entered
  in the app.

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
- `cmd/migrate` also connects once with the app's address. A wrong role or address therefore stops the
  deployment, and not the app.
- **Both addresses are secrets on Fly**, because the table changes run there: `DATABASE_URL` for the app and
  `MIGRATION_DATABASE_URL` for the owner role. Fly gives every secret to every machine of an app
  ([docs](https://fly.io/docs/apps/secrets/)), so the running app could read the second one too. It never
  does. The locks protect against mistakes in our code, not against someone who has taken over the machine.

### 2. Changes to the tables

- **Tool: goose** (proposal, see "Which tool for the table changes"). Used as a library.
- Numbered SQL files in `internal/db/migrations/`, such as `0001_companies_and_users.sql`. Each runs once,
  in order, each in its own transaction. Only forward: a mistake is fixed with the next file.
- **Only migrations change the structure of a database**, live, here and in the tests. Never by hand, never
  by the app. This is now a rule in `AGENTS.md`.
- A small program, `cmd/migrate`, starts goose with these files. Two runs at the same time wait for each
  other.
- **Fly runs it as the release command**, as with Phoenix. It starts once per deployment, in a temporary
  machine with the new image, directly before the app's machines are replaced. If it fails, Fly stops the
  deployment and the old version keeps running ([docs](https://fly.io/docs/reference/configuration/#run-one-off-commands-before-releasing-a-deployment)).

  ```toml
  [deploy]
    release_command = '/migrate'
  ```

- The `Dockerfile` also builds `/migrate`, and its `ENTRYPOINT` becomes `CMD`. Fly does not replace an
  `ENTRYPOINT`, so the release command would otherwise start the app instead of the table changes.
- Here, the same program changes the development database.
- **A file that is already merged is never changed.** goose does not notice that, so the check on GitHub
  refuses such a pull request.
- **For a moment the old version still works with the new tables**, until its machines are replaced. So a column is first added and used, and
  removed only in a later pull request.

### 3. The connection

- `internal/db` opens the connections and runs something in a transaction. The areas use it; it knows no
  area itself.
- **Every transaction sets the company, also when there is none.** Then nothing can be left over from an
  earlier one, not even in the tests, where many requests share one transaction (see "Tests").
- At most 5 connections per machine, and unused ones are closed after a minute, before Neon goes to sleep.
- Connects directly, not through Neon's pooler: the app has its own pool, and there are at most 10
  connections.
- **The app connects when it starts**, although no page needs the database yet (owner, 2027-01-02). If it cannot, or if
  the role is wrong, it stops with a message. After the app was asleep, the first page also waits for Neon to wake up.
- No regular check that asks the database whether it is alive. It would keep Neon awake day and night.

### 4. Queries with sqlc

- We write SQL, and `sqlc` writes the Go functions and types for it. Each area has its own `queries.sql` and
  its own generated code.
- **The check on GitHub makes sure that code and database match.** It builds the development database from the
  migrations, lets `sqlc` compare the generated code with it (`sqlc diff`), and has Postgres check every
  query (`sqlc vet`). If anything differs, the pull request cannot be merged.
- It is not the test database, because the tests can only run once the generated code exists.
- `sqlc` is not installed and not part of the app. It runs in its own container with a fixed version, the
  same here and on GitHub.

### 5. The first two tables

| Table | Columns | Postgres itself enforces |
|---|---|---|
| `companies` | id, name, created at | the name is not empty |
| `users` | id, WorkOS id, email, first name, last name, address of the picture, last login, created at | each WorkOS id exists only once |

- They are in the new area `internal/companies`, with queries to add and find them.
- The app may read, add and change rows in them, not delete.
- **The login saves the user**, if they are not there yet. Each login also takes over the email address and the address
  of the picture, and sets the time of the last login, which helps when something goes wrong. If the user cannot be saved, the login fails with the usual message.
- The address of the picture is only stored. The app still shows initials, and its security rules do not load pictures
  from other sites.
- Who belongs to which company, and the row-level security, stay in TIT-6.

### 6. Postgres here and on GitHub

- A `docker-compose.yml` in the repo starts Postgres 18, reachable only from this computer. The data stays
  when it is stopped.
- There are two databases in it: `pocketcfo_dev` for working with the app, and `pocketcfo_test` for the
  tests. The role `pocketcfo_app` is made at the first start.
- Docker needs `sudo` here. It is started once, in a window where the owner types the password, and Docker
  then starts it again by itself.
- The check on GitHub uses the same file, so both places run the same Postgres.

### 7. Demo data

- SQL files in `internal/db/seeds/`, next to the migrations, such as `0001_companies.sql` with two companies.
  They only add data and never change the structure.
- **goose loads them too.** It can run files without noting them as done
  (`WithDisableVersioning`, which its docs recommend for this). So they run again each time, and are written
  so that a second run adds nothing twice.
- The same data is in both databases: the tests load it themselves, and a small program, `cmd/seed`, loads it
  into the development database.
- **Never live.** The image for Fly contains neither the files nor `cmd/seed`.

### 8. Tests

- **At the start of a test run** the migrations build `pocketcfo_test`, followed by the demo data.
  If the migrations or the demo data have changed since the last run, the database is emptied and built again.
  So a change of branch leaves nothing behind.
- **Every test runs in one transaction that is rolled back at the end.** The app in the test works inside it,
  so all its requests see each other's changes and nothing stays.
- All browsers of one test use the same transaction, so two users in a test see the same data. It takes the
  requests one after the other.
- Ada has another WorkOS id in each test. Otherwise tests that run at the same time would wait for each other, because
  a login exists only once.
- **Tests do not depend on each other's data.** A test may rely on the demo data, and adds everything else
  itself.
- The app in the tests uses `pocketcfo_app`, as it does live, so the locks are on in every test.
- Without Postgres the tests fail with a message that says how to start it. They are never skipped.

Three limits of one transaction per test:

- If a browser leaves a page while the app is still asking the database, the connection closes, and with it the
  data of the test. This matters from the first page on that uses the database (TIT-6).
- Postgres' own clock stands still in it. Two rows added in one test have the same `created_at`.
- It cannot show what happens when two people save at the same moment. A test for that saves for real and
  cleans up after itself. None is needed in this card.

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

Tried on 2027-01-02 for the tests, with the compose file and its two databases:

| Tried | Result |
|---|---|
| two test programs start at the same time | one builds the database, the other waits and uses it |
| building it, with two small migrations | 0.2 seconds, and nothing to do in the next run |
| a changed migration | the database is built again |
| a refused row, then more work in the same test | works |
| 50 requests at the same time in one test | all 50 saved, one after the other |
| after all tests | only the demo data is left |
| demo data loaded twice with goose | nothing twice, and the list of migrations is untouched |
| a request without a company, after one with a company, in the same test | **sees the rows of that company**, unless every transaction sets the company; then 0 rows |
| a release command with our `ENTRYPOINT` | starts the app, not the command; with `CMD` it works |

The last line was tried with a container here, not on Fly.

## Needs the owner's OK

| What | For | Without it | Removing it later |
|---|---|---|---|
| `pgx` (library) | talking to Postgres | Go has only a general interface and always needs a driver | hard: every area uses it |
| `goose` (library) | the table changes | about 100 lines of our own | easy: the files are plain SQL |
| `sqlc` (tool, in a container) | Go code from our SQL | writing that code by hand | easy: the generated code is ordinary Go |
| Postgres image, in `docker-compose.yml` | working and testing here, and the check on GitHub | installing Postgres on the computer | easy |

`pgx` brings five more packages: `pgpassfile`, `pgservicefile` and `puddle`, and from the Go team `x/sync` and
`x/text`. `goose` adds `interpolate` and `multierr`.

## Needed from the owner

**Before the merge.** Without these, the deployment stops and the old version keeps running.

1. In Neon's SQL editor, look whether the database is empty. This must show no rows:

   ```sql
   select schemaname, tablename from pg_tables where schemaname not in ('pg_catalog', 'information_schema');
   ```

2. There, make the role for the app, with a long password of your own:

   ```sql
   create role pocketcfo_app login password '…';
   ```

3. Put both addresses on Fly. They are the direct ones, without `-pooler` in the name. With a space in front, most
   shells do not keep the command:

   ```sh
    fly secrets set -a pocket-cfo-v2 \
      DATABASE_URL='postgres://pocketcfo_app:…@…/…?sslmode=require' \
      MIGRATION_DATABASE_URL='postgres://<owner role>:…@…/…?sslmode=require'
   ```

**After the deployment**

1. Log out and log in again. That saves you as the first user.
2. In Neon's SQL editor, add the first company. Its name is not in the repo, because it is public:

   ```sql
   insert into companies (name) values ('…');
   ```

That the user belongs to the company is added in TIT-6, with the memberships.

**Here**, Postgres is started once, with the `sudo` password: `sudo docker compose up -d --wait`. Then
`go run ./cmd/migrate` and `go run ./cmd/seed` fill the development database.

## What is not built

- No memberships, no row-level security and no business tables yet (TIT-6).
- No check of the login against our users: WorkOS decides who may log in.
- No copy of the live data on the computer.
- The other old secrets of the Elixir version on Fly stay, until the owner wants them gone.

## Test spec

[Companies](../specs/companies.md), three cases. No page uses the tables yet, so their tests call the area directly.
[Auth](../specs/auth.md), "Who logs in is a user", three cases suggested by the agent, for the owner to confirm.

No second company yet: nothing belongs to a company before TIT-6.

Suggested checks by hand, before and after the merge:

- [ ] With the address of the standard role, the app refuses to use the database
- [ ] A table change with a mistake stops the deployment, and the live app keeps running
- [ ] After the deployment, the live database has the list of table changes

## Progress log

- 2027-01-02 · plan · written; the tenant lock and the test databases tried on Postgres 18
- 2027-01-02 · plan · the owner's review: a standard tool for the table changes (goose proposed), `sqlc` and two
  first tables in this card, restore and backup as their own card. Tried together on Postgres 18
- 2027-01-02 · plan · the owner's second review: Fly runs the table changes as release command, one test
  database with a transaction per test that is rolled back, Postgres from a `docker-compose.yml` with two
  databases. Tried on Postgres 18
- 2027-01-02 · plan · the owner's third review: goose also loads the demo data, for the tests and for
  development. Tried on Postgres 18
- 2027-01-02 · plan · approved and merged (#105); first company and user, and who may log in, decided
- 2027-01-02 · code · built. Tried besides the tests: migrations from the real image; an owner role like Neon's, which
  the app refuses; a faulty migration, which leaves nothing behind; the new tests fail without the database's rules
- 2027-01-02 · code · the owner's wish: the running app connects already now, and the browser tests run with the database
- 2027-01-02 · code · the owner's review: the login saves the user, WorkOS alone decides who gets in; names and picture
  as columns of their own
- 2027-01-02 · code · the owner's review: each login updates email, picture and last login; no name from WorkOS
- 2027-01-02 · live · merged (#106); Fly ran the migration, and the app connected with its own role
