# PocketCFO v1 — feature specification (as built)

This is the complete record of what PocketCFO v1 does, written from the code at
**v7.3.0** (December 2026), the last feature release. It exists so that v2 can be
built from this document alone, without reading the v1 code.

How to read it:

- It describes **behaviour as built**, not the original design. Where
  `ARCHITECTURE.md`, `README.md` or `docs/AGENT-API.md` disagree with the code, this
  document follows the code. §21 lists those disagreements.
- **Quirk** marks behaviour that is probably accidental. Each one is a decision v2 has
  to take on purpose. §20 collects them.
- **Unverified** marks something read from the code but not confirmed by running it.
- All sample values are from the fabricated sample data; no real business data is in
  here.

## Contents

1. Product overview
2. System shape
3. Roles, login and sessions
4. Invoicing data model
5. Money computation
6. Tax regimes and the note catalog
7. Validation rules
8. Invoice PDF rendering
9. Translation
10. The CLI, `pocket-cfo-ctl`
11. Invoicing in the web app
12. Timesheets by mail, and the owner's notification mails
13. Statement uploads
14. Finance tracker
15. The `/info` page
16. Agent API (REST and MCP)
17. Web app: routes, cookies, headers, state, configuration
18. Build, release and deploy pipelines
19. Deliberately not built
20. Quirks and latent bugs to decide on in v2
21. Where the v1 docs are stale
22. Measured timings

---

## 1. Product overview

PocketCFO is a one-person company's finance tracker and invoicing tool, in one Go
binary. It was built for a Bulgarian company (EOOD) that invoices business clients in
the EU and outside it, with the owner as its only employee.

It has four parts:

| Part | What it does |
|---|---|
| **Invoicing** | One JSON file per invoice in a git repo. A pipeline renders the PDFs. The web app lists invoices, edits drafts, issues them, mails them to the client, and gives each client a portal. |
| **Finance tracker** | Predicts company income from invoices and tracked hours (Toggl), runs it through a payroll cascade to net personal income, sets it against a planned budget, and shows what the bank statements say was actually spent. |
| **Intake** | A client's timesheet arrives by mail and becomes a draft invoice. Bank statements are uploaded, parsed by a language model, reviewed and committed as actuals. |
| **Agent API** | A read-only REST and MCP surface over the budget, actuals, accounts and invoices, for an AI assistant. |

### Principles that shaped everything

1. **The data lives in git, not in a database.** Every data change is a commit in a
   private data repo. The audit trail is `git log`.
2. **One JSON file per invoice.** An issued invoice is never edited again.
3. **Nothing calculable is stored.** No line amounts, subtotals, VAT or totals in the
   JSON; they are computed every time.
4. **Money is integer minor units** on the invoicing side (`1020000` = 10 200,00 €).
   Quirk: the finance files (`budget.json`, `accounts.json`, actuals) use decimal
   numbers in major units instead.
5. **Legal text is accountant-authored**, kept in a note catalog, and never
   machine-translated.
6. **Derived state is computed at request time**: paid, overdue, outstanding.
7. **Nothing reaches a client without a person's click.** The app drafts; the owner
   issues and sends.
8. **A language model never decides money.** It may propose descriptions, hours and a
   title. Rates, prices, dates, client, tax and totals are set by code.
9. **Volume is tiny** (about 30 invoices a year, one writer), so there is no locking,
   no sequence allocator and no transactions beyond git's own.

---

## 2. System shape

### Two repositories

| Repo | Visibility | Holds |
|---|---|---|
| Code repo (`pocket-cfo`) | public, MIT | both binaries, templates, schemas, fabricated sample data, the note catalog sample |
| Data repo (`pocket-cfo-data`) | private | the business's `data/`, rendered `build/`, `config.json`, `catalog/`, a Dockerfile that starts `FROM` the published image, the pipeline, `fly.toml` |

The data repo's layout:

```
data/
  issuer.json
  recipients/NNNN.json
  invoices/INV-0000000001.json
  paid-invoices.json
  usable-invoices.json
  users.json
  budget.json
  accounts.json
  actuals/YYYY-MM.json
catalog/notes.json
build/
  INV-….pdf   INV-…-DRAFT.pdf   INV-…-paid.pdf
  render-manifest.json
config.json
Dockerfile   fly.toml   run.sh
```

### Two binaries

- **`pocketcfo`**: the web server. Reads `data/` and `build/` from local disk (baked
  into the image). Never writes to them.
- **`pocket-cfo-ctl`**: the CLI. Validates, translates, renders, and scaffolds drafts.
  The data repo's pipeline is this CLI, run in order.

Both ship in one Docker image (`ghcr.io/…/pocket-cfo`) and as release archives for
linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and windows/amd64. The image
carries no browser, so `render` cannot run inside it.

### How a change travels

1. Something commits to the data repo's `main`: a hand edit, or the web app through the
   GitHub Contents API.
2. The data pipeline runs: translate, validate, prune, render, commit `build/`, deploy,
   wake the app (§18).
3. The deployed app now reads the new data from its image.

The app's list pages therefore **lag** behind the repo by one pipeline run (about a
minute and a half, §22). Pages that edit read the repo live instead (§11).

### Deployment (as run in production)

- Fly.io, one machine (256 MB, 1 CPU), one 1 GB volume mounted at
  `/var/data/pocketcfo`, HTTPS forced.
- The machine auto-stops when idle and auto-starts on a request. Nothing runs on a
  clock; an arriving request or mail is the trigger.
- One volume means one machine. There is no multi-instance support.

### External services

| Service | Used for |
|---|---|
| GitHub OAuth + REST | owner login; reading and committing data files (Contents API); counting undeployed commits (compare API) |
| Amazon SES (sending) | login links, invoice mails, owner notifications |
| Amazon SES receiving + S3 + SNS | timesheets by mail |
| OpenAI-compatible chat completions endpoint | reading statements and timesheets, fitting invoice lines, draft instructions |
| DeepL | Bulgarian text on drafts (CLI only) |
| Toggl Track and Toggl 2.0 ("Focus") | tracked billable hours |
| OpenHolidays API | public holidays |
| Headless Chrome/Chromium | PDF rendering (CLI only) |
| Google Fonts and jsDelivr (paged.js) | loaded by the invoice template at render time |

### What the app writes, and where

Nothing under `DATA_DIR` or `BUILD_DIR`. Everything it keeps is under `STATE_DIR` (the
volume) and is disposable:

| Path | Content |
|---|---|
| `cache/` | Toggl cache snapshots |
| `uploads/<id>/` | uploaded statements and their parse state |
| `sent/<number>.json` | record of each sent invoice mail |
| `previews.json` | which draft and final PDFs the owner was already mailed about |
| `logins.json` | last email login per user |

---

## 3. Roles, login and sessions

### Roles

| Role | How it is obtained | Can do |
|---|---|---|
| **Admin** | GitHub login, `admin` permission on the data repo | everything |
| **Push** ("authorized") | GitHub login, `push` permission | every page and part, `/info`, spending, Reload, portal links. Not uploads, draft editing, issuing, deleting, duplicating or sending |
| **Read-only with parts** | email login, listed in `data/users.json` | only the parts granted: `finance`, `accounting`, `invoicing` |
| **Client** | email login with a recipient's `email`, or a portal link | that client's portal only |
| **Bearer** | `Authorization: Bearer <AGENT_API_TOKEN>` | `/api` and `/mcp` only |

"Owner" in this document means admin or push. There is no public page: everything
except `/static/*`, `/robots.txt` and the login pages needs one of the above.

Unverified: the GitHub check compares the API's `permission` field to `push` and
`admin`. GitHub may return `write` rather than `push` there, in which case only admins
can log in. Tests stub `push`. v2 should decide "admin only" or "write and admin"
explicitly.

### What each part sees

| Part | Sees |
|---|---|
| `finance` | the finance pages whole, but no spending page and no bank-statement detail |
| `accounting` | the finance pages in **business view**: income, the company ledger, the salary cascade. No private ledger, no mistimed notes, no Summary balance |
| `invoicing` | the `/invoicing` page and invoice PDFs (drafts included) |

An accountant is typically `["accounting", "invoicing"]`.

### GitHub login

- `GET /auth/login` sets a 10-minute state cookie and redirects to GitHub with scopes
  `read:user repo`.
- `GET /auth/callback` exchanges the code, reads the user, then asks GitHub for the
  user's permission on `GITHUB_REPO`. Without `push` or `admin`: 403.
- The GitHub token is not kept.
- The session lasts **30 days** and the permission is not re-checked in that time. A
  revoked collaborator keeps access for up to 30 days. This was an accepted trade-off.

### Email login

- `GET /auth/email` shows a one-field form. The login page links to it only when
  `users.json` has at least one user.
- `POST /auth/email` always answers with the same "check your inbox" page, whether or
  not the address is known, so the form cannot be used to find valid addresses.
- A link is mailed when the address is in `users.json` **or** is some recipient's
  `email`.
- The link carries a signed token (HMAC-SHA256 with `OTP_LINK_SECRET`) holding the
  address and an expiry **15 minutes** out. It is not single-use; it works until it
  expires.
- Rate limits, in memory: one per address per 60 s, 10 per hour per client IP, 60 per
  hour overall. Quirk: the IP is the socket's, so behind a proxy it is the proxy's.
- The callback sets a **7-day** read-only session with the user's parts.
- A recipient's address lands on `/invoicing/client`; everyone else lands where they
  were headed.
- Mail subject: `Your Pocket CFO login link`.

### Session

- One encrypted cookie (AES-256-GCM, key derived from `SESSION_SECRET`), HttpOnly,
  SameSite=Lax, Secure on https. No server-side session store.
- Content: login, permission, parts, expiry.
- A read-only session is re-checked against `users.json` on every request: its parts
  are replaced by the current ones, and it is rejected once the address is neither
  listed nor a recipient's.
- **Return-to**: an unauthenticated GET that hits a gate remembers its URL in a
  15-minute cookie and returns there after login. Only same-site paths outside
  `/auth/` are accepted.
- **Logout**: `GET` or `POST /auth/logout` clears the cookie.
- **CSRF**: SameSite=Lax only. An Origin/Sec-Fetch-Site guard was tried and reverted
  because it refused legitimate clicks behind the proxy.

### Development mode

`ENV=development` disables login: every request is an admin called `local-dev`. `ENV`
must be exactly `prod` or `development`; anything else refuses to start.

### Login record

`STATE_DIR/logins.json` keeps, per `users.json` user, the last email login and a
count. `/info` shows it with "active" or "session expired". GitHub logins and client
logins are not recorded. There is no other audit log of logins.

---

## 4. Invoicing data model

Every file is JSON, checked against a JSON Schema (draft 2020-12) with
`additionalProperties: false`, so a typo'd key is an error.

### 4.1 Issuer — `data/issuer.json`

