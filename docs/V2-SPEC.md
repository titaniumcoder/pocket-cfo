# Pocket CFO v2 — specification by business area

This is the build plan for v2. It is cut along **what the business does**, not along
technical layers: every feature brings its own tables, screens, mails, documents and
tests. Each feature is sized so that one agent can build it in one session and one
pull request, and each becomes one card on the Board.

`docs/V1-SPEC.md` stays the detailed record of how v1 behaves. A feature here names the
v1 sections it continues (`v1 §11.3`); read those for exact wording, tables and edge
cases. Where v2 deliberately differs from v1, this document says so.

Before a feature is built it gets a **plan** in `docs/plans/` (rules in
`docs/plans/README.md`): subtasks that are one commit each, updated with every commit,
so progress can always be read from the repo.

How to read a feature:

- **Goal**: one sentence, from the owner's point of view.
- **Behaviour**: what it does. Short; the v1 sections carry the detail.
- **Done when**: the checks that prove it, written as tests where possible.
- **Needs**: features that must exist first.
- **Decide**: questions to settle before or while building it (often a v1 quirk, §20).

---

## 0. Ground rules (apply to every feature)

1. **Tenancy.** Every company is a tenant, and today a tenant is one user. Every table
   with business data has a `user_id`; every context function takes the `%Scope{}`
   first and filters in the query. A second tenant can never read, change or delete
   another's records, and every feature's tests prove that. Rules in `AGENTS.md`
   ("Tenancy: scoping is mandatory"). Sharing with others (an accountant, a client) is
   always an explicit grant, never a side effect (areas 9 and 13).
2. **Money is integer minor units** everywhere, finance included (v1 used decimals in
   the finance files; v2 does not). Rounding: half away from zero, only where named.
3. **Nothing calculable is stored**: line amounts, totals, VAT, states (paid, overdue),
   outstanding, forecasts are computed when needed.
4. **Issued means final.** An issued invoice and its PDF never change again.
5. **Nothing reaches a client without the owner's click.** The app drafts; the owner
   issues and sends.
6. **A language model never decides money.** It may read documents and propose words,
   hours and a title. Rates, prices, dates, client, tax and totals are set by code, and
   every model answer is checked by code. Anything uncertain becomes a **doubt**, never
   a guess.
7. **Legal text is the accountant's** and is never machine-translated.
8. **Every change to business records is kept in the change history** (area 12). This
   replaces v1's `git log` as the audit trail.
9. **Slow is fine, waiting on a page is not.** Long work runs in the background and
   the owner is told (mail or notice) when it is ready.
10. Optional features are off until configured, and the app runs without them.

---

## Overview

| # | Area | Features | Status |
|---|---|---|---|
| 1 | Access and accounts | ACC-1 … ACC-4 | ACC-1–3 done |
| 2 | Company setup | CFG-1 … CFG-4 | |
| 3 | Reference data and translations | REF-1 … REF-5 | |
| 4 | Clients | CLI-1 … CLI-4 | |
| 5 | Invoicing | INV-1 … INV-10 | |
| 6 | The invoice document | DOC-1 … DOC-4 | |
| 7 | Sending invoices | SND-1 … SND-3 | |
| 8 | Getting paid | PAY-1 … PAY-3 | |
| 9 | Client portal | POR-1 … POR-3 | |
| 10 | Hours | HRS-1 … HRS-7 | |
| 11 | Budget and forecast | BUD-1 … BUD-9 | |
| 12 | Spending | SPD-1 … SPD-8 | |
| 13 | Record keeping | REC-1 … REC-3 | |
| 14 | Finance assistant | AST-1 … AST-3 | |
| 15 | Moving in from v1 | MIG-1 … MIG-4 | |

A suggested build order is at the end (§16).

---

## 1. Access and accounts

### ACC-1 · Owner login — **done**
GitHub login (allow-list) and magic link, built on phx.gen.auth; no passwords.
Registration is in the code but its route is off. v1 §3.

### ACC-2 · Login linking — **done**
A provider login whose verified email matches an existing account is linked only after
the account confirms by mail; declining shows a support notice. Disconnect in Settings.

### ACC-3 · Admin and public start page — **done**
Admin flag (LiveDashboard), marketing page at `/`, the app at `/dashboard`.

### ACC-4 · Open registration
**Goal**: someone new can create their own company account.
**Behaviour**: switch the registration route on; the Register button becomes active;
a new account starts with an empty company and lands in company setup (CFG-1).
Decide whether GitHub sign-up is allowed for anyone or still allow-listed.
**Done when**: the skipped registration tests run and pass; a new account sees none of
another company's data.
**Needs**: CFG-1. **Decide**: invite-only, waiting list, or open; terms and privacy text.

---

## 2. Company setup

Settings the owner gives once and changes rarely. All per tenant.

### CFG-1 · Company profile
**Goal**: the owner enters the company the invoices are issued by.
**Behaviour**: legal name, address (line1, line2, postal code, city, country), tax id,
VAT id, default currency, logo (SVG upload), second invoice language (none by
default; REF-1). Not asked at registration; set here. A settings page; validation as
v1 §4.1.
Invoices **snapshot** these values when drafted, so later edits never change a sent
document (v1 §4.3 "Snapshots").
**Done when**: profile saved and shown; incomplete profile blocks drafting with a clear
message; tenancy test.
**v1**: §4.1.

