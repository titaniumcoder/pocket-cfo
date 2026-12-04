# PocketCFO

[![Build](https://github.com/titaniumcoder/pocket-cfo/actions/workflows/build.yml/badge.svg)](https://github.com/titaniumcoder/pocket-cfo/actions/workflows/build.yml)

> **This repository is feature-frozen.**
>
> This is a purely vibecoded project: written end to end in conversation with coding
> agents, never restructured by hand. By my own rule, a vibecoded codebase stops being
> worth maintaining after roughly six months — this one has been running in production
> for four of them, and every feature that mattered is now in it. Rather than keep
> growing a codebase I would soon retire anyway, I am writing a second version from
> scratch, taking the learnings from this one and building it as a real SaaS:
>
> **➡️ [`titaniumcoder/freelancer-pocket-cfo`](https://github.com/titaniumcoder/freelancer-pocket-cfo)**
>
> Until v2 takes over, this version stays in production: bugfixes and small corrections
> will still land and deploy here, but no new features and no release-driven work.

A freelancer's finance tracker and invoicing tool in one Go binary, MIT licensed.

- **Finance tracker** (`/`) — income predicted from an hourly rate, optionally from real
  Toggl-tracked hours, superseded by real invoiced income once an invoice is issued; a
  planned expense budget; and the money actually spent, reconciled from bank statements
  and shown beside the plan.
- **Invoicing** (`/invoicing`) — one JSON file per invoice, PDFs rendered by CI, a
  read-only viewer, and per-client portal links.
- **An agent-facing read API** (`/api`, `/mcp`) — six read tools over the budget, the
  committed actuals, the search history, the accounts and the invoices, so an agent can
  answer questions about the company's money. Data changes happen in the data repo, via
  git; see [`docs/AGENT-API.md`](docs/AGENT-API.md).
- **An uploads inbox** (`/uploads`, administrators only) — CSV, PDF and photo statements
  parsed into transactions by an OpenAI-compatible endpoint, reviewed, and committed to
  the data repo via the GitHub Contents API. The same inbox takes a client's timesheet
  (PDF, .xlsx or a photo), by upload or by mail, reads its hours and commits a draft
  invoice continued from that client's last one at once, with anything unclear noted
  on the draft; each draft has its own edit page. See ARCHITECTURE.md §12.

Clone it, `make generate`, `go run ./cmd/pocketcfo`, and it serves the fabricated sample
data in `data/`. That is enough to look around, and not enough to run a business — for
that you want your own data repo, which is what most of this README is about.

## The two-repo split

**This repo is code and sample data. Your real data belongs in a second, private repo.**

Nothing here is coupled to one business: the app reads its data from directories chosen
by environment variables, and a released image with your data copied over the sample data
is a complete deployment.

```
titaniumcoder/pocket-cfo            your-org/your-data  (private)
├── cmd/, internal/                 ├── data/           ← your invoices, budget, actuals
├── templates/, static/             ├── build/          ← rendered PDFs, committed by CI
├── data/        (samples)          ├── config.json     ← your rates and payroll law
└── Dockerfile   (samples baked)    ├── Dockerfile      ← FROM the published image
                                    └── .github/workflows/
```

`titaniumcoder/pocket-cfo-data` is the reference implementation of the right-hand side. It
holds no application code at all — only data, a validate-and-render pipeline, and a
Dependabot config that opens a pull request whenever this repo publishes a new image tag.

### Setting up your data repo

**1. Copy `data/` as a starting point.** It has one of everything, and each file's shape is
enforced by a schema. Keep the layout: the app's defaults point at these exact paths.

| Path | What it is | Schema |
|---|---|---|
| `data/issuer.json` | your business's legal and bank details | `schemas/issuer.json` |
| `data/recipients/NNNN.json` | one per client | `schemas/recipient.json` |
| `data/invoices/INV-*.json` | one per invoice; never edited after issue | `schemas/invoice.json` |
| `data/paid-invoices.json` | which invoices are paid, and when | `schemas/paid-invoices.json` |
| `data/users.json` | who may read which part, by email | `schemas/users.json` |
| `data/budget.json` | planned expenses; every category has a stable UUID, and is recurring, a one-off (`date`), bounded to a `from`/`until` month window, or stepped through dated `amount_changes`; plus planned `vacations` (`from`, optional `until`, `reason`) that lower the expected income | `internal/finance/data/budget.schema.json` |
| `data/actuals/YYYY-MM.json` | what was actually spent, per month | `internal/finance/data/actuals.schema.json` |
| `data/accounts.json` | real account balances, read at month end — `as_of` is always the last day of a month, and mid-month readings are refused; every reading is kept, and each account declares `kind` — `company` or `private` | `internal/finance/data/accounts.schema.json` |
| `config.json` | non-secret tunables and payroll law | `internal/finance/config` |

Payment lives in `data/paid-invoices.json` rather than in the invoice because an issued invoice
is never edited again, and budget categories carry UUIDs rather than names so that renaming
one does not orphan every transaction that cites it.

**2. Write a Dockerfile starting from the published image**, copying your data over the
samples. Every `*_DIR`/`*_FILE` default already points at these paths, so no env var
overrides are needed:

```dockerfile
FROM ghcr.io/titaniumcoder/pocket-cfo:v0.17.0
WORKDIR /app
COPY data ./data
COPY build ./build
COPY config.json ./config.json
```

The image already ships this repo's sample `catalog/notes.json` — the accountant-owned
catalog the invoice validators check the mandatory wording against, without which the
agent API's draft uploads refuse every commit. If your data repo carries its own
catalog, copy it over the sample in the same Dockerfile —
`COPY catalog ./catalog` — or point `CATALOG_DIR` at wherever it lives.

Point Dependabot at that `FROM` line and new releases arrive as pull requests.

**3. Set the secrets** your deployment needs — see [Configuration](#configuration).
Everything non-secret lives in `config.json` in your repo; everything secret lives in your
host's environment and in neither repo.

**4. Give CI the pipeline.** Four stages in order, each of them this repo's
`pocket-cfo-ctl` doing the work: translate missing invoice text, validate against the
schemas and the business rules, render any invoice with no PDF yet, then deploy. Pull
requests run validation alone — nothing on a branch translates, renders, commits or ships.
`pocket-cfo-ctl` comes from a GitHub Release rather than a source build, so CI needs no Go
toolchain. `cmd/pocket-cfo-ctl` has the subcommands; `pocket-cfo-data`'s
`.github/workflows/data-pipeline.yml` is a working copy.

**5. For local work**, run this repo's binary against your data instead of committing to
see a change. Point `DATA_DIR`, `BUILD_DIR` and `CONFIG_FILE` at your checkout, or run from
inside it so the defaults resolve there — `pocket-cfo-data`'s `run.sh` is exactly that, in
a script.

### What the app never does

It does not write to `DATA_DIR`. A deployment's data directory is a baked image layer or a
mount, so a write landing there would be lost on restart and diverge from the repo. The only
things it writes anywhere are the Toggl cache and the uploads inbox, both under `STATE_DIR` (the
image's `/var/data/pocketcfo`, meant to be a mounted volume) when that is set. Both are
disposable: nothing in either is a record, and `/info` can wipe each.
Everything confirmed on the uploads page is committed through the GitHub Contents API instead, and
the pipeline rebuilds. That is what makes the write path tolerable: it is
not trusted, it is audited, and every change is one you can read in `git log` and revert.

## Customizing the look

Three separate surfaces. None requires forking this repo — point the relevant environment
variable at your own directory and the defaults are ignored.

### 1. Web pages — `templates/`, overridden by `TEMPLATES_DIR`

| File | Page | Handler |
|---|---|---|
| `templates/index.html` | invoice list at `/invoicing` | `handleIndex`, `cmd/pocketcfo/main.go` |
| `templates/info.html` | diagnostics at `/info` | `handleInfo`, `cmd/pocketcfo/info.go` |
| `templates/client.html` | client portal at `/invoicing/client/{token}` | `handleClientPortal`, `cmd/pocketcfo/client.go` |

Go `html/template` files. The data each receives is the struct its handler passes — read
the handler rather than guessing, and note the field set *is* the contract: a template
reaching for a field the handler does not set fails at render.

All pages share one header, defined once in `internal/webui` and parsed into each template
ahead of the file itself, so a template can use it without redefining it. Change that and
the nav changes on every page at once.

### 2. Finance pages — `internal/finance/tracker/render.go`

The dashboard and the spending page are the exception: their templates are Go string
constants in that file rather than files under `templates/`. They are the only pages that
render bank-statement descriptions, and keeping them in the package is what stops that data
reaching any other template. Changing them means editing that file and rebuilding.

If what you want is different *figures* rather than a different layout, you want
`config.json` and `data/budget.json` instead.

### 3. The invoice PDF — `templates/invoice.html.tmpl`

One template renders every invoice in every language, turned into a PDF by
`internal/render`. Two things are deliberately *not* in it:

- **Language strings** live in `internal/render/labels.go`, one struct per language, so
  adding a language is adding an entry rather than copying the template.
- **Tax and legal notes** are chosen at render time by `internal/tax` from the issuer's and
  recipient's countries, against the catalog in `catalog/notes.json`. That resolver, not
  the template, decides what an invoice says about VAT — see ARCHITECTURE.md §4.

The web stylesheet is `static/app.css`, overridden by `STATIC_DIR`: one file for every
page, by design. The invoice PDF carries its own styles inline instead, because it is
rendered by an external service that cannot fetch your stylesheet.

## Configuration

Secrets and deployment-specific paths come from the environment. Copy `.envrc.example` to
`.envrc` — gitignored — and fill it in; direnv loads it on `cd`, or source it yourself.

| Variable | Used by | |
|---|---|---|
| `ENV` | `cmd/pocketcfo` | `prod` enforces login; `development` skips auth, so local dev needs none of the OAuth vars. Those are the only two values — anything else, unset included, refuses to boot rather than guessing |
| `DATA_UPDATED_AT` | `cmd/pocketcfo` | optional — when the mounted data checkout was last updated, `YYYY-MM-DD`. Shown under the title; unset shows nothing |
| `DATA_COMMIT` | `cmd/pocketcfo` | optional — that checkout's git commit, shortened to 7 characters for display. Set both from your data repo's deploy, since the data is bind-mounted and only you know which commit it is |
| `CHROMIUM_BIN` | `pocket-cfo-ctl render` only | optional — path to the chrome-family binary that renders the invoice PDFs. Unset, the PATH is searched for `chromium`, `chromium-browser`, `google-chrome`, `google-chrome-stable`. Rendering is local: invoice data never leaves the machine |
| `AGENT_API_TOKEN` | `cmd/pocketcfo` | optional — bearer token for the agent API. Unset means `/api/` and `/mcp` are never registered, so they do not exist rather than returning 401 |
| `GITHUB_DATA_TOKEN` | `cmd/pocketcfo` | optional — fine-grained PAT on the data repo only: `contents: read` for reading the committed months at once, `contents: read and write` once anything commits from the app (timesheet drafts, the draft edit page, statement import). The same token is also this repository's Actions secret `POCKET_CFO_DATA_DISPATCH_TOKEN`, with which `release.yml` tells the data repo about a release: one token, so renew it in both places together |
| `GITHUB_OAUTH_CLIENT_ID` / `_SECRET` | `cmd/pocketcfo`, prod | the GitHub OAuth App; its callback is `PUBLIC_BASE_URL` + `/auth/callback` |
| `SESSION_SECRET` | `cmd/pocketcfo`, prod | any random string; encrypts the session cookie |
| `PUBLIC_BASE_URL` | `cmd/pocketcfo`, prod | the deployed URL |
| `GITHUB_REPO` | `cmd/pocketcfo`, prod | `owner/repo` whose collaborators get full access |
| `OTP_LINK_SECRET` | `cmd/pocketcfo`, prod | any random string; signs the email login link |
| `AWS_REGION` / `SES_FROM_EMAIL` | `cmd/pocketcfo`, prod | SES sends the login link; unset logs it instead, for local testing |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | `cmd/pocketcfo`, prod | read by the AWS SDK's own credential chain; needs `ses:SendEmail` and `ses:SendRawEmail`, and `s3:GetObject` on the inbound bucket when mail intake is on |
| `INVOICE_FROM_EMAIL` | `cmd/pocketcfo`, optional | the address an issued invoice is mailed from, also its Bcc and Reply-To (ARCHITECTURE §3.2). Must be a verified SES identity. Unset, there is no "send…" link |
| `INBOUND_SNS_TOPIC_ARN` | `cmd/pocketcfo`, optional | turns on timesheets by mail (ARCHITECTURE §12.2): the SNS topic SES receiving publishes to. Unset, `POST /inbound/ses` does not exist. Its region is also where the mail is fetched from S3. `scripts/setup-inbound-mail.sh` walks through the AWS, DNS and Gmail setup |
| `INBOUND_SENDERS` | `cmd/pocketcfo`, with the above | comma-separated envelope senders whose mail is read; everything else is dropped |
| `INBOUND_NOTIFY_EMAIL` | `cmd/pocketcfo`, optional | who is told when a mailed timesheet could not be drafted, and who gets each new or changed draft PDF once it is live, and the final PDF of each issued invoice once it is ready to send (needs `SES_FROM_EMAIL` and `STATE_DIR`); defaults to the first of `INBOUND_SENDERS` |
| `TOGGL_MODE` | `cmd/pocketcfo`, optional | `track`, `toggl2` or `both` — which Toggl API feeds the tracked hours. Unset keeps today's behaviour: Toggl Track when its credentials are present (even if the 2.0 ones are too), Toggl 2.0 when only those are. `both` adds the two APIs' hours together, for a migration to Toggl 2.0 without live sync |
| `TOGGL_API_TOKEN` / `TOGGL_WORKSPACE_ID` | `cmd/pocketcfo`, optional | Toggl Track. With no Toggl credentials at all the tracked-hours layer is disabled; predictions still run off the hourly rate |
| `TOGGL2_API_KEY` / `TOGGL2_ORGANIZATION_ID` / `TOGGL2_WORKSPACE_ID` | `cmd/pocketcfo`, optional | Toggl 2.0 (focus.toggl.com): a `toggl_sk_…` key from its settings page, plus an organization id and a workspace id the API cannot list. Set the key first: `/info` then shows the workspace the key sees and, where Toggl allows it, the organization — otherwise both sit in the focus.toggl.com address. Nothing changes on the dashboard until all three are set and `TOGGL_MODE` says so. The key **expires** after the period chosen when it was generated (30 or 90 days, …); once Toggl rejects it, the finance page and `/info` say so until a new one is set |
| `TOGGL2_API_KEY_EXPIRES_AT` | `cmd/pocketcfo`, optional | `YYYY-MM-DD` the 2.0 key expires; the pages warn during its last seven days and after |
| `TOGGL_REFRESH_INTERVAL` | `cmd/pocketcfo`, optional | default `15m`; a Go duration. How often the current month's tracked hours (and last month's, through the 7th) are refreshed in the background — one request or two per refresh, not the whole year. Older months are refetched every 42 hours or on Reload. Toggl counts requests per hour (30 on its Free plan, 240 Starter, 600 Premium) and the client stops at that limit by itself, so the default fits every plan |
| `STATE_DIR` | `cmd/pocketcfo`, optional | one writable directory for everything the app keeps between restarts: `<STATE_DIR>/cache` holds the Toggl cache, `<STATE_DIR>/uploads` the uploaded statements. The image sets it to `/var/data/pocketcfo`, so on Fly you mount a volume there (`[mounts] source = "pocketcfo_data", destination = "/var/data/pocketcfo"`) and set nothing else. Unset, as in a local run, the cache lives in process memory and uploads land in a temporary directory |
| `TOGGL_CACHE_DIR` | `cmd/pocketcfo`, optional | overrides where the Toggl cache goes — one small JSON file per backend. With a directory, a restart or a Fly machine waking from auto-stop serves the last hours at once and asks Toggl only for what is due; without one, every start pulls the year again. Derived, disposable data, nothing from your data repo; `/info` has a **Reset Toggl cache** button that wipes it, and deleting the files over `fly ssh console` does the same. The directory carries a `VERSION` marker: a release that changes the cache format deletes the old cache files there on its first start and begins afresh |
| `PORT` | `cmd/pocketcfo`, optional | default `8080` |
| `CLIENT_LINK_SECRET` | `cmd/pocketcfo`, prod | any random string; signs the stateless client-portal links |
| `GITHUB_API_URL` | `cmd/pocketcfo`, optional | default `https://api.github.com`; points the Contents client at a stub while verifying the write path |
| `OPENAI_API_KEY` | `cmd/pocketcfo`, optional | the uploads parser talks to an OpenAI-compatible chat completions endpoint with this key to turn uploaded statements into transactions. Unset means uploaded files stay in the inbox un-parsed |
| `OPENAI_MODEL` | `cmd/pocketcfo`, optional | passed through verbatim — an OpenAI model, a Requesty policy such as `claude-sonnet-5-5`, an OpenRouter reference such as `anthropic/claude-sonnet-4.5`, or an OpenRouter preset such as `@preset/pocket-cfo`. Unset, the parser uses `gpt-5` (`openai/gpt-5` when `OPENAI_BASE_URL` is OpenRouter) and the log says so |
| `OPENAI_BASE_URL` | `cmd/pocketcfo`, optional | default `https://api.openai.com/v1`; `https://router.eu.requesty.ai/v1` for Requesty's EU router (Frankfurt; the production setting — EU-only serving region, approved models and zero data retention are account settings there, not request fields), `https://openrouter.ai/api/v1` for OpenRouter, or any other endpoint speaking the same protocol |
| `OPENAI_EXTRA_BODY` | `cmd/pocketcfo`, optional | a JSON object merged into every request, for fields the provider understands and the app does not — `{"provider":{"zdr":true}}` asks OpenRouter for zero-data-retention routing; Requesty needs nothing here. The app always sends `store: false`; retention beyond that is a contract with the provider, not something a request can enforce |
| `UPLOADS_DIR` | `cmd/pocketcfo`, optional | where uploaded statements are kept, one directory per upload with the original and its metadata. Defaults to `<STATE_DIR>/uploads`; with neither set, uploads land in a temporary directory that a restart wipes, and the log warns at start |
| `DEEPL_API_KEY` | `pocket-cfo-ctl translate` | fills missing Bulgarian text on drafts |
| `DATA_DIR` | both binaries, optional | default `data` |
| `BUILD_DIR` | both binaries, optional | default `build` — rendered PDFs, kept apart from hand-edited data |
| `CONFIG_FILE` | `cmd/pocketcfo`, optional | default `config.json` |
| `TEMPLATES_DIR` / `STATIC_DIR` | `cmd/pocketcfo`; `TEMPLATES_DIR` also for `render` | default `templates` / `static` |
| `CATALOG_DIR` | both binaries, optional | the note catalog the invoice validators check mandatory wording against. Defaults to `catalog` in the web app and to `catalog` beside `DATA_DIR` in `pocket-cfo-ctl` |

### `config.json`

Non-secret, and it lives in *your* data repo. Beyond the scalars — `hourlyRateCents`,
`currency`, `hoursPerDay`, `annualVacationDays`, and the project filters `togglProjectIds`
(Toggl Track) and `toggl2ProjectIds` (Toggl 2.0, which renumbers projects on import; an
empty list counts every billable project) — four settings are lists of dated entries,
because what they describe changes on a date and last year's figures have to stay
reproducible. Each entry states only what changed; anything it omits carries forward.

| Block | Decides |
|---|---|
| `legislation` | every government-set figure: both parties' contribution schedules as marginal bands, the income tax bands, the minimum wage — in the same band shape |
| `salary` | what a month pays: a full salary, only the statutory minimum, a `fixed` gross `amount`, or none at all |
| `startMonth` | the first month budgeting covers; earlier months are not offered at all |

`mode: "fixed"` takes an `amount` — a gross monthly figure — and is the one setting paid
whether or not the month can afford it. It is still refused below the minimum wage in
force.

A month's company income is the invoices that fell due the month before; what a full
salary can afford is that income minus the month's company expenses, and a full salary
takes it all. Nothing carries between months — a reserve, when wanted, is an ordinary
company expense category in `budget.json`.

Bands are marginal, so a contribution ceiling is an ordinary band with a rate of `0` rather
than a concept of its own. There are no built-in defaults: a figure no entry states is
zero, and the page says so rather than inventing a plausible rate. A malformed entry stops
the app from starting — these are legal obligations, and a typo that silently disables one
is the failure the setting exists to prevent.

`internal/finance/config`'s `FileConfig` is the reference for every field, and `/info`
renders the parsed result back so it can be compared against the file by eye: the scalars
in its configuration table, the four dated blocks as a timeline — one card per month
anything changes, saying what is in force from then, with the rules that entry changed in
bold and the ones carried forward from an earlier entry muted.

## Building and running

**Run `make generate` first in a fresh clone.** The Go types generated from the schemas are
build output, not source, so nothing compiles until they exist.

```
make generate   # regenerate schema-derived Go types (do this first)
make build      # go build ./...
make test       # go test ./...
make vet        # go vet ./...
make fmt        # gofmt -l -w .

go run ./cmd/pocketcfo                                # the web app
go run ./cmd/pocket-cfo-ctl render                    # render every invoice
go run ./cmd/pocket-cfo-ctl render INV-0000000001     # render one
go run ./cmd/pocket-cfo-ctl render --dry-run          # show what would render
go run ./cmd/pocket-cfo-ctl actuals validate          # check the recorded months
air                                                   # hot reload
```

Prebuilt binaries for Linux, macOS and Windows are attached to every
[release](https://github.com/titaniumcoder/pocket-cfo/releases), and the image is
`ghcr.io/titaniumcoder/pocket-cfo`. A release candidate (`v2.0.0-rc.1`) is published the
same way but marked pre-release, and its image moves `:next` rather than `:latest` — so a
test deployment can pin `:next` while a production `FROM` line on a stable tag is never
offered a candidate: this repo does not notify the data repo for one, and Dependabot does
not propose a pre-release tag to a project running a stable one.

## Further reading

- [`ARCHITECTURE.md`](ARCHITECTURE.md) — the design: data model, tax regimes, rendering,
  the finance tracker, the agent API, the uploads flow.
- [`docs/AGENT-API.md`](docs/AGENT-API.md) — the contract an AI client works to.
- [`AGENTS.md`](AGENTS.md) — conventions, and how releases are cut.

## License

[MIT](LICENSE).