| Field | Type | Required |
|---|---|---|
| `legal_name` | string | yes |
| `address` | address (below) | yes |
| `tax_id` | string | yes |
| `vat_id` | string | yes |
| `bank` | `{name, iban, bic, intermediary_bic?}` | yes |
| `default_currency` | `^[A-Z]{3}$` | yes |
| `logo` | path to an SVG inside the static directory | no |
| `mail_signature` | `{name, title?, website?, phone?, email?}` | no |

**address**: `line1`, `postal_code`, `city`, `country_code` (`^[A-Z]{2}$`) required;
`line2` optional.

### 4.2 Recipient (client) — `data/recipients/NNNN.json`

| Field | Type | Required | Meaning |
|---|---|---|---|
| `number` | integer ≥ 1 | yes | the client's id |
| `legal_name` | string | yes | |
| `address` | address | yes | |
| `language` | `de` \| `en` \| `fr` \| `bg` | yes | default invoice language |
| `payment_terms_days` | integer ≥ 0 | yes | due date = issue date + this |
| `email` | string | yes | contact address **and portal login**; unique across clients |
| `billing_email` | string | no | where invoices are mailed; falls back to `email`; may be shared; never a login |
| `tax_id`, `vat_id` | string | no | |
| `access_passkey` | string | no | enables the client's portal link (§11.7) |
| `tracking_client_id` | integer | no | the Toggl client this recipient is (§14) |
| `invoice_mail` | object | no | the mail an issued invoice goes out with (below) |
| `is_business` | const `true` | no | deprecated; every client is a business |

**`invoice_mail`**: `{subject, body, cc?: [emails], attach_timesheet?: bool}`.
Subject and body may use a fixed set of placeholders (§11.6). Clients often run
automations on the subject, so it is filled in by code and never by a model.

### 4.3 Invoice — `data/invoices/INV-0000000002.json`

| Field | Type | Required | Notes |
|---|---|---|---|
| `schema_version` | const `1` | yes | |
| `number` | `^INV-\d{10}$` | yes | equals the file name |
| `status` | `draft` \| `issued` | yes | the only field the build cares about |
| `type` | const `invoice` | yes | the only type |
| `title` | string | yes | shown in lists and mails, **not printed on the PDF** |
| `issue_date`, `due_date` | `YYYY-MM-DD` | yes | |
| `tracking_until` | date | no | the last worked day this invoice covers (§14.5) |
| `currency` | `^[A-Z]{3}$` | yes | |
| `language` | `de` \| `en` \| `fr` \| `bg` | yes | |
| `issuer` | snapshot of the issuer | yes | without `mail_signature` |
| `recipient` | snapshot of the recipient | yes | number, name, address, language, terms, email, ids, `billing_email` |
| `lines` | 1…10000 lines | yes | |
| `discounts` | 0…10000 discounts | no | |
| `tax` | `{regime, citations[], note}` | yes | `note` is a localized string and may be `{}` |
| `doubts` | array of strings | no | open questions; only a draft may have them |
| `timesheet` | `{bucket, key, name, kept_until}` | no | where the mailed sheet is kept (§12) |

**Snapshots.** The issuer, the recipient and the tax note are copied into the invoice,
not referenced. Editing a client's address or rewording a catalog note must not change
a document already sent. `recipient.number` is kept so a duplicate can refresh the
snapshot.

**Localized string**: an object with optional `de`, `en`, `fr`, `bg`, each non-empty.

**Line.** Two kinds:

| | Item line (`type` absent or `item`) | Text line (`type: "text"`) |
|---|---|---|
| `description` | localized string, required | localized string, required |
| `quantity` | integer 1…100 000 000 in **hundredths** (`13600` = 136). Absent means 1 | must not be set |
| `unit` | free string (`hrs`, `pcs`, …) | must not be set |
| `unit_price` | integer minor units, required | must not be set |
| `vat_rate` | integer 0…100, whole percent, required | must not be set |

A text line is prose across the full table width: an explanation, or a headline for
the positions below. It keeps its place in the order and contributes nothing to any
total.

**Description formatting.** A deliberately tiny subset, not markdown: a newline is a
line break, `**bold**`, `*italic*`, and consecutive lines starting with `- ` are a
bullet list. Text is HTML-escaped before the formatting pass, so nothing else can be
produced.

**Discount**: `{label: localized string, percent}` or `{label, amount}`, exactly one.
`percent` is an integer in hundredths of a percent (`200` = 2 %). `amount` is minor
units.

**Status lifecycle.** `draft` → `issued`, one way. A draft can be edited any number of
times and deleted (only while it is the latest number). An issued invoice is
write-once: never edited, never deleted. The number stays consumed forever.

**Numbering.** `INV-` plus ten digits, gapless from `INV-0000000001`, drafts included.
The next number is the highest existing one plus 1. There is no sequence file.

### 4.4 Payment — `data/paid-invoices.json`

```json
{ "paid": [ { "invoice": "INV-0000000002", "date": "2026-01-28", "note": "optional" } ] }
```

- One date per invoice. No amount, no method, no partial payments.
- An invoice not listed is unpaid. A missing file means nothing is paid.
- It lives outside the invoice because the invoice is write-once and payment is not.
- Recording a payment is a hand edit in the data repo. The app has no "mark paid"
  button.

### 4.5 When an invoice counts as income — `data/usable-invoices.json`

```json
{ "overrides": [ { "invoice": "INV-0000000002", "month": "2026-02" } ] }
```

By default an invoice funds **the month after the one it fell due in**. This file
overrides that per invoice (an early payer, a December invoice booked in January). An
override may not be earlier than the invoice's due month. The file is usually empty.

### 4.6 Users — `data/users.json`

```json
{ "users": [ { "email": "accountant@example.com", "parts": ["accounting", "invoicing"] } ] }
```

`parts` is a non-empty, unique list of `finance`, `invoicing`, `accounting`. Emails
match after trimming and lower-casing.

### 4.7 Derived invoice states

| State | Rule |
|---|---|
| `draft` | status is draft |
| `paid` | issued and listed in `paid-invoices.json` |
| `overdue` | issued, not paid, due date before today |
| `issued` | issued, not paid, not overdue |

Outstanding = the sum of grand totals of issued, unpaid invoices.

---

## 5. Money computation

All integers in minor units; intermediate arithmetic in exact decimals; **round half
away from zero**, and only at the points named here.

```
line amount  = round(quantity/100 × unit_price)     quantity absent ⇒ 1
subtotal     = Σ line amounts                        text lines add nothing
net          = subtotal − Σ discounts
VAT          = per rate group: round(discounted base × rate / 100)
grand total  = net + Σ VAT
```

- **Discounts apply in array order, each against the running total.** Two stacked
  10 % discounts take 19 %, not 20 %. A percent discount deducts
  `round(running × percent / 10000)`.
- If discounts push the total below zero, the invoice is invalid.
- **VAT is computed per rate group, never per line**, because the law requires the
  base and the tax per rate. Lines are grouped by `vat_rate` in order of first
  appearance.
- **A discount is split across rate groups in proportion to their bases.** Each group
  but the last gets `round(total discount × base / subtotal)`; the last group takes
  the remainder.
- Pinned by tests: the two reference invoices total 4 600,00 € and 10 200,00 €.

---

## 6. Tax regimes and the note catalog

### Resolver

A pure function of the issuer's country, the recipient's country and the recipient's
VAT ID:

| Case | Regime | VAT |
|---|---|---|
| Recipient in the issuer's own country | `domestic_standard` | 20 % |
| Recipient in another EU country, with a VAT ID that starts with its country code (`EL` for Greece) | `eu_b2b_reverse_charge` | 0 % |
| Recipient outside the EU | `outside_eu_place_of_supply` | 0 % |

Refusals: a missing country; an issuer outside the EU; an EU recipient with no VAT ID
or a malformed one. The EU is the 27 member states. There is no VIES lookup, and no
private-customer case: the company invoices businesses only.

The regime's VAT rate is applied automatically only to a client's very first draft
(§12.3). Otherwise `vat_rate` is written per line and cross-checked by the validator.

### Note catalog — `catalog/notes.json`

Accountant-owned. Never "corrected" from reading the statute.

```json
{
  "version": 1,
  "regimes": {
    "eu_b2b_reverse_charge": {
      "citations": ["ЗДДС чл. 21 ал. 2", "ЗДДС чл. 86 ал. 3"],
      "text": { "de": "…", "bg": "…" },
      "mandatory_wording": ["обратно начисляване"],
      "vies_reportable": true,
      "reviewed_at": "2026-06-30"
    }
  }
}
```

- Only the two zero-rated regimes have an entry and print a note. A domestic invoice
  charges 20 % and carries an empty note; the validator refuses a domestic invoice
  with a note.
- A draft takes its `tax.regime`, `citations` and `note` from the catalog when it is
  created. After that the note is a snapshot.
- `mandatory_wording` phrases must appear in the printed note (§7).
- `vies_reportable` and `reviewed_at` are information for people; no code reads them.

---

## 7. Validation rules

`pocket-cfo-ctl validate` is the whole safety net for hand-edited data. It runs in the
data repo's pipeline on every push and pull request. It reports every problem it
finds, then exits 1.

Every file is optional; a missing one is not a problem.

### Per file

**Recipients**
- Schema.
- `email` not blank, and unique across recipients (case-insensitive), since it is a
  login.
- `billing_email`, if present, is a bare address. It may be shared.
- `invoice_mail`: only known placeholders, a single-line subject, each `cc` a bare
  address.

**Issuer**: schema.

**Catalog**: schema; every entry has `de` and `bg` text; no blank mandatory wording.

**Each invoice**
1. Schema.
2. File name equals `number`.
3. An issued invoice carries no `doubts`.
4. `due_date ≥ issue_date`.
5. The totals compute: each discount has exactly one of percent or amount, and the
   running total never goes below zero.
6. Text is complete: every line description, discount label and non-empty tax note has
   the invoice's own language **and** Bulgarian (Bulgarian alone for a `bg` invoice).
7. The regime is cross-checked: the resolver, run over the invoice's own snapshots,
   must give the stored `tax.regime`. In a zero-rated regime no item line may carry
   VAT. (A domestic invoice may zero-rate a line.)
8. The note: a regime that prints none must have none; otherwise the catalog must have
   the regime, and each `mandatory_wording` phrase must appear in the printed note
   (case-insensitive).

**The invoice set**
- No two files with the same number.
- Numbers gapless from `INV-0000000001`, drafts included.
- Every invoice's recipient number has a valid recipient file.

**paid-invoices.json**: schema; no invoice twice; each exists; none is a draft.

**usable-invoices.json**: schema; no invoice twice; each exists and is not a draft;
the month is not before the invoice's due month.

**users.json**: schema.

**budget.json, accounts.json, actuals**: see §14.2.

### "Before translation" variant