### CFG-2 · Payment details and mail signature
**Goal**: invoices show where to pay, and mails end with the owner's signature.
**Behaviour**: bank name, IBAN, BIC, optional intermediary BIC (validated: IBAN
checksum, BIC shape). Mail signature: name, title, website, phone, email.
**Done when**: saved, validated, shown in a preview card as it will print and mail.
**Needs**: CFG-1. **v1**: §4.1, §11.6 "Signature".

### CFG-3 · Work and calendar settings
**Goal**: the forecast knows how the owner works.
**Behaviour**: hourly rate, hours per workday, annual vacation days, holiday country and
optional region, first budgeting month. Defaults as v1 §14.3.
**Done when**: saved and used by a forecast stub; region list comes from REF-4.
**v1**: §14.3 (first six keys).

### CFG-4 · Mail sender settings
**Goal**: the owner chooses the addresses invoice mails and notifications use.
**Behaviour**: invoice sender (also Bcc and Reply-To), notification recipient. The
sending domain must be verified with the mail provider; show its status.
**Done when**: a test mail can be sent to the owner from the configured sender.
**Decide**: one shared sending domain for all tenants, or each tenant verifies its own.
**v1**: §11.6, §12.5, §17.5.

---

## 3. Reference data and translations

Data the documents and rules are built from. v1 kept it in code and in
`catalog/notes.json`; v2 keeps it as data so it can be reviewed and changed without a
release. **Decided 2026-12-05 (owner)**: languages, labels, countries, public holidays
and payroll law (BUD-3) are **shared** by every company and maintained by the admin;
tax notes (REF-3) and default invoice mails (REF-5) are **per company**, copied from
shared defaults when the company is set up, then edited by the company.

### REF-1 · Languages and invoice labels
**Goal**: every word printed on an invoice comes from a reviewed table, per language.
**Behaviour**: the invoice languages (de, en, fr, bg) and the label table of v1
Appendix A, including the first-invoice line text and the stamp words. An admin page
lists them side by side and allows edits.
**Second invoice language** (decided 2026-12-05, owner): v1's "Bulgarian is always the
second language" is gone. A company may name one second language in company setup
(CFG-1), default none, since most countries need none (a Bulgarian company picks bg,
for the Cyrillic text). A client may switch it off or name a different one (CLI-1);
without a client setting the company's choice applies. An invoice is bilingual only
when its client ends up with a second language, and the invoice snapshots that choice
when drafted.
**Done when**: the table is seeded from Appendix A; a missing label for an enabled
language is reported, not printed empty; the effective second language of a client is
a tested function (client setting, else company setting, else none).
**v1**: §8 "Languages", Appendix A.

### REF-2 · Countries and the EU
**Goal**: addresses, tax rules and documents know every country by code and name.
**Behaviour**: ISO country codes, names per invoice language (fixes v1's English-only
names, §20), EU membership with the VAT prefix (`EL` for Greece).
**Done when**: seeded; the tax resolver and the PDF read from it.
**v1**: §6 "Resolver", §20 "country names".

### REF-3 · Tax regimes and notes
**Goal**: the accountant's wording for zero-rated invoices is kept, versioned and
enforced.
**Behaviour**: the regimes (`domestic_standard` 20 %, `eu_b2b_reverse_charge`,
`outside_eu_place_of_supply`); per regime: citations, note text per language, mandatory
wording, VIES-reportable flag, reviewed date. An editor page. A draft snapshots the
note; editing a note never changes an existing invoice.
Per company, copied from the shared defaults at company setup.
**Done when**: shared defaults seeded from the owner's catalog; a new company gets its
own copy; validation (§7 "Catalog"); a change is in the change history with who and
when.
**Needs**: REF-1. **Decide**: domestic VAT rate per issuer country instead of a fixed
20 %. **v1**: §6.

### REF-4 · Public holidays
**Goal**: workdays exclude public holidays of the owner's country and region.
**Behaviour**: fetch from the OpenHolidays API per country, region and year, cache the
result; list countries and regions for CFG-3.
**Done when**: workdays of a month are correct for AT and BG in tests with a stubbed
API; the API being down uses the cache and says so.
**v1**: §14.5 "Workdays", §15 item 6.

### REF-5 · Default invoice mails
**Goal**: an invoice mail reads well in the client's language without per-client setup.
**Behaviour**: subject and body per language (v1 Appendix B) with the fixed placeholder
set (§11.6); an editor with a live preview filled from a sample invoice.
Per company, copied from the shared defaults at company setup.
**Done when**: shared defaults seeded; a new company gets its own copy; an unknown
placeholder or a multi-line subject is refused.
**Needs**: REF-1. **v1**: §11.6, Appendix B.

---

## 4. Clients

### CLI-1 · Client list and record
**Goal**: the owner keeps the clients they invoice.
**Behaviour**: create, edit, list. Fields as v1 §4.2: legal name, address, invoice
language, payment terms (days), contact email (unique per company), billing email
(may be shared), tax id, VAT id, and optionally a second-language setting (company
default, off, or another language; REF-1). A client number is assigned by the app. v1
had no form (hand edits); v2 needs one.
**Done when**: CRUD with validation (§7 "Recipients"); a client with invoices cannot be
deleted, only archived; tenancy test.
**Needs**: CFG-1. **v1**: §4.2, §7.

### CLI-2 · Tax regime per client
**Goal**: the owner sees at once which tax rule applies to a client and whether the
client can be invoiced at all.
**Behaviour**: the resolver of v1 §6 as a pure function of issuer country, client
country and VAT id; shown on the client page with the reason when it refuses ("EU
client without a VAT ID").
**Done when**: the resolver's table is tested case by case; refusals are shown.
**Needs**: CLI-1, REF-2, REF-3. **v1**: §6.

### CLI-3 · Client's invoice mail
**Goal**: a client who runs automations on invoice mails gets exactly the subject they
need.
**Behaviour**: optional per-client subject, body, Cc list and "attach timesheet by
default"; preview filled from the client's last invoice.
**Done when**: validated like REF-5; falls back to the language default.
**Needs**: CLI-1, REF-5. **v1**: §4.2 `invoice_mail`.

### CLI-4 · Portal access per client
**Goal**: the owner decides which clients can open their portal.
**Behaviour**: turn the portal link on or off per client; rotate the link (old links
stop working at once).
**Done when**: rotation invalidates the old link in a test.
**Needs**: CLI-1. Used by POR-1. **v1**: §4.2 `access_passkey`, §11.7.

---

## 5. Invoicing

### INV-1 · Invoice totals
**Goal**: every amount on an invoice is computed the same way, everywhere, exactly.
**Behaviour**: a pure module: item lines (quantity in hundredths × unit price), text
lines (no amount), discounts in order against the running total (percent in hundredths
of a percent, or amount), VAT per rate group with discounts split in proportion,
rounding half away from zero. v1 §5 exactly.
**Done when**: v1's two reference invoices total 4 600,00 € and 10 200,00 €; property
tests for stacked discounts and the remainder rule; a negative total is invalid.
**v1**: §5.

### INV-2 · Invoice record and numbering
**Goal**: invoices are numbered without gaps and an issued one can never change.
**Behaviour**: the invoice and its lines, discounts, tax block and doubts as tables;
snapshots of company and client; number `INV-` + ten digits, gapless per company,
drafts included, assigned safely under concurrency; status draft → issued only;
an issued invoice is write-protected in the database as well as in code.
**Done when**: two concurrent drafts get two numbers; an update to an issued invoice
fails; tenancy test.
**Needs**: INV-1, CFG-1, CLI-1. **Decide**: number format per company (prefix,
digits) or v1's fixed format. **v1**: §4.3.

### INV-3 · Invoice list
**Goal**: the owner sees every invoice and every client's standing at a glance.
**Behaviour**: year filter; clients table (total in the year, outstanding); invoices
table, newest first, with state badge (draft, issued, overdue, paid), number and title,
client, dates, total, PDF link. Actions per row as v1 §11.2, shown only when allowed.
**Done when**: filters and states shown as in v1; empty state.
**Needs**: INV-2, PAY-2. **Decide**: outstanding per client follows the year filter
or not (v1 quirk). **v1**: §11.2.

### INV-4 · New draft for a client
**Goal**: starting next month's invoice takes one click.
**Behaviour**: "New invoice" for a client continues that client's latest invoice
(title, lines, rates, discounts, currency, language), with fresh number, today's date,
due date from the terms, fresh snapshots and tax block, and nothing carried that
belongs to the old one (doubts, period, timesheet). A client's **first** invoice gets
the skeleton: one "Services" line in hours at rate 0, with a doubt asking for the rate,
which blocks issuing. Duplicate (any invoice → new draft) uses the same logic.
**Done when**: v1 §10 "new" rules each tested; refused when the client cannot be
invoiced (CLI-2).
**Needs**: INV-2, CLI-2, REF-1. **v1**: §10 "new", §11.3 "Duplicate", §12.3 "first
invoice".

### INV-5 · Draft editor
**Goal**: the owner corrects a draft quickly and safely.
**Behaviour**: title, issue date, due date; per item line description, quantity, unit,
rate, with live amounts and totals; text lines editable; add, remove and reorder lines;
discounts. Doubts listed on top; saving settles them. Two tabs editing the same draft
never overwrite each other (optimistic locking): the later save is refused and shows
the current version.
**Done when**: save validates (INV-6); stale save refused; a save without changes
records nothing.
**Needs**: INV-2, INV-6. **Decide**: whether saving really settles all doubts at once
(v1) or each doubt is ticked. **v1**: §11.3; v1 edited lines only through Ask.

### INV-6 · Invoice checks
**Goal**: an invoice that breaks a rule can never be issued.
**Behaviour**: v1 §7 per-invoice rules 3–8 as one validation run on save (lenient: the
second language may be missing) and on issue (strict): dates, totals computable, text
complete in the invoice language and, when the invoice has one, the second language
(v1 always demanded Bulgarian), regime cross-check, no VAT
on lines of a zero-rated regime, note present and containing the mandatory wording.
**Done when**: one test per rule, both modes.
**Needs**: INV-1, REF-3. **v1**: §7.

### INV-7 · Issue and delete
**Goal**: the owner turns a draft into a final invoice, or throws a draft away.
**Behaviour**: issue with a confirmation step (client, total, dates); refused while
doubts are open or strict checks fail; warns about an older open draft; from then on
write-once and the final PDF is produced (DOC-1). Delete only the latest draft number
(gapless), with confirmation.
**Done when**: v1 §11.3 "Issue" and "Delete" rules tested; both appear in the change
history.
**Needs**: INV-5, INV-6, DOC-1. **v1**: §11.3.

### INV-8 · Change a draft's client
**Goal**: a draft started for the wrong client is moved without retyping.
**Behaviour**: rebuild under the same number for another client, keeping the billed
hours and the title, as v1 §11.4 (hour units list, spread-hours doubt, dates reset).
**Done when**: v1 §11.4 cases tested.
**Needs**: INV-4. **v1**: §11.4.

### INV-9 · Second language on drafts
**Goal**: the second-language text is filled in for the owner, never invented for
legal text.
**Behaviour**: only for drafts with a second language (REF-1). Missing second-language
text of line descriptions and discount labels is translated in the background; never the tax note, title or units; a changed
line drops its old translation. The owner sees and may correct every translation.
**Done when**: runs after save; a failed translation leaves a doubt, not an empty text.
**Needs**: INV-5, REF-1. **Decide**: DeepL (v1) or the language model already in use.
**v1**: §9.

### INV-10 · Change a draft in words
**Goal**: the owner describes a change ("split the hours over two lines") instead of
editing fields.
**Behaviour**: one instruction up to 2000 characters; the model sees only the editable
part (v1 §11.5 lists exactly what) and returns it whole; code rebuilds the lines,
keeps translations of unchanged lines, may drop doubts but never adds one; the result
goes through the same checks and locking as a save. Runs in the background.
**Done when**: the model cannot change client, number, tax or rates (tests with a
stubbed model trying to).
**Needs**: INV-5. **v1**: §11.5.

---

## 6. The invoice document

### DOC-1 · Invoice PDF
**Goal**: an invoice looks the same, correct and complete, every time.
**Behaviour**: A4, one layout for every language; labels in the invoice language, or
"primary / second language" when the invoice has a second language:
header (logo, company, title, number), parties with amount due, lines table (VAT column
only when a rate is not zero), text lines, totals, tax note, payment card, formats of
v1 §8 "Formats". Single-page invoices in this feature.
**Done when**: a rendered PDF of each reference invoice matches a reviewed snapshot;
rendering runs in the background and never blocks a page.
**Needs**: INV-1, REF-1, REF-2, CFG-2. **Decide**: rendering engine (headless Chrome
as in v1, or Typst); the currency symbol follows the invoice currency (v1 quirk: always
€); print the invoice title or not. **v1**: §8.

### DOC-2 · Long invoices
**Goal**: an invoice with many lines reads well across pages.
**Behaviour**: running header on pages 2 and later (small logo, company, title, number,
column headings); a row never splits; on bilingual invoices the second-language text
inline when short, below when long.
**Done when**: a 60-line test invoice renders correctly over three pages.
**Needs**: DOC-1. **v1**: §8 "What the PDF contains", "Languages".

### DOC-3 · Draft and paid copies
**Goal**: a draft can never be mistaken for an invoice, and a paid invoice shows it.
**Behaviour**: draft PDF with the diagonal watermark, re-rendered when its printed
content changes; the issued PDF is stored once and never re-rendered; the paid copy
with the stamp and payment date, produced when a payment is recorded.
**Done when**: the issued file's checksum never changes after issue (test); a content
change makes a new draft PDF, a non-printing change does not.
**Needs**: DOC-1, PAY-1. **Decide**: stamp and watermark words in the invoice languages
instead of v1's fixed trio. **v1**: §8 "Three artifacts".

### DOC-4 · Document storage
**Goal**: every PDF and mailed timesheet is kept safely and served only to who may see
it.
**Behaviour**: files in object storage, per tenant; served through the app after an
access check, never by a public URL; issued PDFs kept forever, timesheets for a set
time.
**Done when**: another tenant gets "not found" for a file id it guesses.
**Decide**: provider (Fly Tigris or S3) and retention per kind. **v1**: §2 "What the app
writes".

---

## 7. Sending invoices

### SND-1 · Send preview
**Goal**: the owner sees exactly what the client will receive.
**Behaviour**: from, to, cc, bcc, reply-to, subject, HTML body with signature card,
plain-text twin, the PDF; built from the client's template or the language default;
placeholders filled by code. Only an issued invoice whose PDF is ready.
**Done when**: preview matches the mail SND-2 sends (same function).
**Needs**: DOC-1, CLI-3, REF-5, CFG-2, CFG-4. **v1**: §11.6.

### SND-2 · Send and sent record
**Goal**: an invoice goes out only on the owner's click, exactly as reviewed.
**Behaviour**: Send posts what was shown; if the mail would differ now, it is refused.
Optional timesheet attachment (HRS-3; nothing is sent if it cannot be fetched). Sending again
needs an explicit tick. Each send is recorded with time, sender, recipients, subject,
attachments and the PDF checksum.
**Done when**: v1 §11.6 rules tested with the mailer stubbed.
**Needs**: SND-1. **v1**: §11.6.

### SND-3 · Owner notifications
**Goal**: the owner learns by mail when a draft or an invoice is ready, instead of
waiting on a page.
**Behaviour**: "preview ready" with the draft PDF when a draft's printed content is new
or changed; "ready to send" with the final PDF after issue, until it is sent; each once
per version.
**Done when**: no duplicate mails across restarts; a non-printing change sends nothing.
**Needs**: DOC-3, SND-2. **v1**: §12.5.

---

## 8. Getting paid

### PAY-1 · Record a payment
**Goal**: the owner marks an invoice paid in the app (v1 needed a hand edit).
**Behaviour**: payment date and optional note on an issued invoice; undo; produces the
paid copy (DOC-3).
**Done when**: only issued invoices; one payment per invoice; in the change history.
**Needs**: INV-7. **Decide**: partial payments (v1: not built). **v1**: §4.4.

### PAY-2 · Invoice states and outstanding
**Goal**: the owner knows what is open, overdue and paid.
**Behaviour**: derived states draft, issued, overdue, paid; outstanding per client and
in total.
**Done when**: v1 §4.7 table tested with a fixed "today".
**Needs**: PAY-1. **v1**: §4.7.

### PAY-3 · When an invoice counts as income
**Goal**: the forecast books each invoice in the right month.
**Behaviour**: by default the month after it fell due; a per-invoice override to
another month, never earlier than its due month.
**Done when**: v1 §4.5 rules tested.
**Needs**: INV-2. **v1**: §4.5.

---

## 9. Client portal

A client sees their own issued invoices and nothing else. This is the first time a
person outside the tenant sees tenant data, so the access rule is its own feature.

### POR-1 · Portal link
**Goal**: a client opens a private page with their invoices from a link.
**Behaviour**: `/portal/<token>`: client name, issued invoices only (number, dates,
total, paid or issued, never "overdue"), newest first, links to the right PDF;
standalone page, `noindex`, follows dark mode.
**Done when**: a token of client A never shows client B or a draft; a rotated token
fails.
**Needs**: CLI-4, PAY-2, DOC-4. **v1**: §11.7.

### POR-2 · Client login by email
**Goal**: a client can sign in with their contact address instead of keeping a link.
**Behaviour**: a magic link to a client contact address opens a client session that
can reach only that client's portal.
**Done when**: a client session gets "not found" on every owner page and every other
client's portal.
**Needs**: POR-1. **Decide**: whether a client session is a separate kind of login
from owner accounts (recommended). **v1**: §3 "Email login", §11.7.

### POR-3 · Client documents
**Goal**: a client downloads only their own invoices.
**Behaviour**: the issued PDF, and the paid copy while paid. Never a draft, never
another client's.
**Done when**: access tests for every combination.
**Needs**: POR-1, DOC-3. **v1**: §11.7.

---

## 10. Hours

Timesheets move into the app: the owner records their hours here, the app produces the
monthly timesheet, and the invoice is drafted from it. In v1 hours came from Toggl and
from sheets the client mailed (v1 §12, §14.7). Both stay as imports (decided
2026-12-05): Toggl as a regular import (HRS-6), mailed sheets as an optional path that
may be dropped after testing (HRS-7).

### HRS-1 · Time entries
**Goal**: the owner records the hours they work, per client, every day.
**Behaviour**: an entry has date, client, hours (hundredths), short description,
billable or not, and optionally a project. Quick entry for today; edit and delete;
an entry an issued invoice covers is locked.
**Done when**: CRUD with validation; a locked entry cannot change; tenancy test.
**Needs**: CLI-1. **Decide**: projects with their own rates, or one rate per client
taken from the last invoice.

### HRS-2 · Monthly timesheet
**Goal**: the owner sees and closes a client's month.
**Behaviour**: per client and month: the entries by day, the total, billable and not;
"month complete" closes it for invoicing (reopen while not invoiced). Months with
entries but not complete are flagged.
**Done when**: totals tested; a complete month cannot get new entries until reopened.
**Needs**: HRS-1.

### HRS-3 · Timesheet document
**Goal**: the client receives a clean timesheet with their invoice.
**Behaviour**: a PDF per client and month in the client's language (labels from
REF-1): company, client, period, entries, total; stored with the invoice (DOC-4) and
attachable when sending (SND-2).
**Done when**: snapshot test of the document; the stored copy never changes once its
invoice is issued.
**Needs**: HRS-2, DOC-1, DOC-4. **Decide**: whether the client must confirm or sign the
timesheet before the invoice goes out.