The web app commits drafts whose reworded lines have no Bulgarian text yet. It checks
them with the same rules, except rule 6 asks only for the invoice's own language. The
pipeline translates and then runs the full check.

### Deliberately not checked

- Whether an issued invoice's content changed (git history is the record).
- The recipient snapshot against the current recipient file (drifting is the point).
- VAT IDs against VIES.
- Currency against the issuer's default.
- That numbers follow issue-date order.

---

## 8. Invoice PDF rendering

### Three artifacts per invoice

| File | Rendered when | Overwritten? |
|---|---|---|
| `INV-…-DRAFT.pdf` | status is draft | on every pipeline run |
| `INV-….pdf` | status is issued and the file is missing | **never** (except `--force` on one invoice, CLI only) |
| `INV-…-paid.pdf` | issued and listed as paid; when missing, or when the invoice JSON or `paid-invoices.json` has a newer git commit time | yes |

- When a draft becomes issued, the next render deletes its `-DRAFT.pdf`.
- To force a re-render of an issued PDF: delete the file and push. Absence is the
  instruction.
- "Newer" is the per-file git commit timestamp, with file mtime for uncommitted
  changes. A shallow clone is refused loudly, since every file would have the same
  timestamp.
- One failing invoice does not stop the others; the run fails at the end with a count.

### Manifest and the "up to date" badge

`build/render-manifest.json` maps each PDF file name to a hash:

- a **draft** is pinned to the hash of its rendered HTML;
- an **issued** or paid PDF is pinned to the hash of the PDF's own bytes.

The web app judges a PDF "current" from it:

- a draft is current when re-rendering its HTML now gives the pinned hash, so any
  change the PDF would show makes it stale until the pipeline has run;
- an issued PDF is current when the file on disk still has the pinned hash. A template
  change therefore never makes an issued invoice stale.

"Current" gates three things: the staleness badge, the Send link (§11.6), and the
owner's preview mails (§12.5).

### What the PDF contains

A4, PT Sans, one layout for every language.

- **Header**: logo; issuer name, address, tax id and VAT id; on the right the document
  title ("INVOICE") and the invoice number, with a "paid" badge on the paid copy.
- **Parties**: "Bill to" with the recipient's name, address, country name and VAT id;
  a box with invoice date, due date, currency and **amount due** (0 on the paid copy).
- **Lines table**: Description | Qty | Unit price | VAT (only when some rate is not
  zero) | Amount. A row never splits across pages.
- **Text lines** span the full width between table parts.
- **Totals**: subtotal; one row per discount; net (only with discounts); one VAT row
  per non-zero rate; grand total in bold.
- **Tax note** card, when the note is not empty.
- **Payment** card: account holder, bank, IBAN, BIC, intermediary BIC if any, and the
  payment reference (the invoice number).
- **Pages 2 and later**: a running header with a small logo, the issuer name, the
  document title and number, and the column headings while the table continues.
- **Draft watermark**: `ENTWURF · ЧЕРНОВА · DRAFT`, diagonal, on every page.
- **Paid stamp**: `BEZAHLT · ПЛАТЕНО · PAID` with the payment date.
- No page numbers and no footer.

Not printed: the invoice `title`, the tax `citations`, the recipient's tax id and
emails.

### Languages

- Invoice languages: `de`, `en`, `fr`, `bg`.
- **Bulgarian is always the second language.** On a de/en/fr invoice every label reads
  "primary / Bulgarian", and every description, discount label and note prints in both.
  A `bg` invoice is Bulgarian only.
- A short description (both texts together up to 60 characters, single line) prints
  the Bulgarian inline after the primary text; a longer one prints it in a smaller
  block below.
- The full label table per language is in Appendix A.

### Formats (the same for every language)

| Thing | Format |
|---|---|
| Money | `10 200,00 €`: non-breaking space for thousands, comma decimal, symbol last |
| Dates | `dd.mm.yyyy` |
| Quantity, discount percent | comma decimal, trailing zeros trimmed (`136,5`) |
| VAT rate | whole number and `%` |

Quirk: the `€` symbol is hard-coded even though `currency` is free. Country names are
English only. The stamps are the same three-language text on every invoice.

### How a PDF is made

1. The invoice is rendered to one HTML page by a template.
2. Headless Chrome opens it. A polyfill (paged.js, pinned by version and integrity
   hash) lays out pages, the running header and the stamps.
3. The renderer waits until the page count has stopped changing, then prints with the
   page's own CSS page size and backgrounds.
4. If the polyfill cannot be loaded, it prints the plain page after 5 s: margins and
   repeated column headings still work, the running header is dropped.
5. Limits: 60 s per render, up to 3 attempts.

Invoice data never leaves the machine on its way to PDF. Rendering needs network
access only for the font and the polyfill.

---

## 9. Translation

`pocket-cfo-ctl translate` fills missing **Bulgarian** text on **drafts**, through
DeepL:

- It translates line descriptions (text lines too) and discount labels whose `bg` is
  missing, from the invoice's language.
- It never touches the tax note, the title, units, an issued invoice, or text that
  already has a `bg`.
- A file is rewritten only when every string in it translated.
- It runs as the first stage of the data pipeline and its result is committed to
  `main` by the pipeline.

Editing a line's text in the web app drops that line's other translations, so the next
pipeline run translates it again.

---

## 10. The CLI, `pocket-cfo-ctl`

`DATA_DIR` (default `data`), `BUILD_DIR` (default `build`) and `CATALOG_DIR` (default
`catalog` beside the data directory) say where things are.

| Command | What it does |
|---|---|
| `validate [dir]` | every rule in §7 and §14.2. Prints `pocket-cfo-ctl validate: OK`, or the problems and a count; exit 1 on any problem |
| `translate` | §9. Needs `DEEPL_API_KEY` |
| `render [--force] [--dry-run] [INV-… …]` | §8. All invoices, or the named ones. `--force` needs exactly one number. `--dry-run` says what would render and why |
| `prune [--dry-run]` | deletes each `-DRAFT.pdf` whose invoice JSON no longer exists, with its manifest entry |
| `new [--date YYYY-MM-DD] <recipient-number>` | writes the next draft for a client, continued from that client's latest invoice (below) |
| `delete <INV-…> [--dry-run]` | deletes a draft's JSON, its `-DRAFT.pdf` and manifest entry. Refuses an issued invoice |
| `mail <INV-…>` | prints the invoice mail as JSON (`invoice, to, cc, subject, body, html, pdf, attach_timesheet`). Sends nothing. Exit 3 while the PDF is not rendered yet, exit 1 for a draft or any other error |
| `actuals validate [dir] [--base-ref REF] [--allow-removals "reason"]` | checks every actuals month; with `--base-ref`, refuses a change that removes or alters recorded transactions unless a reason is given (flag, or an `Allow-Removals:` trailer on the last commit) |
| `actuals status [dir]` | per month: transaction count, categorised sum, ignored and untracked counts |
| `actuals categories [dir]` | the budget's categories with their ids |
| `budget ids [dir] [--dry-run]` | gives every budget category that lacks one a random UUID, changing nothing else in the file |
| `invoices extract-paid [dir]` | one-time migration from the old in-invoice `paid` field |

### `new`: continuing a client's last invoice

The same logic backs the web app's drafts (§11, §12).

- Source: that client's latest invoice by issue date, then number, drafts included.
- Carried over: title, lines (with rates, VAT rates and translations), discounts,
  currency, language.
- Fresh: the next number; status `draft`; issue date today (or `--date`); due date =
  issue date + the client's `payment_terms_days`; the issuer and recipient snapshots,
  re-read from their files; the tax block, re-resolved and re-taken from the catalog.
- Cleared: `tracking_until`, `doubts`, `timesheet`.
- Refused: an unknown client; a client with no invoice yet (its first is written by
  hand, or drafted from a timesheet, §12.3); a client no tax regime applies to; a
  regime the catalog lacks.

Invoice files are written with a fixed key order (`schema_version`, `number`, `status`,
`type`, `title`, the dates, `currency`, `language`, `issuer`, `recipient`, `lines`,
`discounts`, `tax`, then the rest), two-space indent and a trailing newline, so diffs
stay small.

---

## 11. Invoicing in the web app

### 11.1 Where each page reads from