### HRS-4 · Draft from a timesheet
**Goal**: a completed month becomes a draft invoice in one click.
**Behaviour**: continue the client's last invoice (INV-4); a single billed line takes
the month's billable hours; several lines are filled by code from the entries
(by project or description, as configured), never by a model; the invoice records the
period it covers. The owner gets the preview mail (SND-3).
**Done when**: hours on the draft equal the timesheet's total (test); doubts when lines
cannot be matched.
**Needs**: HRS-2, INV-4. **v1**: §12.3 (the same continuation rules, now from in-app
hours).

### HRS-5 · Hours an invoice covers
**Goal**: the owner and the forecast know which hours are invoiced and which are not.
**Behaviour**: an invoice links its timesheet period, so covered hours are exact (v1
guessed a "coverage frontier" from issue dates, v1 §14.5); not-yet-invoiced hours per
client and month.
**Done when**: invoiced and open hours tested across month ends and partial periods.
**Needs**: HRS-4.

### HRS-6 · Toggl import
**Goal**: hours tracked in Toggl reach the app regularly, without retyping.
**Behaviour**: Toggl Track or Toggl 2.0 credentials per tenant (stored encrypted);
map Toggl clients to clients; import billable entries as time entries (quarter-hour
rounding as v1), idempotent, on a regular schedule and on demand; the full history on
first connect; quota handling. Imported entries are marked with their source; an entry
edited in the app is not overwritten by the next import.
**Done when**: re-import adds nothing; an edited entry survives a re-import;
stubbed-API tests.
**Needs**: HRS-1. **Decide**: schedule (e.g. hourly while the app runs) and whether
deleted Toggl entries are removed here. **v1**: §14.3, §14.7, §15.

### HRS-7 · Client timesheets by mail (optional, on probation)
**Goal**: a client who insists on their own signed sheet can still send it.
**Behaviour**: v1 §12 as three features when needed: mail intake (signed, checked,
allowed senders), reading the stated total with a model (doubts, never guesses), and a
draft from it.
**Kept as an optional import (decided 2026-12-05), on probation**: the owner tests it
and may drop it later. Build it last in its area, behind a per-company switch, and
split it into HRS-7a/b/c before building. **v1**: §12.

---

## 11. Budget and forecast

### BUD-1 · Budget categories
**Goal**: the owner plans monthly costs in groups, for the company and privately.
**Behaviour**: groups (company or private) with categories in the four shapes
(recurring, one-off, bounded, stepped), minimal amount, per-month overrides, note and
link; v1 had only a JSON file, v2 needs an editor.
**Done when**: v1 §14.2 budget rules enforced; the planned amount of a category for
any month is a tested pure function.
**Needs**: CFG-3. **v1**: §14.1 `budget.json`, §14.2.

### BUD-2 · Vacations and workdays
**Goal**: planned time off and holidays reduce the forecast.
**Behaviour**: planned vacations (from, until, reason; no overlaps); workdays = Monday
to Friday minus public holidays (REF-4); the flat annual allowance with planned days
taken out of it.
**Done when**: v1 §14.5 "Vacations" rules tested.
**Needs**: CFG-3, REF-4. **v1**: §14.1 `vacations`, §14.5.