| Page or action | Reads |
|---|---|
| `/invoicing` list, client portal, send page | the **deployed** data (the image's `data/` and `build/`) |
| draft page, save, ask, issue, delete, duplicate, client change | the **data repo itself**, live, through the GitHub Contents API |

Writes need `GITHUB_DATA_TOKEN`. Without it every write route answers 503 and the
draft page is read-only.

### 11.2 The `/invoicing` page

Open to the `invoicing` part and to owners.

**Year filter**: "All" plus one link per year that has an invoice, newest first.

**Clients table** — only clients with an invoice in the selected year:

| Column | Content |
|---|---|
| Name | legal name |
| Address | one line, with the country's name |
| Email | mailto link; a second "Billing: …" link when `billing_email` differs |
| Total | sum of issued invoices in the selected year |
| Outstanding | sum of **all** issued, unpaid invoices; red and bold when not zero |
| Portal | link to the client's portal, for owners, when the client has an `access_passkey` |

Quirk: Outstanding ignores the year filter and includes invoices not yet due.

**Invoices table**, newest issue date first:

- A state badge: `draft`, `issued`, `overdue` or `paid`. Draft rows are dimmed.
- `<number> — <title>`, linking to the PDF (the `-DRAFT.pdf` for a draft).
- A meta line: client, issue date, "due …", "tracks until …" (§14.5), "paid …"
  linking to the paid copy, and for an issued invoice a badge `up to date` or `stale`
  (§8).
- The total.

**Actions per row**:

| Action | Shown when |
|---|---|
| Duplicate | every row, for an admin with writes on |
| Edit | a draft, for an admin |
| Issue | a draft, for an admin with writes on |
| Delete | a draft that is the highest number, for an admin with writes on; otherwise a disabled icon explaining that numbers are gapless |
| Send | an issued invoice whose PDF is current, for an admin with `INVOICE_FROM_EMAIL` set |

**Notices above the list**:

- "The data repo has N commit(s) this list does not show yet; it catches up once the
  data pipeline has deployed." The app asks GitHub how far `main` is ahead of the
  deployed commit (`DATA_COMMIT`), caches the answer for 30 s, and gives up after 2 s.
- While that count is not zero, each draft row is checked against the repo. One that
  is already issued or deleted there shows that state and "not deployed yet", with no
  actions.
- One-time confirmations after issuing or deleting ("INV-… is issued in the data
  repo; …").

There are no charts and no statistics beyond the two sums per client.

### 11.3 The draft page — `/invoicing/drafts/{number}` (admin)

It opens any draft, hand-written ones included. An issued invoice is refused here.

Top to bottom:

1. The number, a `draft` badge, the client.
2. **Deploying lock.** While the data repo has undeployed commits, a notice appears
   and every input and button is disabled. The page checks itself every 15 s and
   reopens once the lock is gone. After any commit by the app the lock applies at
   once. Purpose: nobody edits a draft while the pipeline's translation commit is on
   its way.
3. **Client** dropdown and "Change client" (§11.4). Clients that cannot be invoiced
   are listed disabled, with the reason.
4. **Timesheet** line, when the draft came from a mailed sheet: a link to the sheet and
   "kept until …", or a note that it has expired (§12.6).
5. "Saved and committed." after a save.
6. **Doubts**: "Check these against the timesheet before you issue:", the list, and
   "Saving the draft marks them settled."
7. **The edit form**: title, issue date, due date; per billed line its description,
   quantity, unit and rate, with the computed amount. Text lines are shown read-only.
   Below: net, VAT (when not zero) and total.
8. **Ask box** (§11.5), when a model is configured.
9. Buttons: "Save — commit the draft", "Issue…", "Delete draft…", "Ask".

**Guards on every write**, in this order:

1. Admin.
2. Writes configured.
3. The invoice is still a draft in the repo.
4. No undeployed commits (otherwise nothing is saved, and the typed text is kept).
5. The page's version is still the repo's version. Every write carries the file's blob
   SHA and GitHub refuses a write against any other. On a mismatch nothing is saved
   and the page shows the current version: an edit made meanwhile is never
   overwritten.

**Every commit** is first checked against the invoice schema and the
"before translation" rules (§7). A result that fails is not committed.

**Save**

- Title not empty; dates valid; due date not before issue date.
- Per line: hours greater than 0, rate 0 or more. A comma decimal is accepted.
- A changed description keeps only the invoice-language text (the rest is
  re-translated by the pipeline).
- **Saving clears all doubts.**
- Commit message: `invoices: edit draft <number>`.

**Issue**

- A confirmation step shows the client, total and the two dates. Dates are changed in
  the form first, never silently.
- Refused while doubts are open.
- A still-open draft with an earlier number is named as a warning; it does not block.
- Sets `status` to `issued`. Commit message: `invoices: issue <number>`.
- From then on the invoice is write-once. The pipeline renders the final PDF; Send
  appears once it is current.

**Delete**

- A confirmation step.
- Only the **latest** number can be deleted, checked against the repo's own listing,
  because numbers are gapless.
- Commit message: `invoices: delete draft <number>`. The pipeline's prune step removes
  the orphaned draft PDF.

**Duplicate** (from the list, any invoice, issued or draft)

- Creates a new draft with the next free number: same title, lines and client; dated
  today, due per the client's current terms; fresh snapshots and tax block; no doubts,
  no `tracking_until`, no `timesheet`.
- Commits at once (`invoices: draft <new> as a copy of <source>`) and opens the new
  draft's page.
- Duplicate plus the draft page stand in for a "new invoice" form. There is none.

Drafts are committed one at a time, so two cannot take the same number.

### 11.4 Changing a draft's client

Rebuilds the draft **under the same number** for the chosen client:

- lines, rates, tax, language and terms come from that client's last invoice (or the
  first-invoice skeleton, §12.3);
- the hours the draft bills now are carried over. "Hours billed" is the sum of the
  lines whose unit is an hour unit (`h`, `hr`, `hrs`, `hour`, `hours`, `Std`, `Std.`,
  `Stunde`, `Stunden`, `heure`, `heures`, `ч`, `ч.`, `час`, `часа`), or of every line
  when no line names a unit;
- the title, the mailed sheet and the other doubts are kept;
- the "only the closest match" doubt is dropped, since choosing settles it;
- when the new client's last invoice has several billed lines, a doubt asks for the
  hours to be spread over them;
- dates reset to today and today plus the client's terms.

### 11.5 Asking for a change in words

For what the form cannot do: add or remove a line, add a text line, split hours.

- One written instruction, up to 2000 characters. Each instruction stands alone; there
  is no conversation.
- Unsaved edits in the form are applied first.
- **The model sees**: the invoice language and currency, the title, the dates, every
  line (type, description, quantity, unit, price, as decimals), the open doubts, the
  instruction, and the timesheet itself when the draft came from one.
- **The model never sees or returns**: the client, number, status, tax block, issuer
  or recipient.
- **It answers** with whether it changed anything, a short message, and the editable
  part whole.
- **Code then rebuilds the lines**:
  - an item needs a quantity and a price;
  - a new item takes the VAT rate the draft's items already have;
  - a line whose text did not change keeps its translations;
  - the model can drop a doubt but cannot add one.
- The result goes through the same schema check, validation and SHA-guarded write. An
  answer that does not check out changes nothing.
- When nothing changed, nothing is committed and the model's message is shown once.
- Commit message: `invoices: edit draft <number> by instruction`, followed by the
  instruction and the model's message, so git holds what was asked.

### 11.6 Sending an invoice — `/invoicing/send/{number}` (admin)

Available when `INVOICE_FROM_EMAIL` is set. **A mail to a client goes out only on the
Send button.**

**The mail**

| Part | Value |
|---|---|
| From, Bcc, Reply-To | `INVOICE_FROM_EMAIL` (the Bcc keeps a copy in the owner's mailbox) |
| To | the client's `billing_email`, else `email` |
| Cc | from the client's `invoice_mail` |
| Subject, body | the client's `invoice_mail` template, else the default for the invoice's language (Appendix B) |
| Attachments | `INV-….pdf`; optionally the client's timesheet |

**Placeholders** (a fixed set; the validator rejects any other):

| Placeholder | Value |
|---|---|
| `{number}` | the invoice number |
| `{title}` | the invoice title |
| `{title_words}` | the title with `/` dropped ("ORF / Dezember 2026" → "ORF Dezember 2026") |
| `{issue_date}`, `{due_date}` | `dd.mm.yyyy` |
| `{total}` | the grand total, `10 200,00` |
| `{currency}` | the currency code |
| `{hours}` | hours billed (§11.4), `136.00` |

**Signature.** When the issuer has a `mail_signature`, every invoice mail ends with it.
The mail is HTML with a plain-text twin. The HTML shows the body's paragraphs above a
card: the name in bold, then title, website, phone and email as links, beside a
dark-blue bar. The plain text ends with the standard `-- ` line and the same lines.

**The page** is a preview of exactly what goes out: from, to, cc, bcc and reply-to,
the PDF, the subject, the HTML mail, and the plain text. It also shows "Last sent … by
… to …" when the invoice was sent before.

**Rules**

- Only an issued invoice, and only while its PDF is **current** (§8). Otherwise the
  preview shows the reason and no Send button.
- The Send button posts the subject it showed. If the mail the server would compose
  now differs, it refuses: what was reviewed is what is sent.
- **Attach the timesheet**: offered when the invoice has an unexpired mailed sheet;
  ticked by default when the client's `invoice_mail.attach_timesheet` is true. If the
  sheet cannot be fetched, **nothing is sent**.
- **Send it again**: a sent invoice needs this box ticked.
- Each send is recorded in `STATE_DIR/sent/<number>.json`: when, by whom, to, cc,
  subject, attachment names, and the hash of the PDF sent.
- **A sent record counts only for the PDF it names.** An invoice number comes free
  when a draft is deleted, or an invoice is removed by hand, so a record left by an
  earlier invoice with the same number does not mark the new one as sent. Records
  from before the hash was kept count only when the address and subject match.

### 11.7 The client portal

Each client gets a page listing their own invoices.

**Two ways in**

1. **A portal link**: `/invoicing/client/<token>`. The token is an HMAC (key
   `CLIENT_LINK_SECRET`) of the client's number and `access_passkey`. It has no expiry
   and no server state. To revoke it, change the client's `access_passkey`.
2. **Email login** (§3) with the client's `email`. No token is in any URL.

**The page**: the client's legal name, "Your invoices", and a table of invoice, issue
date, due date and total. Only **issued** invoices. A badge says `paid` or `issued`
(never "overdue"). Each links to the paid copy when paid, else the original.

**PDFs a client can fetch**: their own issued invoices' `INV-….pdf`, and
`INV-…-paid.pdf` while the invoice is listed as paid. Never a draft, never another
client's.

The page is standalone (no site navigation), not indexed (`noindex`, and
`robots.txt` disallows `/invoicing/client/`), and follows the browser's dark mode.

---

## 12. Timesheets by mail, and the owner's notification mails

### 12.1 The idea

A client's hour sheet arrives by mail and becomes a draft invoice by itself. The
app has an address of its own; the owner forwards the client's mail to it, by hand or
with a mail filter. The app never gets access to a mailbox.

End to end:

1. The sheet arrives → the app reads it and commits a draft.
2. The pipeline renders the draft PDF → the owner gets a **preview mail** with it.
3. The owner edits on the draft page; each change that shows in the PDF brings a new
   preview mail.
4. The owner issues → the pipeline renders the final PDF → the owner gets a
   **ready-to-send mail**.
5. The owner opens the send page and presses Send.

### 12.2 Intake

**Path**: an MX record for a subdomain points at Amazon SES receiving. A receipt rule
stores the raw mail in S3 and notifies an SNS topic, which posts to
`POST /inbound/ses`. That request is also what wakes a stopped machine.

**What is trusted** — everything else is dropped and logged, never answered, so the
address cannot make the app mail anyone:

- The route exists only when `INBOUND_SNS_TOPIC_ARN` is set.
- The message must be signed by SNS for exactly that topic; the signing certificate is
  fetched only from an Amazon SNS https address.
- The mail must pass SES's virus and spam verdicts and **SPF**.
- The envelope sender must be one of `INBOUND_SENDERS`. (A mail filter forwards with
  the owner's address as envelope sender, so a client's sheet passes as the owner's.)
- One exception: the mail service's one-time "confirm forwarding" message is
  recognised and passed on to the owner.

**Reading the mail**

- The whole MIME tree is walked, forwarded messages included.
- Every attachment that is a `pdf`, `xlsx`, `csv`, `txt` or an image (`png`, `jpg`,
  `jpeg`, `webp`, `gif`, `heic`), up to 8 MB, is treated as a sheet. Several sheets
  become several drafts.
- A redelivered mail is recognised by its message id while the machine runs.
- A mail with no such attachment gets the owner a "found no timesheet" mail.

### 12.3 From sheet to draft

**First read.** The model sees the document once, with the list of clients, and
returns the client, the period and **the total hours the sheet states**.

- The total is the only figure billed. Individual lines of the sheet are deliberately
  not read: the signed total is what the client has on record.
- Hours are kept as integer hundredths, like an invoice quantity.
- A spreadsheet is turned into cell text before the model sees it.
- The contractor's own name on the sheet never counts as the client.
- **Anything the read could not settle becomes a doubt, never a guess**: a doubtful
  digit, a total the model had to add up because none was printed, a date that does
  not parse.

**Choosing the client**

- A clear match is used.
- No clear match: the model's closest proposal is used, with a doubt saying it is only
  the closest match. The draft then cannot be issued until the owner confirms or
  changes the client.
- Only a client that can be invoiced is proposed (its tax regime resolves and the
  catalog has its note).
- The sheet is refused only when there are no clients, the model proposes none, or it
  clearly names a client that cannot be invoiced.

**The draft**

- It continues the client's last invoice (§10 "new").
- **A client's first invoice**: one line "Services" in the client's language, in
  `hrs`, at a rate of **0**, with the VAT rate and note of the client's regime, and a
  doubt asking for the rate and the line's text. The doubt blocks issuing, so a 0 rate
  cannot reach a client.
- When the last invoice billed a single line, code sets that line's hours to the
  sheet's total.
- Otherwise one more model call **fits the lines**: it sees the draft, the client's
  last three invoices and the facts read from the sheet, and may return a new title
  and the billed lines' descriptions and hours. Nothing else is in the shape it
  answers with: no rate, price, amount, date or client. If this call fails, the draft
  is still committed, with a doubt to check every line's hours.
- The draft records where the mailed sheet is kept (`timesheet`).
- It is committed at once as the next number:
  `invoices: draft <number> from timesheet <file>`.

**Doubts travel with the draft.** A doubtful sheet is committed like a clear one,
because a draft is invisible to the client until it is issued, and an issued invoice
may not carry doubts.

**While a sheet is being read**, the uploads page lists it, then links the draft or
says why there is none. That list is in memory and is forgotten after an hour or a
restart.

### 12.4 When a sheet is not drafted

The owner gets one mail: `pocket-cfo: <file> was not drafted`, with the reason, and
"Nothing was committed." A drafted sheet sends nothing at this point; its announcement
is the preview mail.

### 12.5 Preview and ready-to-send mails

Both go only to the owner (`INBOUND_NOTIFY_EMAIL`, defaulting to the first of
`INBOUND_SENDERS`), from `SES_FROM_EMAIL`. They need `STATE_DIR`.

**When they are sent.** Once, each time the app starts. A deploy always restarts it,
and the pipeline makes one request to the app after deploying, so a stopped machine
starts and the mail does not wait for the next visit.

**Preview mail** — for each draft whose `-DRAFT.pdf` is current and is new or
different since the last such mail:

- Subject: `pocket-cfo: <number> preview ready — <client>, <hours> h`
- Body: client, title, hours, total, the open doubts, and the draft page's link.
- Attachment: the draft PDF.

"Different" means the rendered content changed. A change the PDF does not show, such
as a settled doubt or a re-save with no edits, sends nothing.

**Ready-to-send mail** — for each issued invoice whose final PDF is current, that the
owner was mailed about as a draft, and that has not been sent yet:

- Subject: `pocket-cfo: <number> ready to send — <client>, <hours> h`
- Body: says nothing has gone to the client yet; client, title, hours, total; the send
  page's link.
- Attachment: the final PDF.

**Rules**

- Each goes out once per version. `STATE_DIR/previews.json` remembers the last version
  announced per invoice, so a restart or a wake mails nothing twice.
- The very first start only records what is there and mails nothing.
- A mail that fails is retried at the next start.
- Older issued invoices, which were never announced as drafts, never get a
  ready-to-send mail.

### 12.6 The sheet goes back out with the invoice

- The draft's `timesheet` holds the S3 object of the whole mail, the attachment's file
  name, and `kept_until`: the day the mail arrived plus **30 days**, matching the
  bucket's lifecycle rule.
- The draft page links the sheet; the send page offers to attach it (§11.6).
- After `kept_until` the pages say the sheet has expired and stop offering it.
- A duplicate never inherits a `timesheet`.

### 12.7 Limits

- Should the machine stop in the half minute a sheet is being read, that sheet is
  lost: no draft and no mail. The missing mail is the signal to forward it again.
- A setup wizard (`scripts/setup-inbound-mail.sh`) walks through the one-time AWS, DNS
  and mail-filter setup.

---

## 13. Statement uploads — `/uploads` (admin)

The one place the app turns bank documents into recorded data.

### Flow

1. **Upload** several files at once: CSV or text exports, PDF statements, photos of
   payment confirmations. Up to 8 MB per file. An optional default account name.
2. **Parse**, in the background per file. A model reads the document and returns one
   transaction per statement line. The page refreshes itself until parsing is done.
3. **Review**. Every parsed line is listed with date, description, amount, account and
   a **category dropdown** (every budget category, plus "Untracked"). The owner
   corrects wrong guesses and saves.
4. **Confirm**. The lines are merged into `data/actuals/<month>.json` in the data
   repo, validated with the same rules the pipeline uses, and committed
   (`actuals: import <n> transaction(s) from <file>`).

### Upload states

`pending` → `parsing` → `parsed` or `failed` → `imported`. A failed file stays in the
inbox with the reason and can be parsed again. Unfinished parses resume after a
restart. Any upload can be deleted; `/info` can purge them all.

### Rules for the model's reading

- Positive is money leaving, negative is money arriving; never zero.
- The date is the booking date.
- The description is the statement line, verbatim.
- The category is one of the budget's category ids, or empty when unsure.
- **A line the model will not vouch for is staged as untracked** ("not recognised at
  import"). An honest empty beats a confident wrong guess.
- Every line is included; none is invented.

### Rules for the commit

- **Idempotent.** A line's id is derived from account, date, amount and description.
  Re-uploading the same statement commits nothing new. Quirk: two genuinely identical
  lines on one day collapse into one.
- A statement spanning a month boundary commits as two month files.
- A merged file that would not validate is not committed.
- Confirm needs `GITHUB_DATA_TOKEN`; parsing needs `OPENAI_API_KEY`.

### The model endpoint

Any OpenAI-compatible chat-completions endpoint (`OPENAI_BASE_URL`, `OPENAI_MODEL`,
`OPENAI_API_KEY`, `OPENAI_EXTRA_BODY` for provider-specific fields such as
zero-data-retention routing). Every request sets `store: false`. No tools are ever
given to the model; it only answers with JSON, and code checks every answer.

---

## 14. Finance tracker

Two ledgers, because a one-person company spends from two pots: **company** expenses
come out of company income before anything becomes salary, and **private** expenses
come out of net income after payroll.

The model in one line: *invoices (and estimates for work not yet invoiced) → company
income → minus company expenses → payroll cascade → net income → minus private
expenses → balance.*

### 14.1 Data files

Amounts in these three files are decimal numbers in major units (euros).

**`data/budget.json`** — what was planned.

```
groups:    [{ name, kind: "company" | "private", categories: [category] }]
vacations: [{ from, until?, reason }]
loans:     [{ name, amount, note? }]
```

A **category**:

| Field | Meaning |
|---|---|
| `id` | a UUID; statement lines cite it, so renaming a category orphans nothing |
| `name` | unique within its group |
| `amount` | the monthly amount, greater than 0 |
| `minimal_amount` | the amount in "minimal" mode (§14.4); at most `amount` |
| `date` | makes it a **one-off**, counted only in that month |
| `from`, `until` | bound a recurring cost to a window of months, inclusive |
| `amount_changes` | `[{from, amount, minimal_amount?}]`: the price steps on those months |
| `overrides` | `[{month, amount}]`: one month's amount, stated outright; 0 skips the month |
| `note`, `url` | shown beside the name; a `url` makes the note a link |

So a category has one of four shapes:

| Shape | Fields | Counted |
|---|---|---|
| Recurring | `amount` | every month |
| One-off | `amount` + `date` | only in that month |
| Bounded | `amount` + `from` and/or `until` | every month inside the window |
| Stepped | `amount` + `amount_changes` (may also be bounded) | every month, at the latest price at or before it |

The day in every date is ignored; only the month counts.

**`data/actuals/YYYY-MM.json`** — what the bank statements said.

```
{ month: "YYYY-MM", transactions: [transaction] }
```

A **transaction**: `id`, `date`, `description`, `amount` (positive is money out,
negative a refund), `account`, and **exactly one disposition**:

| Disposition | Meaning |
|---|---|
| `category` | a budget category id |
| `ignored` | a reason: not a budget expense (a transfer, say) |
| `untracked` | a note: money not yet decided |
| `splits` | two or more parts `{amount, category \| ignored \| untracked}` when one line paid for several things |

Absence is never a decision: the file accounts for every row on the statement.

**`data/accounts.json`** — bank readings.

```
accounts: [{ name, kind: "company" | "private", balances: [{ as_of, balance, note? }] }]
```

Every reading is kept, never overwritten. `as_of` is always **the last day of a
month**: the closing balance of that month.

### 14.2 Validation of these files

**budget.json**
- Every category has an `id`, unique in the file; names unique within a group.
- `amount > 0`; `minimal_amount ≤ amount`.
- `date` excludes `from`, `until` and `amount_changes`.
- `from` month ≤ `until` month.
- Overrides: at most one per month, amount ≥ 0.
- Amount changes: at most one per month, inside the category's window, its
  `minimal_amount` ≤ its `amount`.
- `url` starts with `http://` or `https://`.
- Vacations: valid dates, a reason, `until ≥ from`, none overlapping.

**actuals**
- `month` matches the file name.
- Every transaction has an `id`, unique in the file.
- Exactly one disposition per line and per split.
- Every cited category exists in the budget.
- Amounts are not zero; splits sum to the line's amount, to the cent.
- The date lies inside the month.

**accounts.json**
- Account names unique.
- At least one reading per account; each `as_of` is a month's last day; at most one
  reading per account per month.

**Guard against losing recorded data**: `actuals validate --base-ref` refuses a change
that removes a transaction or alters its date, amount, account or disposition, unless
a reason is given.

### 14.3 `config.json`

Non-secret settings, in the data repo. A malformed file stops the app from starting.

| Key | Default | Meaning |
|---|---|---|
| `hourlyRateCents` | 0 | the rate every forecast is priced at |
| `hoursPerDay` | 8 | hours in a forecast workday |
| `annualVacationDays` | 25 | the flat vacation allowance |
| `currency` | `EUR` | |
| `holidayCountry` | `AT` | country whose public holidays are not workdays |
| `holidaySubdivision` | none | optional region code |
| `togglProjectIds` | none | Toggl Track projects to count (empty = all billable) |
| `toggl2ProjectIds` | none | the same for Toggl 2.0 |
| `togglIgnoredClientIds` | none | clients whose hours are never income (the owner's own company) |
| `startMonth` | none | the first month budgeting covers; earlier months are not offered |
| `legislation` | none | dated payroll law (below) |
| `salary` | none | dated salary decisions (below) |

**Dated blocks.** `legislation` and `salary` are lists of dated entries, because what
they describe changes on a date and last year's figures must stay reproducible. There
are **no built-in defaults**: a figure no entry states is zero, and the page says so.

`legislation` entry:

```json
{ "from": "2026-01",
  "minimumWage": 1077,
  "contributions": {
    "employer": { "minBase": 1077, "bands": [ { "from": 0, "rate": 0.1892 }, { "from": 2112, "rate": 0 } ] },
    "employee": { "bands": [ { "from": 0, "rate": 0.1378 }, { "from": 2112, "rate": 0 } ] } },
  "incomeTax": { "bands": [ { "from": 0, "rate": 0.10 } ] } }
```

- A `rate` is a fraction (`0.1892` = 18.92 %). Amounts are monthly, in major units.
- Each entry states only what changed. Every field carries forward independently from
  the last entry that stated it.
- **Bands are marginal**: a rate applies only to the slice of the base inside its
  band. A contribution ceiling is simply a last band with rate 0.
- `minBase`: contributions are charged on at least this base whenever a salary is
  paid.
- Before the first entry nothing is in force and nothing is charged.

`salary` entry: `{ "from", "to"?, "mode", "amount"? }`

| Mode | Gross salary |
|---|---|
| `full` | everything the month can afford (the default when nothing is configured) |
| `minimum` | the statutory minimum wage, leaving the rest in the company |
| `fixed` | the given gross `amount`, **whether or not the month can afford it**; never below the minimum wage |
| `none` | no salary; nothing contributed or taxed |

### 14.4 Pages

`/` is the current month. `/{year}/{month}` is a month, `/{year}` a year. Years from
two before to two after today are offered, not earlier than `startMonth`.

**Navigation**: Month | Year switch; previous and next; month and year pickers;
"Today"; and for owners **Reload**, which refetches that period's Toggl hours and
re-reads the data files.

**Panel 1 — Income** (the work record)

- *Invoiced*: tracked hours an issued invoice already covers, struck through.
- *Tracked*: tracked hours not yet invoiced, one row per project and rate: hours ×
  rate = amount. Badges:
  - "no recipient linked": no client in the data links this Toggl client (a likely
    mistake to fix);
  - "not invoiced": the client is on the ignored list;
  - "from dd.mm.": the part after an invoice's coverage ends mid-month.
- *Expected*: the workdays still ahead in the period × hours per day × the configured
  rate; one row per planned vacation still ahead, as a deduction; in year view also
  the flat vacation allowance.
- **Income** total: tracked − already invoiced + expected.
- Notes when relevant: Toggl is still being fetched (the page refreshes itself);
  Toggl did not answer and the hours are the last ones fetched; the hourly quota is
  used up; the Toggl key expires soon, has expired or was rejected.

**Panel 2 — Rolling budget** (the cascade and the ledgers)

In order:

1. **Company income**, with one row per invoice counted and one grey row per
   estimate ("estimate for March 2026").
2. The **company** category groups.
3. Employer contributions, with the rate in words.
4. **Gross salary**, annotated when it is the minimum by choice, a fixed amount, none,
   or raised to the statutory minimum.
5. Employee contributions; income tax.
6. Total company expenses.
7. **Net income**.
8. The **private** category groups.

A category group is collapsed to its total and opens to its rows. A row shows name,
note or link, and amount, plus:

- a greyed "upcoming" row for a one-off due in a later month;
- an italic amount when an override applies;
- an arrow when the price changes within the next 24 months, linking to that month.

A category outside its window is not shown at all.

**Panel 3 — Summary**: net income, total private expenses, **balance**.

**Aside — Holidays**: the year's public holidays, the viewed month's highlighted.

**Planned against actual.** When a month has an actuals file, the ledgers gain an
**Actual** column beside **Planned**:

- per category and per group, the actual total with a mark: under budget, over
  budget, unbudgeted (planned 0, spent something), or **mistimed** (a one-off charged
  in a different month than planned);
- the tolerance before a row counts as over or under is the larger of €20 and 5 % of
  the plan;
- "Not in this month's plan": money spent on a category that has no row this month;
- a category outside its window that was charged anyway is shown again, planned at 0
  and flagged, so the money is visible where it can be fixed;
- **actuals never change a planned figure.** The cascade always runs on the plan. A
  test pins this.
- The balance uses actual private spending for a month that has fully passed, and the
  plan for the current and future months.
- A year shows actuals only when it is a past year.

**Minimal mode.** A switch on the month view replaces each category's `amount` by its
`minimal_amount`: "what if we cut to the bone this month". It is per browser.

**The spending page** — `/{year}/{month}/spending` (owners only). The only place bank
descriptions are shown.

- **Balances**: each account's reading in force for the month, with the date it was
  read.
- **Last entry** per account: the newest transaction date, which shows how far the
  statements reach.
- **Untracked cash**: lines not yet decided, with their notes and a total.
- Per category: its transactions, the plan and the actual total with its mark.
- **Not in this month's plan**, and **Not budget expenses** (ignored lines with their
  reasons).
- Each line has a copy button that puts a ready-made prompt on the clipboard
  ("Change ID … like this:"), for telling an assistant how to re-attribute it.

**Formats**: whole euros with `,` for thousands on the dashboard; an expense as `−N`
in red, a refund in green; hours as `H:MM`; English month names; dates `dd.mm.yyyy`.
The page prints cleanly, adapts to narrow screens and follows the browser's dark mode.

### 14.5 Income rules

**Invoiced income.** Only issued invoices count, at their grand total. An invoice
funds the month after the one it fell due in, unless `usable-invoices.json` says
otherwise (§4.5).

**Coverage: which tracked hours an invoice already bills.** Per client (linked through
`tracking_client_id`), the coverage frontier is the latest "covers until" day over the
client's issued invoices:

| Invoice | Covers until |
|---|---|
| has `tracking_until` | that day |
| issued on a month's last day | the end of that month |
| otherwise | the end of the month **before** its issue date |

The last rule fits the habit of invoicing in the first days of the following month.
Hours up to the frontier are "Invoiced"; hours after it are "Tracked".

**Estimates: a worked month without its invoice yet.** Work is invoiced after the
month ends and paid a month later, so invoices alone would predict zero income for
recent months. For each income month M the tracker therefore adds an estimate for the
work of month **M − 2**:

- the tracked amounts no invoice covers yet,
- plus the workdays not yet tracked (after today, or after the coverage frontier when
  it ends inside the month) × hours per day × the configured rate,
- minus planned vacation days in that stretch.

A client on the ignored list is left out entirely. A client with no linked recipient
is estimated anyway and flagged. When Toggl cannot answer, estimates drop out and the
page shows the error.

**Workdays** are Monday to Friday, minus the public holidays of the configured
country (from the OpenHolidays API).

**Vacations.** A planned vacation costs its workdays at the configured rate, and only
the days still ahead. The flat `annualVacationDays` is a guess at days not yet
planned, so planned days come **out of** it, never on top. Days already past without
tracked time count as vacation taken.

### 14.6 The salary cascade

Per month, with that month's law and salary decision:

```
available       = company income − planned company expenses
gross           = by salary mode (§14.3); "full" = the largest gross whose cost
                  (gross + employer contributions) fits in "available",
                  raised to the minimum wage when one is in force
employer contr. = employer bands on max(gross, minBase)
employee contr. = employee bands on max(gross, minBase)
income tax      = tax bands on (gross − employee contributions)
net income      = gross − employee contributions − income tax
```

- **A month is a closed system.** Nothing carries in or out: no opening balance, no
  roll-forward, no company balance. A full salary takes the whole pot and the month
  closes at zero. A reserve, when wanted, is an ordinary company expense category.
- A year is its months computed one by one and summed. When months differ in salary
  mode, a note says so.
- Rates are shown in words: "18.92% up to 2,112", with month spans when the law
  changed within the year.

### 14.7 Tracked hours (Toggl)

`TOGGL_MODE` picks the source: `track` (Toggl Track), `toggl2` (Toggl 2.0), or `both`
(the two added together, for a migration). With no credentials the tracked-hours layer
is off and forecasts still run from the rate.

- Only **billable** time counts, **rounded to the quarter hour** per entry, priced at
  the project's rate on that day.
- Hours are aggregated per project, rate and month.
- Toggl meters requests per hour, so:
  - the cache is one entry per month;
  - the current month (and the previous one through the 7th) refreshes in the
    background every `TOGGL_REFRESH_INTERVAL` (default 15 min); older months every 42
    hours, or on Reload;
  - a used-up quota closes the client until it resets; the last good hours are served
    and the page says when they refresh again;
  - the cache is saved under `STATE_DIR`, so a woken machine serves the last hours at
    once.
- A page waits at most 5 s for Toggl, then shows what it has and refreshes itself.
- A Toggl 2.0 key expires. The page warns from 7 days before a configured expiry date
  and whenever Toggl rejects the key.
- When Toggl fails with data cached, the last hours are shown with a "stale" note.
- Webhooks are deliberately not used.

### 14.8 What was removed and stays out

Dividends, the director's loan, movement markers on statement lines, a company-worth
figure, target balances, and any balance carried between months. The validators
refuse data that still carries them.

---

## 15. The `/info` page (owners)

A diagnostics page:

1. **Configuration**: everything the running process resolved, grouped (application,
   paths, credentials, Toggl, agent API, upload parser, mail, inbound mail, finance
   settings, this session, logins). Secrets are masked to their first three and last
   two characters.
2. **Finance rules over time**: a timeline with one card per month in which any
   payroll rule or salary decision changes, showing what is in force from then.
   Changed rules are bold; carried-forward ones are muted with "since …". The card in
   force today is open.
3. **Toggl Track** and **Toggl 2.0**: whether each feeds the dashboard, key warnings,
   and each workspace's clients with their ids, for filling in a recipient's
   `tracking_client_id`.
4. **Uploads** (admin): how many are in the inbox, and "Delete all uploads".
5. **Toggl cache**: statistics per source and a **Reset Toggl cache** button.
6. **Holiday API**: every country and its regions with their codes, for choosing
   `holidayCountry` and `holidaySubdivision`.

---

## 16. Agent API (REST and MCP)

A **read-only** surface for an AI assistant. Six reads, the same service behind two
adapters:

- **MCP** at `/mcp` (streamable HTTP, stateless).
- **REST** under `/api/`.

Both need `Authorization: Bearer <AGENT_API_TOKEN>`. Without that variable neither is
registered.

| Tool (MCP) | REST | Returns |
|---|---|---|
| `list_budget_categories` | `GET /api/budget/categories` | every category: id, group, name, kind, and its date, window or price steps. The only legal set of category ids |
| `get_budget` | `GET /api/budget/{YYYY-MM \| YYYY}` | the plan with overrides applied: planned cents per category, and for a month the private and company totals |
| `get_actuals` | `GET /api/actuals/{YYYY-MM}` | the committed month file; `not_found` when the month was never reconciled |
| `search_transactions` | `GET /api/transactions` | search over committed months by text, category, account and date range; flags to include ignored lines or list only untracked ones; default 50 results, at most 500 |
| `list_accounts` | `GET /api/accounts` | each account with its kind and the date of its newest reading |
| `list_invoices` | `GET /api/invoices?year=` | every invoice: number, title, client, dates, total, state (`draft`, `issued`, `overdue`, `paid` with the date), and the PDFs it can serve |

REST only: `GET /api/invoices/{number}/pdf?variant=draft|original|paid` serves the PDF.

**Why search exists**: it is the substitute for a rules file. An assistant asks how a
merchant was treated last time and answers from what was actually recorded.

**Errors**: `{"error": {"code", "message", "details"?}}` with codes `unauthorized`,
`invalid_request`, `validation_failed`, `not_found`, `conflict`, `upstream`,
`internal`.

**No write tools, on purpose.** They once existed and were removed: an agent that
wants a change can edit the data repo with git and get a better review than a tool
description can give. An agent asked for a change names the file and the edit, and a
person commits it.

---

## 17. Web app: routes, cookies, headers, state, configuration

### 17.1 Routes

"Owner" is admin or push (§3).

| Method | Path | Who | What |
|---|---|---|---|
| GET | `/` | finance or accounting part, owner | finance, current month |
| GET | `/{year}` | same | finance, year view |
| GET | `/{year}/{month}` | same | finance, month view |
| GET | `/{year}/{month}/spending` | owner | spending detail |
| POST | `/refresh` | owner | Reload: refetch Toggl for a period, re-read data files |
| POST | `/minimal` | anyone who sees finance | toggle minimal mode |
| POST | `/toggl/reset` | owner | wipe the Toggl cache |
| GET | `/info` | owner | diagnostics |
| GET | `/invoicing` | invoicing part, owner | invoice list |
| GET | `/invoicing/invoices/{file}` | invoicing part, owner | any invoice PDF |
| GET, POST | `/invoicing/drafts/{number}` | admin | draft page; save |
| POST | `/invoicing/drafts/{number}/ask` | admin | written instruction |
| POST | `/invoicing/drafts/{number}/issue` | admin | issue |
| POST | `/invoicing/drafts/{number}/delete` | admin | delete the latest draft |
| POST | `/invoicing/drafts/{number}/client` | admin | change the draft's client |
| POST | `/invoicing/duplicate/{number}` | admin | copy any invoice into a new draft |
| GET | `/invoicing/timesheet/{number}` | admin | the mailed sheet the draft came from |
| GET, POST | `/invoicing/send/{number}` | admin | mail preview; send |
| GET | `/invoicing/client`, `/invoicing/client/{token}` | client session, or portal link | client portal |
| GET | `/invoicing/client/invoices/{file}`, `/invoicing/client/{token}/invoices/{file}` | same | the client's own PDFs |
| GET, POST | `/uploads` | admin | statement inbox; upload |
| GET | `/uploads/status` | admin | parse progress, as JSON |
| POST | `/uploads/{id}/category`, `/confirm`, `/parse`, `/delete` | admin | review actions |
| POST | `/uploads/purge` | admin | delete all uploads |
| POST | `/inbound/ses` | signed SNS messages only | mail intake |
| GET | `/auth/login`, `/auth/callback` | anyone | GitHub login |
| GET, POST | `/auth/email` | anyone | email login form; request a link |
| GET | `/auth/email/callback` | anyone | finish email login |
| GET, POST | `/auth/logout` | anyone | log out |
| GET | `/api/…` | bearer token | agent REST API (§16) |
| GET, POST, DELETE | `/mcp` | bearer token | agent MCP endpoint |
| GET | `/static/{file}`, `/robots.txt` | anyone | no data |

An unauthenticated visitor sees the login page in place on the finance and invoicing
pages, and is redirected to the GitHub login elsewhere. A signed-in user without the
needed part is sent to the part they do have, or gets a 403.

There is no health-check endpoint.

### 17.2 The shared header

"Pocket CFO <version>", the data's date and commit ("Last Data Update: dd.mm.yyyy -
abc1234"), navigation (Finance, Spending, Invoicing, Info, Uploads; only the entries
the visitor may open, and only when there is more than one), an avatar with initials,
and a logout button. Navigation keeps the viewed period.

### 17.3 Security

- Every response: a Content-Security-Policy that allows only same-origin scripts (no
  inline scripts; all behaviour is in one static JS file), `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
- Cookies are HttpOnly, SameSite=Lax, and Secure on https.
- Tokens (session, login link, portal link) are signed or encrypted with three
  separate secrets, each at least 32 characters in production.
- Bearer and portal tokens are compared in constant time.

### 17.4 Cookies

| Cookie | Purpose | Lifetime |
|---|---|---|
| session | who is logged in | 30 days (GitHub), 7 days (email) |
| OAuth state | protects the GitHub login round trip | 10 min |
| return-to | where to go after login | 15 min |
| notice | one-time "issued"/"deleted" confirmation | 5 min |
| ask reply | the model's one-time answer on the draft page | 5 min |
| minimal | minimal mode on or off | browser session |

### 17.5 Configuration (environment)

**Required in production** (`ENV=prod`): `GITHUB_OAUTH_CLIENT_ID`,
`GITHUB_OAUTH_CLIENT_SECRET`, `GITHUB_REPO`, `PUBLIC_BASE_URL` (https),
`SESSION_SECRET`, `CLIENT_LINK_SECRET`, `OTP_LINK_SECRET`, `AWS_REGION`,
`SES_FROM_EMAIL`. A missing one refuses to start.

| Variable | Default | Effect |
|---|---|---|
| `ENV` | none | `prod` or `development`; anything else refuses to start |
| `PORT` | `8080` | |
| `PUBLIC_BASE_URL` | none | the deployed address; used in every link the app mails |
| `GITHUB_REPO` | none | `owner/repo`: the data repo. Its collaborators may log in, and every write goes to it |
| `GITHUB_DATA_TOKEN` | none | turns on live reads of the repo and **all writes** (drafts, edits, issuing, statement import) |
| `GITHUB_API_URL` | GitHub's | for testing against a stub |
| `DATA_UPDATED_AT`, `DATA_COMMIT` | none | the deployed data's date and commit. `DATA_COMMIT` also drives the "not deployed yet" notice and the draft page's lock |
| `AGENT_API_TOKEN` | none | turns on `/api` and `/mcp` |
| `SES_FROM_EMAIL` | none | sender of login links and owner notifications |
| `INVOICE_FROM_EMAIL` | none | turns on Send; sender, Bcc and Reply-To of invoice mails |
| `INBOUND_SNS_TOPIC_ARN` | none | turns on timesheets by mail; also gives the app its S3 region |
| `INBOUND_SENDERS` | none | envelope senders whose mail is read (comma-separated) |
| `INBOUND_NOTIFY_EMAIL` | first sender | where the owner's notification mails go |
| `OPENAI_API_KEY` | none | turns on statement parsing, timesheet reading and draft instructions |
| `OPENAI_BASE_URL`, `OPENAI_MODEL`, `OPENAI_EXTRA_BODY` | OpenAI, `gpt-5`, none | which endpoint and model |
| `TOGGL_MODE` | auto | `track`, `toggl2` or `both` |
| `TOGGL_API_TOKEN`, `TOGGL_WORKSPACE_ID` | none | Toggl Track |
| `TOGGL2_API_KEY`, `TOGGL2_ORGANIZATION_ID`, `TOGGL2_WORKSPACE_ID` | none | Toggl 2.0 |
| `TOGGL2_API_KEY_EXPIRES_AT` | none | warn before the key expires |
| `TOGGL_REFRESH_INTERVAL` | `15m` | background refresh of tracked hours |
| `STATE_DIR` | none (image: `/var/data/pocketcfo`) | everything the app keeps (§2) |
| `UPLOADS_DIR`, `TOGGL_CACHE_DIR` | under `STATE_DIR` | overrides |
| `DATA_DIR`, `BUILD_DIR`, `CATALOG_DIR`, `CONFIG_FILE` | `data`, `build`, `catalog`, `config.json` | where the data is |
| `TEMPLATES_DIR`, `STATIC_DIR` | `templates`, `static` | override the look without forking |
| `DEEPL_API_KEY` | none | CLI `translate` only |
| `CHROMIUM_BIN` | search the PATH | CLI `render` only |

**Feature switches at a glance**: each optional feature is off until its variable is
set, and the app runs without it.

| Without | You lose |
|---|---|
| `GITHUB_DATA_TOKEN` | all writes; the draft page is read-only |
| `OPENAI_API_KEY` | statement parsing, timesheet reading, Ask |
| `INVOICE_FROM_EMAIL` | the Send link |
| `INBOUND_SNS_TOPIC_ARN` | timesheets by mail, and re-attaching sheets |
| Toggl credentials | tracked hours (forecasts still run from the rate) |
| `AGENT_API_TOKEN` | the agent API |
| `STATE_DIR` | anything surviving a restart, and the owner's preview mails |

AWS permissions the app needs: sending through SES (plain and raw mail), and reading
objects in the inbound bucket.

### 17.6 Customising the look

- Web pages: HTML templates in `templates/`, one stylesheet and one script in
  `static/`. All overridable by directory.
- The invoice: one template for every language; labels per language in code.
- The finance pages' templates are compiled into the binary, so that bank-statement
  text can reach no other template.

---

## 18. Build, release and deploy pipelines

### Code repo

- **Build** (every push to `main` and every pull request): generate types from the
  schemas, build, validate the sample data, test, vet, check formatting. It does not
  build the image.
- **Release** (push of a `v*` tag):
  1. build and publish the image, tagged with the version and `latest` (a pre-release
     tag such as `v2.0.0-rc.1` gets `next` instead);
  2. cross-compile both binaries for five platforms and attach them to the GitHub
     Release;
  3. tell the data repo about the release (not for pre-releases).
- Releases are cut by hand, on request: Conventional Commits decide the version
  (strict semver from 1.0.0), `CHANGELOG.md` follows Keep a Changelog, and the release
  is tagged only after a person confirms the proposed version.
- Types generated from the schemas are build output and are not checked in.

### Data repo

**On a pull request or a branch**: validate only.

**On a push to `main`** (or a manual run). A newer run cancels the one in progress, so
several quick pushes collapse into one deploy.

1. Check out with full history (git timestamps drive the paid-copy staleness rule).
2. Fetch the CLI from the release the Dockerfile pins.
3. **Translate** missing Bulgarian text on drafts.
4. **Validate** everything.
5. Commit translated invoices.
6. Install Chrome and fonts.
7. **Prune** orphaned draft PDFs.
8. **Render** PDFs.
9. Commit `build/` and push. (Commits made by the pipeline do not start it again.)
10. **Deploy** the image, with the data's date and commit baked in.
11. **Wake** the app with one request, so it starts and mails the owner any new
    previews (§12.5).

**On a new release of the code repo**: bump the Dockerfile's `FROM` tag, validate,
commit, and start the pipeline above.

The data repo's Dockerfile is five lines: start from the published image and copy
`data/`, `build/`, `config.json` and `catalog/` over the samples.

### Rules for working in the data repo

- Pushing to `main` **is** the deploy. Nothing is deployed by hand.
- New invoices are always created as `draft`; issuing is a separate, explicit step.
- An assistant working there may read mail and prepare drafts, but its tooling denies
  sending mail and running the deploy tool.

### Sample data

The code repo ships fabricated data, a catalog and rendered PDFs. They make the image
run standalone, they are what the code repo's build validates, and tests pin them:
two reference invoices (a Swiss client, outside the EU; an Austrian client, EU reverse
charge) with known totals.

---

## 19. Deliberately not built

| Not built | Why, and what it would take |
|---|---|
| **Annulment and credit notes** | No invoice was ever annulled. When the first one is needed: an `annulment` object (date, reason in both languages, optional replacement), an overprinted `-ANUL.pdf` that leaves the original untouched, exclusion from revenue and outstanding. The annulment-versus-credit-note question goes to the accountant first. The number stays consumed either way |
| **Partial payments** | A date per invoice was enough |
| **A "mark paid" button** | Payment is a hand edit in the data repo |
| **A "new invoice" form** | Duplicate plus the draft page cover it |
| **Private (non-business) clients** | The company invoices businesses only |
| **VIES check of VAT IDs, VIES and VAT reports** | Deferred |
| **Statistics and charts** (monthly issued and collected, ageing buckets, revenue per client, days to pay) | Designed, never built. Only "total" and "outstanding" per client exist |
| **Any write through the agent API** | Removed on purpose (§16) |
| **An in-app chat** | Removed; meant to return as a separate app |
| **Timesheet upload on the uploads page** | Removed; sheets come by mail only |
| **Carried balances, dividends, director's loan, target balance** | Removed from the finance model (§14.8) |
| **Toggl webhooks** | Deliberately unused |
| **A database, background schedulers, multiple instances** | Not needed at this volume |

---

## 20. Quirks and latent bugs to decide on in v2

Each is how v1 behaves today. None is a requirement.

**Access**
- The GitHub permission check may only ever match `admin` (§3, unverified).
- Read-only `invoicing` viewers can open draft PDFs.
- A user with only the `accounting` part is refused on `/invoicing` rather than
  redirected.
- The avatar image is probably blocked by the page's own security policy, so only
  initials show (unverified).
- Login rate limits use the proxy's address, and the notice cookies are not marked
  Secure behind a TLS-terminating proxy.
- When the agent token is unset, `/api` and `/mcp` fall through to the finance pages
  (a login page or a redirect) instead of a clean 404.

**Invoicing**
- The `€` symbol is printed whatever the `currency` is.
- Country names on the PDF are English only; the stamps are a fixed de/bg/en trio.
- The invoice `title` is not printed on the PDF.
- An issued PDF is never re-rendered, even if its JSON is edited by hand.
- Draft PDFs change on every pipeline run, so each run commits them again.
- Saving a draft commits even when nothing changed.
- The line-fitting step does not check that the hours add up to the sheet's total;
  only the prompt asks for it.
- The sheet's period is read but not stored; `tracking_until` is left empty on a
  drafted invoice.
- Any named attachment with a matching extension is tried as a timesheet, an inline
  signature image included.
- The "sent" record is kept per invoice number on the app's volume, not in the data
  repo; it is bound to the PDF's hash precisely because numbers get reused after a
  hand delete.
- "Last sent" times are UTC with no zone shown.
- Outstanding per client ignores the year filter.
- The portal icon is labelled "Copy portal link" but is a plain link.
- The client portal lists invoices in file order, with no explicit sort.

**Validation**
- `usable-invoices.json` is checked only when `paid-invoices.json` exists.
- A recipient's file name and the uniqueness of its `number` are not checked.
- Budget, accounts and actuals are not run through their JSON schemas, so unknown keys
  pass.
- Email and date `format` keywords in the schemas are not enforced by the schema
  validator.
- `translate` rewrites a file with its keys re-sorted.
- An item line missing its price would crash the totals; only the schema check stops
  it (unverified).

**Finance**
- Statement import treats two identical lines on one day as one.
- The untracked marker in the dashboard's month picker probably never shows; it works
  on the spending page.
- In the start year, the year view lists invoices from before `startMonth` but sums
  income only from it.
- The cascade heading says "Personal income (Bulgaria)" whatever is configured.
- `loans` in the budget are validated but shown nowhere. A reading's `note` is shown
  nowhere.
- The panel is still called "Rolling budget" although nothing rolls any more.
- Without a model key, a pending upload makes the uploads page poll forever. Without
  a data token, the category dropdowns hold only "Untracked".
- Company expenses of a year are split evenly across its months for the cascade.

**Operations**
- No health endpoint.
- The server's 60 s write timeout is shorter than the 3 minutes a draft instruction
  may take, so a slow answer can commit after the browser gave up (unverified).
- A sheet being read when the machine stops is lost silently.

---

## 21. Where the v1 docs are stale

`ARCHITECTURE.md` was the design document and was not always updated. Do not carry
these over:

| The docs say | The code does |
|---|---|
| `pocket-cfo-ctl index` and `duplicate` exist | Neither exists. Duplicate is a web action |
| `build/index.json` and `build/stats.json` | Never produced. Everything is computed at request time |
| A statistics dashboard with charts | Not built |
| PDFs go through an external service | Local headless Chrome |
| The code repo's build renders and commits PDFs | That happens in the data repo's pipeline |
| Translation is a manual workflow that opens a pull request | It is stage 1 of the pipeline and commits to `main` |
| Validators also run as a pre-commit hook | There is no hook |
| "Every `de` string has a `bg` sibling" | The invoice's own language plus `bg` |
| A discount's `percent` is `"2"` | An integer in hundredths of a percent (`200`) |
| The catalog is a bare map of regimes | `{version, regimes}` |
| Invoice state "open" | The states are draft, issued, overdue, paid |
| The app is read-only with no local state | It commits to the data repo and keeps state on a volume |
| SES needs only plain sending | It sends raw mail too, and reads S3 |
| Tax notes are chosen at render time | They are snapshotted into the invoice at draft time |
| Number format per locale | One format for every language |
| An invoice without `tracking_until` covers the end of its issue month | The end of the month before, unless issued on a month's last day |
| Account readings feed a rolling balance | They appear only on the spending page |
| Minimal mode is a global server flag | It is a per-browser cookie |
| An unset mail sender logs the login link | It logs only that nothing was sent |

---

## 22. Measured timings (production, December 2026)

A baseline for v2 to beat. Waiting on the owner is excluded.

| Step | Time |
|---|---|
| Timesheet mail arrives → draft committed | 9 s |
| → draft PDF rendered | 55 s |
| → preview mail in the owner's inbox | 1 min 25 s |
| → pipeline finished | 1 min 42 s |
| Draft issued → final PDF rendered and deployed | 1 min 22 s |
| Release tagged → image published | about 2.5 min |
| Release tagged → live in production | 4.5 to 8.5 min |

The owner's stated priority: **slow is acceptable, waiting on a page is not.** That is
why the app mails the owner when something is ready instead of making them watch a
locked page.

---

## Appendix A — Invoice labels per language

On a de/en/fr invoice each label prints as "primary / Bulgarian".

| Label | de | en | fr | bg |
|---|---|---|---|---|
| Document title | RECHNUNG | INVOICE | FACTURE | ФАКТУРА |
| Paid badge | BEZAHLT | PAID | PAYÉE | ПЛАТЕНО |
| Bill to | RECHNUNGSEMPFÄNGER | BILL TO | FACTURÉ À | ПОЛУЧАТЕЛ |
| Invoice date | Rechnungsdatum | Invoice date | Date de facture | Дата на фактура |
| Due date | Fällig am | Due date | Date d'échéance | Падеж |
| Currency | Währung | Currency | Devise | Валута |
| Amount due | Fälliger Betrag | Amount due | Montant dû | Дължима сума |
| Description | Beschreibung | Description | Description | Описание |
| Quantity | Menge | Qty | Qté | Количество |
| Unit price | Einzelpreis | Unit price | Prix unitaire | Единична цена |
| VAT | MwSt. | VAT | TVA | ДДС |
| Amount | Betrag | Amount | Montant | Сума |
| Subtotal | Zwischensumme | Subtotal | Sous-total | Междинна сума |
| Net | Nettobetrag | Net amount | Montant net | Нетна сума |
| Grand total | Gesamtbetrag | Total amount | Montant total | Обща сума |
| Note title | Rechnungshinweis | Invoice note | Remarque sur la facture | Забележка към фактурата |
| Payment title | Zahlungsinformationen | Payment information | Informations de paiement | Информация за плащане |
| Account holder | Kontoinhaber | Account holder | Titulaire du compte | Титуляр на сметка |
| Bank | Bank | Bank | Banque | Банка |
| Intermediary BIC | Intermediär-BIC | Intermediary BIC | BIC intermédiaire | Интермедиерен BIC |
| Payment reference | Verwendungszweck | Payment reference | Référence de paiement | Основание за плащане |
| Tax id | UID | UIC | CUI | ЕИК |
| VAT id | USt-IdNr. / MWST-Nr. | VAT | N° TVA | ДДС № |

First-invoice line text ("Services"): Dienstleistungen / Services / Prestations de
services / Услуги.

## Appendix B — Default invoice mail per language

Used when the client has no `invoice_mail` template.

| Language | Subject | Body |
|---|---|---|
| de | `Rechnung {number} – {title}` | Guten Tag ¶ Anbei die Rechnung {number} über {total} {currency}, zahlbar bis {due_date}. ¶ Freundliche Grüsse |
| en | `Invoice {number} – {title}` | Hello ¶ Please find attached invoice {number} for {total} {currency}, due on {due_date}. ¶ Kind regards |
| fr | `Facture {number} – {title}` | Bonjour ¶ Veuillez trouver ci-joint la facture {number} de {total} {currency}, payable au {due_date}. ¶ Meilleures salutations |
| bg | `Фактура {number} – {title}` | Здравейте, ¶ Прилагам фактура {number} на стойност {total} {currency} с падеж {due_date}. ¶ Поздрави |

(¶ is a paragraph break.)

## Appendix C — Commit messages the app writes

| Action | Message |
|---|---|
| Draft from a mailed sheet | `invoices: draft <number> from timesheet <file>` |
| Save on the draft page | `invoices: edit draft <number>` |
| Written instruction | `invoices: edit draft <number> by instruction` + the instruction and the model's reply |
| Change client | `invoices: draft <number> for client <client number>` |
| Duplicate | `invoices: draft <number> as a copy of <source>` |
| Issue | `invoices: issue <number>` |
| Delete | `invoices: delete draft <number>` |
| Statement import | `actuals: import <n> transaction(s) from <file>` |
| Pipeline | `Fill missing Bulgarian translations`, `Render invoice PDFs`, `Bump Dockerfile to pocket-cfo <tag>` |