### BUD-3 · Payroll law
**Goal**: the salary calculation uses the law in force each month.
**Behaviour**: dated entries (minimum wage, employer and employee contribution bands
with minimum base, income tax bands); each states only what changed; marginal bands.
A timeline view of what is in force from when (v1 `/info` "Finance rules over time").
Shared per country, maintained by the admin (decided 2026-12-05); a company uses its
country's law.
**Done when**: carry-forward and band maths tested; no built-in defaults.
**v1**: §14.3 `legislation`, §15 item 2.

### BUD-4 · Salary decisions
**Goal**: the owner chooses how much salary to take, and from when.
**Behaviour**: dated decisions: full, minimum, fixed amount, none (v1 §14.3).
**Done when**: modes tested, including "fixed is never below the minimum wage".
**Needs**: BUD-3. **v1**: §14.3 `salary`.

### BUD-5 · Income per month
**Goal**: the owner sees which invoices fund which month.
**Behaviour**: issued invoices at their grand total in their income month (PAY-3).
**Done when**: tested with overrides and year boundaries.
**Needs**: PAY-3. **v1**: §14.5 "Invoiced income".

### BUD-6 · Estimates for work not invoiced yet
**Goal**: recent months are not forecast at zero just because their invoices are not
out yet.
**Behaviour**: for income month M, the work of month M − 2: recorded billable hours no
invoice covers yet (at the client's rate), plus workdays ahead without entries × hours
per day × rate, minus planned vacation; non-billable hours left out.
**Done when**: v1 §14.5 "Estimates" tested with a fixed "today".
**Needs**: BUD-2, BUD-5, HRS-5. **v1**: §14.5.

### BUD-7 · Salary cascade
**Goal**: the owner sees what is left personally after company costs, payroll and tax.
**Behaviour**: per month, a closed system: available = income − company costs; gross
by salary mode; employer and employee contributions; income tax; net income. A year is
its months summed.
**Done when**: v1 §14.6 formulas tested with the owner's real law entries; the heading
names the configured country (v1 quirk: always "Bulgaria").
**Needs**: BUD-1, BUD-4, BUD-5. **v1**: §14.6.

### BUD-8 · Month and year view
**Goal**: one page answers "how does this month (year) look?".
**Behaviour**: navigation (month/year, previous/next, pickers, today); Income panel
(invoiced, recorded but not invoiced, expected); the cascade with collapsible groups (upcoming,
override, price-change marks); Summary (net income, private costs, balance); holidays
aside. Prints cleanly; works on phones.
**Done when**: LiveView tests for both views and the empty state.
**Needs**: BUD-6, BUD-7. **v1**: §14.4. **Decide**: drop the name "Rolling budget"
(nothing rolls any more).

### BUD-9 · Minimal mode
**Goal**: "what if we cut to the bone this month?"
**Behaviour**: a switch replacing each category's amount by its minimal amount, per
browser.
**Done when**: toggle tested; actuals unaffected.
**Needs**: BUD-8. **v1**: §14.4 "Minimal mode".

---

## 12. Spending

### SPD-1 · Bank accounts and balances
**Goal**: the owner records month-end balances of company and private accounts.
**Behaviour**: accounts (name, company or private); readings as of a month's last day,
one per month, never overwritten (corrections are new readings).
**Done when**: v1 §14.2 accounts rules enforced.
**v1**: §14.1 `accounts.json`.

### SPD-2 · Statement upload and reading
**Goal**: the owner drops bank statements and the app reads every line.
**Behaviour**: several files at once (CSV, text, PDF, photos, up to 8 MB); reading in
the background with states pending → reading → read or failed → imported; retry;
delete. Model rules of v1 §13 (sign, booking date, verbatim description, unsure →
untracked, nothing invented).
**Done when**: stubbed-model tests; unfinished reads resume after a restart.
**Needs**: SPD-1, BUD-1. **v1**: §13.

### SPD-3 · Review and import
**Goal**: the owner corrects the model's guesses and books the lines.
**Behaviour**: every read line with date, description, amount, account and a category
choice (or untracked); import is idempotent (re-uploading imports nothing new); a
statement over a month boundary books into both months.
**Done when**: idempotency tested, including two genuinely identical lines on one day
(v1 quirk: they collapsed into one).
**Needs**: SPD-2. **v1**: §13 "Rules for the commit".

### SPD-4 · Transaction decisions
**Goal**: every bank line has exactly one decision, and the owner can change it.
**Behaviour**: category, ignored (with reason), untracked (with note), or split into
parts that sum to the line; change a decision later in the app (v1 needed an agent or
a hand edit).
**Done when**: v1 §14.2 actuals rules enforced; changes in the change history.
**Needs**: SPD-3. **v1**: §14.1 "transaction".

### SPD-5 · Recorded data is protected
**Goal**: booked transactions are never lost or silently altered.
**Behaviour**: removing a transaction or changing its date, amount or account needs a
reason, kept in the change history.
**Done when**: such a change without a reason is refused.
**Needs**: SPD-4, REC-1. **v1**: §14.2 "Guard".

### SPD-6 · Planned against actual
**Goal**: the month view shows where spending differs from the plan.
**Behaviour**: an Actual column beside Planned for months with bookings; marks under,
over, unbudgeted, mistimed; tolerance max(€20, 5 %); "not in this month's plan"; actuals
never change a planned figure; balance uses actual private spending for past months.
**Done when**: v1 §14.4 "Planned against actual" rules tested, including the pin that
actuals never change the cascade.
**Needs**: SPD-4, BUD-8. **v1**: §14.4.

### SPD-7 · Spending page
**Goal**: the owner checks a month's bank lines in one place.
**Behaviour**: balances in force, last booking per account, untracked cash, per
category its lines with plan and actual, lines outside the plan, ignored lines with
reasons. The only page that shows bank descriptions.
**Done when**: LiveView test; readers without the right see no bank detail (area 13).
**Needs**: SPD-6. **v1**: §14.4 "The spending page".

### SPD-8 · Yours today and still to come
**Goal**: the owner sees at a glance what money is theirs today, and what is still to
come this year: spend what you have, plan what's coming. These are the product's
headline figures (the start page sells them). The name "free cash" is dropped
(decided 2026-12-05): it reads as if the owner could not count, while the point is
that the system is complicated.
**Behaviour**: *yours today* = company bank balance in force − income tax and social
contributions set aside (owed for months already earned, not yet paid) − planned
company costs still due until month end. VAT is not subtracted. Beneath it, *still to
come* lists, until year end, issued invoices not yet paid and the expected income of
work not invoiced yet (BUD-6); it is never added into *yours today*. Each part is
shown, so the owner can follow the sums; both are the first thing on `/dashboard`.
**Done when**: pure functions compute both from balances, the cascade, the budget and
the estimates, tested with a fixed "today" (mid-month, month end, year end, no balance
reading yet); LiveView test of the dashboard card; a second tenant's figures never
mix in.
**Needs**: SPD-1, BUD-1, BUD-6, BUD-7, PAY-3. **Decide**: from which month taxes count as "set
aside" (paid-through date per tax, or a fixed lag); whether private accounts ever
count.

---

## 13. Record keeping

### REC-1 · Change history
**Goal**: every change to business records can be traced: who, when, what before and
after.
**Behaviour**: an append-only history per tenant for invoices, clients, payments,
company settings, budget, bookings; shown on each record ("History") and as a list.
Replaces v1's git log and commit messages (Appendix C).
**Done when**: every write path of the features above records an entry (a shared
helper plus a test per context).
**Build early**: the features above depend on it for their "in the change history"
checks.

### REC-2 · Shared read access
**Goal**: the owner lets their accountant (or a partner) look, without letting them
change anything.
**Behaviour**: invite by email with parts: finance, accounting (business view: no
private ledger, no balance), invoicing; the reader signs in by magic link and sees only
the granted parts of that one company, read-only; revoke; last sign-in shown.
**Done when**: a reader can never write; parts enforced on every page and file; revoke
ends access at once (v1: up to 30 days).
**Needs**: the areas it opens. **v1**: §3 "Roles", "What each part sees".

### REC-3 · Export
**Goal**: the owner can take all their data out at any time.
**Behaviour**: one archive with every record as JSON and every PDF; v1's git repo gave
this for free.
**Done when**: an export of the sample company re-imports with MIG-1–4.
**Needs**: MIG-1.

---

## 14. Finance assistant

### AST-1 · Assistant access tokens
**Goal**: the owner lets an AI assistant read their numbers, and can take that back.
**Behaviour**: create, name and revoke tokens per tenant; a token reads only its own
company; last use shown.
**Done when**: a token of company A gets "not found" for everything of company B.
**v1**: §16 (one global token; v2 per tenant).

### AST-2 · Assistant tools (MCP)
**Goal**: the assistant answers questions from recorded data.
**Behaviour**: the six read tools of v1 §16 over MCP: budget categories, budget,
actuals, transaction search, accounts, invoices. Read-only.
**Done when**: one test per tool, including limits and errors.
**Needs**: AST-1 and the data each tool reads. **Decide**: whether v2 adds write tools
now that there is no git review step (v1 removed them on purpose). **v1**: §16.

### AST-3 · Assistant REST API
**Goal**: the same reads over plain HTTP, plus invoice PDFs.
**Behaviour**: v1 §16 REST routes and error shape.
**Done when**: parity tests with AST-2.
**Needs**: AST-2. **v1**: §16.

---

## 15. Moving in from v1

The owner's real data lives in the v1 data repo. It moves once, completely, and the
result is checked against v1's own numbers.

### MIG-1 · Import company, clients and invoices
**Goal**: every client and invoice of v1 exists in v2, unchanged.
**Behaviour**: read a checkout of the v1 data repo: `issuer.json`, `recipients/`,
`invoices/`, the catalog; keep numbers, snapshots and texts as they are.
**Done when**: every imported invoice's totals equal v1's; numbers stay gapless.
**Needs**: INV-2, CLI-1, REF-3.

### MIG-2 · Import issued PDFs
**Goal**: invoices already sent keep their exact PDF.
**Behaviour**: issued and paid PDFs from `build/` stored as they are (byte for byte),
never re-rendered.
**Needs**: MIG-1, DOC-4.

### MIG-3 · Import payments and income months
**Behaviour**: `paid-invoices.json`, `usable-invoices.json`.
**Needs**: MIG-1, PAY-1, PAY-3.

### MIG-4 · Import finance data
**Behaviour**: `budget.json` (keeping category ids), `accounts.json`, `actuals/`,
`config.json` (work settings, law, salary), converting decimal euros to cents. Past
hours come from Toggl through HRS-6's first import.
**Done when**: v2's month view for three sample months equals v1's.
**Needs**: BUD-1, BUD-3, BUD-4, SPD-1, SPD-4.

---

## 16. Suggested build order

Ordered so that each step gives the owner something usable.

1. **Foundations used by everything**: REC-1, CFG-1, CFG-2, REF-1, REF-2, REF-3.
2. **Invoicing without documents**: CLI-1, CLI-2, INV-1, INV-2, INV-3, INV-4, INV-6,
   INV-5.
3. **The document and issuing**: DOC-4, DOC-1, DOC-2, DOC-3, INV-7.
4. **Move in**: MIG-1, MIG-2, then PAY-1, PAY-2, PAY-3, MIG-3. From here v2 can
   replace v1 for invoicing.
5. **Sending**: CFG-4, REF-5, CLI-3, SND-1, SND-2, SND-3.
6. **Clients**: CLI-4, POR-1, POR-3, POR-2.
7. **Timesheets in the app**: HRS-1, HRS-2, HRS-3, HRS-4, HRS-5, then INV-8, INV-9,
   INV-10, HRS-6; HRS-7 last (on probation).
8. **Forecast**: CFG-3, REF-4, BUD-1, BUD-2, BUD-3, BUD-4, BUD-5, BUD-6, BUD-7, BUD-8,
   BUD-9.
9. **Spending**: SPD-1, SPD-8 (the headline figures, as early as its needs allow), SPD-2, SPD-3, SPD-4, SPD-5, SPD-6, SPD-7, MIG-4.
10. **Sharing and the assistant**: REC-2, AST-1, AST-2, AST-3, REC-3.
11. **Open to others**: ACC-4.

## 17. Not planned

Carried over from v1 §19 unless a feature above takes it up: credit notes and
annulment (decide with the accountant before the first one is needed), partial
payments, private (non-business) clients, VIES checks and VAT reports, statistics and
charts, an in-app chat, Toggl webhooks, live Toggl reads for the forecast (the
forecast uses in-app hours, Toggl's included through HRS-6), carried balances, dividends, the director's
loan, target balances.
