# Changelog

All notable changes to PocketCFO are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and from 1.0.0 on this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Before 1.0.0 a minor bump was used for breaking changes as well; those are marked **Breaking** below.

## [Unreleased]

## [7.3.1] - 2026-12-31

### Fixed

- On an invoice with a discount, the amount and its currency sign stay on one line, and the Bulgarian label sits on its own line below the original.

## [7.3.0] - 2026-12-04

### Added

- Once an issued invoice's final PDF is live, the owner gets a "ready to send" mail with that PDF attached and the link to its send page; nothing goes to the client until Send is pressed there.

### Fixed

- An invoice that reuses the number of one deleted after it was sent no longer counts as sent: its send page no longer asks to "send it again", and it gets its ready-to-send mail.

## [7.2.0] - 2026-12-04

### Added

- A mail with the draft PDF attached once a draft's preview is live: for a new draft, and again for each change the PDF shows. It goes to `INBOUND_NOTIFY_EMAIL` only, with the client, hours, total, open doubts and the draft's link.

### Changed

- A timesheet drafted from a mail no longer sends an immediate "drafted" note; the preview mail with the PDF is the one notice. A sheet that could not be drafted is still reported at once.

## [7.1.3] - 2026-12-04

### Fixed

- A draft page locked during a deploy now opens by itself once the deploy is live, even when a refresh lands while the app restarts; before, it could get stuck on the hosting's error page.

## [7.1.2] - 2026-12-04

### Changed

- The draft page's Ask box spans the full width under the invoice, with one row of
  buttons below it: Ask on the left; Save, Issue… and a red Delete draft… on the right.
- Ask redirects to the draft page after it posts, so a reload shows the page instead of
  sending the instruction again. The model's answer shows once.

## [7.1.1] - 2026-12-04

### Fixed

- Ask on the draft page takes the unsaved edits in the form along: the model starts from
  them, and they are committed together with its change, or on their own when it
  changes nothing. Before, Ask sent only the instruction, and the hand edits were lost.
  The Ask box now sits below the form, so Enter in a field still saves.

## [7.1.0] - 2026-12-04

### Added

- The draft page's chat sees the timesheet the draft was made from (kept from the mail
  for 30 days), so an instruction like "add the expenses from the sheet" can work. It is
  told plainly when there is no sheet, or when it can no longer be read.

### Changed

- The draft page locks while the data repo has commits the app has not deployed yet:
  the chat, Save, Issue, the Client dropdown and Delete are disabled, a note says the
  data pipeline is still working, and the page reloads itself until the deploy is live.
  Before, anything written in that window met a draft the pipeline had changed again,
  and was refused and lost.

### Fixed

- An instruction the chat answers with "I changed nothing" commits nothing. Before, the
  model could still return the draft with a small difference (a unit filled in), and
  that difference was committed under a message saying nothing changed.

## [7.0.2] - 2026-12-04

### Removed

- The Docker image no longer contains chromium. The web app never used it, since PDFs
  are rendered by `pocket-cfo-ctl render` in the data repo's CI, which installs its own
  Chrome. The image is about half a gigabyte smaller, so a deploy after a release is
  quicker. `render` run inside the container now fails with "no chrome binary found".

## [7.0.1] - 2026-12-04

### Fixed

- A draft for a client who writes in a language the note catalog has no wording for (a
  French client, say) takes the tax note in that language from the client's last
  invoice, instead of being committed without one and failing the data repo's CI. A
  draft whose note still lacks its language is refused before it is committed, naming
  the catalog entry that needs it.

## [7.0.0] - 2026-12-04

### Changed

- **Breaking:** every client is a business. `is_business` is no longer required in a
  recipient file, and where it is still present (older files, issued invoices'
  snapshots) it must be `true`, so a private client can no longer be entered.

### Fixed

- The timesheet reader only proposes a client that can be invoiced, and the draft page's
  Client dropdown shows the others disabled, with the reason.
- A Bulgarian client can be invoiced: a domestic invoice charges 20% VAT and prints no
  tax note, so the note catalog needs no `domestic_standard` entry. `validate` rejects a
  domestic invoice that carries a note.

## [6.1.0] - 2026-12-04

### Added

- The draft page shows and saves each line's unit, so an expense can be a line of
  quantity 1 in "Stk." beside the hours. The draft chat now gives such a line a unit
  that is not an hour unit.
- A timesheet for a client with no invoice yet is drafted instead of refused: one line of
  the sheet's hours at a rate of 0, under the client's tax regime, with a doubt asking for
  the rate, which blocks issuing until it is settled.
- A timesheet that names no client clearly is drafted for the closest client instead
  of being refused, with a doubt saying so; the doubt blocks issuing until the client
  is confirmed or changed.
- The draft page has a Client dropdown: choosing another client rebuilds the draft under
  the same number from that client's last invoice, with the same hours and title.

### Fixed

- The mail placeholder `{hours}` counts only lines billed in hours (every line when an
  invoice names no units); an expense line no longer adds its quantity to it.
- The timesheet reader no longer takes the contractor's own name (the issuer's legal
  name or the signature's name) as the client; a sheet that names no company now says
  "the sheet names no client".

## [6.0.0] - 2026-12-04

### Added

- Invoice mails end with a signature card (name, role, website, phone, email beside a
  dark-blue bar), taken from a new optional `mail_signature` in `issuer.json`. They now
  go out as HTML with a plain-text twin, and the send page previews the HTML version.
- A `{title_words}` placeholder for mail templates: the invoice title with its "/"
  dropped, so "ORF / Dezember 2026" reads "ORF Dezember 2026".
- A timesheet that arrived by mail can go out with its invoice: the draft records where
  the mail is kept in S3 (a new optional `timesheet` in the invoice), the draft page
  links the sheet, and the send page offers "attach the timesheet" until the stored mail
  expires after 30 days. A client's `invoice_mail` can set `attach_timesheet: true` to
  have it ticked by default.

### Removed

- **Breaking:** the uploads page no longer takes timesheets; forward them to
  pocket-cfo's mail address instead. Only a mailed sheet is kept where it can be attached to the invoice mail. The
  page still lists the sheets that arrived by mail and takes statements as before.

## [5.8.2] - 2026-12-03

### Fixed

- A draft issued or deleted in the data repo loses its edit, issue and delete buttons
  on the invoice list at once, marked "not deployed yet", instead of offering them until
  the data pipeline has deployed.

## [5.8.1] - 2026-12-03

### Fixed

- The PDF renderer no longer prints a page that has not finished loading. When paged.js
  was absent it printed after five seconds regardless, which on a slow machine could
  produce a blank PDF; for an issued invoice that blank PDF would have been final.
- The "deleted" and "issued" notices on the invoice list show once, right after the
  action, instead of coming back on every reload of the address the action left behind.

## [5.8.0] - 2026-12-03

### Added

- The invoice list says when the data repo has commits the deployment does not show
  yet, until the data pipeline has deployed them.

## [5.7.0] - 2026-12-03

### Added

- A draft can be issued from the invoice list or its draft page, after a confirmation
  step that shows the client, total and dates; a draft with open doubts is refused.

## [5.6.0] - 2026-12-03

### Added

- The latest invoice, while it is a draft, can be deleted from the invoice list or its
  draft page, after a confirmation step; the deletion is committed to the data repo.
  Earlier drafts show the delete button greyed out, since invoice numbers stay gapless.
- Any invoice can be duplicated from the invoice list into a new draft with the next
  number, dated today; it opens on the draft's page, ready for the form or an
  instruction.

### Changed

- The invoice list shows each invoice on two lines (number and title, then client,
  dates, payment and PDF state), with edit, send and delete as icon buttons at the
  right instead of text links.

## [5.5.0] - 2026-12-03

### Added

- An invoice may carry `doubts`, the reader's open questions about a draft; `validate`
  refuses an issued invoice that still has them.
- A draft invoice has its own edit page, `/invoicing/drafts/INV-…` (admins; linked as
  "edit…" from the invoice list). It reads the draft fresh from the data repo, shows its
  doubts, and saving the form (title, dates, lines, hours, rate) commits the change and
  settles the doubts. A draft that changed in the repo since the page was opened is
  never overwritten.
- The draft's page takes a written instruction for what the form cannot do ("add a
  line for travel costs, 1 × 240", "split the hours"): the model rewrites the draft's
  title, dates and lines, the result is validated and committed with the instruction
  in the commit message. Client, number, currency, language and tax stay locked.

### Changed

- A timesheet, uploaded or mailed, is committed as a draft invoice at once, with
  anything unclear written into the draft's `doubts` instead of held back on a page of
  its own; the owner's note links the draft's edit page. Nothing about the sheet is kept
  in the app: the uploads page lists sheets being read from memory and then links their
  draft or says why there is none.
- A sheet for an unknown client, or for a client without an invoice yet, is not drafted;
  the note says why.

### Removed

- The timesheet conversation page (`/uploads/{id}` with its answer, say, draft and
  confirm actions); the draft's edit page replaces it.

### Fixed

- `scripts/setup-inbound-mail.sh` refuses empty values, accepts the app's IAM user as an
  ARN, keeps its answers in `~/.local/state` instead of the repository, and treats the
  Gmail filter stage as optional.

## [5.4.0] - 2026-12-03

### Added

- Timesheets by mail: with `INBOUND_SNS_TOPIC_ARN` and `INBOUND_SENDERS` set, a mail
  forwarded to pocket-cfo's own address (Amazon SES receiving → S3 → SNS →
  `POST /inbound/ses`) has its timesheet attachments read like an upload. A sheet with
  nothing left to settle is committed as a draft at once; either way the owner gets one
  mail saying which invoice was drafted or what needs them, with a link to the page.
  Only SNS-signed messages for that topic and mail that passes SPF, spam and virus checks
  from a listed sender are read. Unfinished uploads are picked up again when the app
  starts. `scripts/setup-inbound-mail.sh` walks through the AWS, DNS and Gmail setup.
- "Send to client": with `INVOICE_FROM_EMAIL` set, an administrator sends an issued
  invoice from a preview page at `/invoicing/send/{number}`: to the billing address,
  with the client's `invoice_mail` subject and body, the PDF attached, and the sender in
  Bcc and as Reply-To. Nothing goes out without the click, a stale PDF is never offered,
  and sending an invoice a second time has to be asked for.

## [5.3.0] - 2026-12-03

### Added

- A recipient can carry a `billing_email` beside its contact `email`. The invoicing
  dashboard shows it under the contact address. It falls back to `email` when absent and
  never logs in to the client portal.
- A recipient can carry an `invoice_mail` template (subject, body, cc) with the
  placeholders `{number}`, `{title}`, `{issue_date}`, `{due_date}`, `{total}`,
  `{currency}` and `{hours}`; `validate` rejects any other. `pocket-cfo-ctl mail
  <INV-number>` prints an issued invoice's email as JSON — to the billing address, the
  template filled in, the PDF's path — and exits 3 while the PDF is not rendered yet.
- `pocket-cfo-ctl new <recipient>` writes the next draft invoice for a client, continued
  from its most recent invoice, with the next number, today's dates and fresh snapshots.
- The uploads page takes timesheets: a client's PDF, Excel (.xlsx) or photographed hour
  sheet is read into client, period and total hours, shown on its own page with every
  doubt the reading raised. Only the sheet's total is billed; its individual lines are not
  read.
- A read timesheet opens a short conversation on its page: the app starts a draft from
  the client's last invoice, asks how to settle what is unclear, and you answer by
  clicking an option or typing. Every doubt must be checked by you, and the model can
  change only the title and the lines' descriptions and hours, never a rate.
- The timesheet page has three parts: what was read from the sheet at the top; the
  conversation in the middle; and the proposed invoice at the bottom, where everything
  you fill in or correct lives in one form: the client, the title, the dates, the hours
  and the rates, with the totals worked out.
- Confirming a settled timesheet commits its draft to `data/invoices/` in the data repo,
  numbered after what the repo already holds; a number taken in the meantime moves the
  draft to the next one and asks you to confirm again. The pipeline translates and
  renders it like a hand-written draft.

## [5.2.2] - 2026-12-01

### Removed

- The Expected total row: the Income row below it already shows the same figure.

### Fixed

- Stylesheets are revalidated on every page load, so a release's styling shows without a hard refresh.

## [5.2.1] - 2026-12-01

### Changed

- Planned vacation rows in the Expected section are set smaller, in italics and indented, so they read as details under the expected income.

### Fixed

- The Expected section no longer shows a `0 h × 75` line when no workday is left in the period (for example on the last day of a month once it is tracked).

## [5.2.0] - 2026-12-01

### Added

- Planned vacations in `budget.json`: a `vacations` list of `from`, optional `until` (a single day when left out) and a `reason`. `pocket-cfo-ctl validate` refuses a vacation without a reason, an `until` before its `from`, and overlapping vacations.
- The Expected section lists each planned vacation still ahead with its dates, reason and the income it costs (its workdays, without weekends and public holidays, at the standard rate). In the year view these days come out of the flat `annualVacationDays` allowance instead of being deducted on top of it.
- A planned vacation also lowers the estimated invoice for the month it falls in, and so the Personal income and funding balance two months later.

### Fixed

- On the last day of a month the balance no longer treats the month as finished: it keeps weighing planned expenses until the next month starts.

## [5.1.0] - 2026-11-22

### Removed

- The Tracked column in the invoicing page's Recipients table (Toggl work not yet invoiced) — the finance tracker already shows that work as estimated income.

## [5.0.0] - 2026-10-30

### Changed

- Invoice PDFs render through a local headless Chromium instead of the api2pdf
  cloud service: invoice data no longer leaves the machine (or sits in a
  third-party file store) on its way to PDF. The container image ships
  chromium; `pocket-cfo-ctl render` finds it on the PATH, overridable with
  `CHROMIUM_BIN`.

### Removed

- **Breaking:** the `API2PDF_KEY` setting is no longer read — rendering needs
  a local chromium, which the image ships.

## [4.11.4] - 2026-10-21

### Fixed
- The finance page's Income panel no longer lists the estimated invoices for the months it covers — a worked month's estimate (October's work showing on December's page) already appears as a grey row under Company income in the rolling budget, so the Income panel keeps to hour tracking alone: covered, tracked and expected hours.

## [4.11.3] - 2026-10-21

### Changed
- State-changing requests marked cross-site by `Sec-Fetch-Site`/`Origin` are no longer refused: the guard rejected legitimate same-site Reload clicks behind the deployment's proxy topology, and SameSite=Lax alone is the documented CSRF posture again.
- The income panel's estimate rows and the funding cascade's invoice/estimate rows no longer carry the "income this month" notes — when invoiced work lands as money is client-dependent, and a fixed sentence cannot say it truthfully.

### Fixed
- Reload worked for nobody, not even the owner: the cross-site guard refused the POST outright (above).

## [4.11.2] - 2026-10-21

### Changed
- `/refresh` (the Reload button and cache eviction) is the owner's now: every read-only login gets 403, since each eviction burns the Toggl quota everyone shares. The Reload button disappears from their pages too.

## [4.11.1] - 2026-10-21

### Changed
- `/refresh` (the Reload button and cache eviction) is the owner's now: every read-only login gets 403, since each eviction burns the Toggl quota everyone shares. The Reload button disappears from their pages too.
- State-changing requests (POST/PUT/PATCH/DELETE) are refused when the browser marks them cross-site — `Sec-Fetch-Site`, with the `Origin` header as fallback — closing SameSite=Lax's fresh-cookie grace window for `/refresh`, the uploads actions and `/toggl/reset`.
- `pocket-cfo-ctl validate` requires every recipient to carry an email address, and that no two recipients share one: the client's email login resolves their portal by that address.

### Fixed
- **Invoice PDF URLs now require the invoicing part.** `/invoicing/invoices/{file}` checked only that a session was authenticated, so a parts-less client login or a finance/accounting-only viewer could fetch any recipient's invoice PDF by typing the URL — found by the Kimi K3 security review, now gated and pinned by tests.
- The finance page's month selector no longer marks untracked-cash months for the accountant's login (the private-cash hint was the one spot the HidePrivate gate missed).

## [4.11.0] - 2026-10-21

### Changed
- State-changing requests (POST/PUT/PATCH/DELETE) are refused when the browser marks them cross-site — `Sec-Fetch-Site`, with the `Origin` header as fallback — closing SameSite=Lax's fresh-cookie grace window for `/refresh`, the uploads actions and `/toggl/reset`.
- `pocket-cfo-ctl validate` requires every recipient to carry an email address, and that no two recipients share one: the client's email login resolves their portal by that address.

### Fixed
- **Invoice PDF URLs now require the invoicing part.** `/invoicing/invoices/{file}` checked only that a session was authenticated, so a parts-less client login or a finance/accounting-only viewer could fetch any recipient's invoice PDF by typing the URL — found by the Kimi K3 security review, now gated and pinned by tests.
- The finance page's month selector no longer marks untracked-cash months for the accountant's login (the private-cash hint was the one spot the HidePrivate gate missed).

### Added
- The email login *is* the client's verification: a recipient logging in with their own address lands on `/invoicing/client`, which the session itself opens — no passkey in any URL, and recipients without a passkey get their portal through the login alone. The passkey link keeps working unchanged beside it, and a client who also carries `users.json` parts keeps them — same session, only the landing page differs.

## [4.10.0] - 2026-10-20

### Added
- A new `accounting` part for `users.json` logins: the accountant sees the finance page's business half — company income and expenses, the salary cascade, social contributions and tax, the income panel — plus the invoicing page, but none of the private spending: no private expense ledger, no mistimed notes naming private categories, no Summary balance, and the spending page stays owner-only.

## [4.9.0] - 2026-10-20

### Added
- The info page lists every user from the login list with when they last logged in and whether a session is still active — persisted in STATE_DIR so it survives restarts, in memory only without one.
- A new `accounting` part for `users.json` logins: the accountant sees the finance page's business half — company income and expenses, the salary cascade, social contributions and tax, the income panel — plus the invoicing page, but none of the private spending: no private expense ledger, no mistimed notes naming private categories, no Summary balance, and the spending page stays owner-only.

## [4.8.0] - 2026-10-20

### Changed
- Viewer logins (read-only, finance part) keep seeing the finance page's categories but nothing clicks through to the transaction detail: the spending page stays owner-only and the page renders no detail links for them.
- The month's bottom line — Net income, Total private expenses, Balance — sits in its own card titled Summary, after the Rolling budget panel instead of at its foot.
- On the invoicing page the Recipients column is just "Tracked" now, and the Invoices table rations its width properly: the four date columns are alike, while the invoice, recipient and total columns share what is left.
- Amounts on the web pages carry no currency symbol any more — every figure shown is euro, and an invoice's own currency stays in the PDF where it belongs — so a future invoice in GBP, CHF or USD needs no € on the dashboard either.

## [4.7.0] - 2026-10-20

### Changed
- The finance panel closes on a summary box instead of "Available to spend": Net income, Total private expenses, and a Balance (green when positive, red when negative). A closed month's balance subtracts the private expenses actually imported; the current and future months subtract the plan.
- The bank's own readings from accounts.json no longer appear on the finance page at all — account name, figure and read date live on the spending page only.
- The income panel reads top to bottom as billing state: **Invoiced** — tracked hours an issued invoice already covers, struck through, with a mid-month coverage frontier splitting the row into its covered and open halves — **Tracked** — what no invoice reaches yet — and **Expected** — the workdays projection plus the estimated invoices whose income month the page covers, which until now showed only in the funding cascade. The Income total keeps only what no invoice reaches.
- **A default invoice without `tracking_until` now bills the month before it was issued** — a November invoice covers through October 31 — unless it is issued on that month's last day, when it covers that month. Previously the default reached through the end of the issue month, silently swallowing the issue month's tracked work.
- The invoicing page shows each invoice's effective "Tracks until" day — the written-down `tracking_until` or the one the coverage rule computes — and the Recipients table gains a "Tracked, not invoiced" column: per client, the money of Toggl-tracked work no issued invoice reaches yet, fetched with the usual best-effort patience and dash-ed when Toggl hasn't answered.

### Fixed
- An estimate no longer dies because one client's invoice covers the month whole: when a worked month's tracked hours split across clients and only some are invoiced through the month's end, the billed hours drop out but the still-unbilled workdays stay projected for the client that is not.

## [4.6.1] - 2026-10-19

### Fixed
- The invoicing page's Recipients table column "Total (frame)" is labelled just "Total".

## [4.6.0] - 2026-10-13

### Added
- **An invoice can carry a `tracking_until` date.** The optional field names the day the invoice's coverage of Toggl trackings ends, up to and including it — the clean separation for clients charged more often than monthly. Absent means the invoice covers everything up to the end of its issue month. `pocket-cfo-ctl validate` accepts it as a date.
- **`togglIgnoredClientIds` in config.json.** A Toggl client id on the list — the own company's, or any client that will never be invoiced — has its hours excluded from income and estimates.
- **The dashboard shows the estimates and the linkage.** The company-income rows carry the estimated invoices as grey rows — "estimate for October 2026, income this month, until the invoice arrives" — with no PDF link, next to the real ones. The tracked-work rows mark a project whose Toggl client no recipient links ("no recipient linked") or that is on the ignore list ("not invoiced"), and the panel's Income total no longer counts work an issued invoice already covers.

### Changed
- **Company income estimates the months no invoice covers yet.** A worked month whose invoice does not exist yet contributes an estimated invoice to the salary cascade — the tracked hours plus the expected workdays the client's invoices do not already cover, landing as income two months after the work, where the real invoice will land once the hours are in. With Toggl unreachable the estimates drop and the real invoices alone remain, with the usual error note.

## [4.5.0] - 2026-10-13

### Removed
- **The in-app chat is gone.** It returns later as a standalone app; until then
  `/chat` is a 404, the menu no longer offers it, and the `openai-go` dependency
  moved with the model client rather than leaving with it. `CHAT_DIR` is no longer
  read; existing chats under the old directory are simply abandoned, and `/info` no
  longer counts or purges them.

### Added
- **An uploads page (`/uploads`, administrators only)** — send in several CSV exports,
  PDF statements or photos of payment confirmations at once; each is stored in an inbox
  under `<STATE_DIR>/uploads` (or `UPLOADS_DIR`) and parsed in the background by an
  OpenAI-compatible model (the chat's client, now in `internal/llm`, configured with the
  same `OPENAI_*` variables). Lines the model cannot classify are staged as untracked;
  the page renders every staged transaction with a category dropdown before anything is
  written, and confirming merges them into `data/actuals/<month>.json` in the data repo
  via the GitHub Contents API (needs `GITHUB_DATA_TOKEN`), deduplicating by the schema's
  deterministic account+date+amount+description id so re-uploading the same statement
  changes nothing. A statement spanning a month boundary commits as two month files.
  `/info` counts the inbox and can purge it.

### Fixed
- **The Last entry table on the spending page starts each account at the beginning of the line again.** The section borrowed the coverage grid's four-column tracks with only two cells per row, so CSS auto-placement put the first account into the header row's third column and the rest drifted from there. It now declares its own two-column layout, and on a phone the date — the one thing the table exists to show — stays visible beside its account instead of the accounts scattering across both columns.

## [4.4.1] - 2026-10-13

### Fixed
- **Issued invoices stay current across template changes.** The staleness badge re-derived each issued invoice's HTML from the *current* template and compared it to a hash recorded when the PDF was rendered — so every template release flagged every issued invoice stale forever, with no way back that didn't violate write-once. Issued PDFs are now pinned in the manifest to their own bytes (an immutability check: the badge turns stale only if the stored PDF file itself changes); drafts keep the HTML comparison, since they re-render on every run. Manifest entries written by earlier versions load as before and are migrated to PDF pins by the next `pocket-cfo-ctl render`, without touching any PDF.

## [4.4.0] - 2026-10-13

### Changed
- **Column headers repeat on continuation pages again — but only while the table continues.** The header row sits at the top of every page that still carries line items (aligned to the natural column widths), and a page holding only the payment card is headed by the strip alone. The fix behind it: a text line renders as a full-width block between table segments, because paged.js cannot split a table row that carries a colspan — the split failed silently and the whole table jumped to the next page.
- **The invoicing page's recipient table sorts case-insensitively by name** ("acme GmbH" beside "Acme AG", not after every capital letter), with the recipient number as tie-break.

## [4.3.0] - 2026-10-13

### Added
- **Lines can be pure text.** `"type": "text"` on a line renders its description as prose spanning the whole table width — an explanation or a headline between the billed positions — and it carries no amounts at all: quantity, unit, unit_price and vat_rate must not be set on one (`pocket-cfo-ctl validate` refuses it). It keeps its place in the line order and contributes nothing to the totals.

### Changed
- **Continuation pages breathe.** The running header on page 2+ is the strip only — the column-header row that shared it is gone, so the strip sits ~1cm from the paper edge with a clear margin below it, and a final page that holds only the payment card is no longer topped by column labels for a table that has ended. The line-items table is back to its natural column widths.

## [4.2.0] - 2026-10-13

### Added
- **Invoices print a letterhead on continuation pages.** Page 2 and onward of a PDF carry a slim running header — logo, issuer, invoice number — above the repeated column headers, and every page gets real top and bottom margins (previously continuation pages ran into the paper edge). The pagination is done by paged.js; if its script cannot load, printing falls back to native Chrome with the same margins and no strip.

## [4.1.0] - 2026-10-13

### Added
- **The month an invoice counts as income can be written down per invoice.** `data/usable-invoices.json` overrides the default (the month after the invoice fell due) — an early-paying client, a December invoice booked in January. Only written-down overrides live there; the file staying empty is the ordinary case, and `pocket-cfo-ctl validate` refuses an override for a draft, an unknown number, or a month before the invoice was due.
- **Invoice line descriptions take a small formatting subset.** A newline is a line break, `**bold**` and `*italic*` are emphasis, and consecutive lines starting with `- ` render as a bullet list — in the PDF and the client portal. The text is escaped before the formatting pass, so nothing but those shapes can be produced.

### Changed
- **`HERMES_API_TOKEN` is now `AGENT_API_TOKEN`, and the agent-facing docs are `docs/AGENT-API.md`.** The surface was never Hermes-specific — any AI client speaks it — so the name no longer pretends otherwise. Same contract, same routes, one rename; unset means the routes are not registered, exactly as before.

## [4.0.0] - 2026-10-13

### Changed
- **The chat is a finance Q&A.** Its system prompt is rewritten for the read-only surface: grounded answers from the tools, no statement loop, no staging language, and the Changes rail is gone from the page.
- **Breaking: a month's company income is what its invoices brought in.** Company income for a month is the invoices that fell due the month before — no Toggl estimate, no two-month funding shift, and the "(from …)" and "Income (for …)" period links leave the dashboard. Toggl still tracks the hours themselves; it no longer prices the budget.
- **Breaking: the payroll cascade is month-local.** What a full salary can afford is simply the month's company income minus its company expenses; nothing carried in, and the month closes at zero. A reserve, when wanted, is an ordinary company expense category in budget.json — on need, like any other spend.
- **Breaking: nothing carries forward.** The roll-forward, the private opening balance and the Balance rows are gone. "Available to spend" is the month's net income less its planned private expenses, with the bank's own month-end reading beside it when one is in force; the company balance block leaves the page, and accounts.json readings are shown for their own month only.
- **Breaking: the agent API is read-only.** Every write tool is gone — add_transactions, edit_transactions, record_account_balance, move_planned_expense, schedule_amount_change, save_draft_invoice, issue_invoice, set_invoice_paid and write_data_file — along with five reads that served them (get_reconciliation_status, get_finance_config, get_invoice_document, read_data_file, derive_transaction_ids). Six read tools remain. Data changes happen in the data repo, committed via git; the in-app chat becomes a read-only Q&A, and its staging machinery (pending changes, apply/discard/revert) is removed.
- **Breaking: coverage is gone from actuals.** The `coverage` array leaves the schema, validation, get_actuals and every status that gated on it; the spending page shows only the last entry date per account.

### Removed
- **Breaking: targetBalance is gone.** The config block, the held-at-minimum-until-reached salary logic, and the target rows on /info are removed; a config.json still carrying a `targetBalance` block is refused with a pointer to the change.

## [3.0.0] - 2026-10-13

### Removed
- **Breaking: Dividends are gone, with both of their taxes.** The `dividends` array in `budget.json`, the `companyProfitTax` and `dividendTax` schedules in config.json's legislation, and every dividend row on the dashboard and the agent API are removed — the machinery existed to serve exceptional owner payouts, and the app refocuses on budgeting. A config.json entry still naming either tax is refused with a pointer to the removal; a budget.json carrying `dividends` fails validation.
- **Breaking: Movement markers on statement lines are gone.** `salary_transfer`, `owner_draw`, `dividend_payout`, `owner_contribution`, `corporate_tax` and `dividend_tax` no longer exist: an actuals line carrying a `movement` fails validation, the spending page lists such a line among the ordinary not-budget expenses, `search_transactions` loses `only_movements`, and the "Money movement" row leaves the dashboard. A transfer between the company and its owner is now just an `ignored` line with a reason.
- **Breaking: The director's loan and the company-worth figure are gone.** The `director_loan` block in `accounts.json` (any leftover entry fails validation), the `get_director_loan` tool, the `GET /api/director-loan/{month}` route, the `kind: director_loan` row in `list_accounts` and the whole loan ledger on the dashboard — including "The company is worth" — are removed. What the company holds in the bank is the only company figure again.

  **Upgrade order matters:** clean the data repo first — drop the `dividends` array from budget.json, any `movement` fields from the actuals, the `director_loan` block from accounts.json, and the `companyProfitTax` / `dividendTax` entries from config.json's legislation — then deploy; every validator refuses these rather than ignoring them.

## [2.0.0] - 2026-09-05

Previewed as 2.0.0-rc.1 to 2.0.0-rc.4. The feature that defines 2.0 is the in-app chat: reconciling bank statements in a conversation inside Pocket CFO, with every write staged for approval, instead of driving an external agent against the API.

### Added
- A **Chat** tab, for admins only, where a bank statement is uploaded and reconciled in a conversation with a model behind any OpenAI-compatible endpoint. The conversation fills the screen with the composer pinned at the bottom — a full-width box, an Attach button with removable file chips, Enter to send — and the Changes rail sits beside it on a wide screen and below it on a phone. The transcript tells logs from answers: the model's reasoning, tool calls and results are gray, collapsed lines between your message and the answer, which is a white card with light formatting. Several chats per user, kept on the server so they survive a reload or a redeploy; a chat can be closed, and `/info` counts the stored chats and can delete them all. Present only when `OPENAI_API_KEY` is set.
- Every write the model proposes is **staged**, not committed: the Changes rail shows it as a pending change — a file edit as its diff — and you approve them together, one commit per touched file however many tool calls produced it, or discard one by one. Every applied change has a **Revert** button that commits the previous content back, or removes a file the change created.
- A turn runs on the server until it finishes: the page follows it over a live event stream and picks it up again after a reload or a tab switch, the composer is disabled meanwhile, and the completion is streamed from the provider so a reasoning model may take as long as it needs — only an endpoint that sends nothing for three minutes is given up on.
- The chat asks instead of assuming: an `ask_user` tool ends the turn with a question card — clickable options and, where sensible, a free-text field — and the answer resumes the turn.
- `read_data_file` and `write_data_file` (MCP, `GET`/`PUT /api/files/{name}`, chat) serve `budget.json`, `accounts.json` and `config.json` whole, for what the narrower tools cannot express — a moved dividend, a new category or account, a new dated rule. A write must pass the file's own validation, becomes one commit with the reason as its message, and reports the diff.
- `derive_transaction_ids` (MCP) and `POST /api/actuals/ids` (REST) hand an agent the stable id of every statement line — a short hash of account, date, amount and description, suffixed `-2`, `-3` for identical lines in one call — so ids are computed by the app rather than by the agent, and a re-imported statement still dedups line for line.
- `OPENAI_API_KEY`, `OPENAI_MODEL`, `OPENAI_BASE_URL` and `OPENAI_EXTRA_BODY` configure the chat: any OpenAI-compatible endpoint, the model passed through verbatim (an OpenRouter preset works), and a JSON object merged into every request for provider-specific fields such as OpenRouter's zero-data-retention routing. The key alone is enough to boot: an unset model falls back to `gpt-5` (`openai/gpt-5` on OpenRouter) with a log line.
- Release candidates: a tag such as `v2.0.0-rc.1` publishes the image under its own tag and `:next` — never `:latest` — is marked pre-release on GitHub, and does not notify the data repo, so a test deployment can follow `:next` while production stays on stable tags. The `release-it` skill cuts and later promotes them.

### Changed
- `STATE_DIR` is the one writable directory the app keeps between restarts — `cache/` for Toggl, `chat/` for the chats — set to `/var/data/pocketcfo` by the image, so a deployment mounts one volume there and sets nothing else. `TOGGL_CACHE_DIR` stays as an override, so an existing deployment keeps working; `CHAT_DIR` overrides the chat half.

## [1.0.1] - 2026-09-04

### Fixed

- The year view's Income row no longer claims a shifted period such as "March 2026 –
  February 2027". A year's income is January to December of that year; only the month
  pages say which month their income funds.

## [1.0.0] - 2026-09-03

The first stable release. Nothing changes in the application beyond the two points below;
1.0.0 marks the switch to strict semantic versioning: from here a breaking change bumps the
major version.

### Added
- This changelog, covering every release since 0.1.0.

### Removed
- The per-endpoint header log lines introduced in 0.35.3. They established that neither Toggl API sends quota headers; the client still reads them should they ever appear.

## [0.35.3] - 2026-09-03

### Added
- The log notes the first answer of every Toggl endpoint with its status, header names and any quota-, rate-limit-, retry- or service-level-looking header values, to find out whether any call states the hourly quota.

## [0.35.2] - 2026-09-03

### Fixed
- The cache statistics on `/info` state the year in every timestamp.
- A remaining-quota count that arrives without a reset header still counts for the default hour instead of being discarded.
- The quota row on `/info` appears only once Toggl has actually reported a quota or answered 402; Toggl Track never does, so it no longer shows "not reported yet" forever.

## [0.35.1] - 2026-09-03

### Added
- The Toggl cache directory carries a `VERSION` marker. A release whose cache format differs deletes the old cache files there (top-level `.json` files only) on its first start and begins afresh.

## [0.35.0] - 2026-09-03

### Added
- `/info` shows cache statistics per Toggl backend: months cached and stale, the span of their fetch times, entries in memory, serves from cache, fetches and failures, HTTP requests and retries, the last fetch, fetches in flight and breakers open, the hourly quota, and the snapshot file with its size and write time.

## [0.34.0] - 2026-09-03

### Added
- The Toggl cache survives a restart when `TOGGL_CACHE_DIR` is set: months, projects and rate timelines are written to one JSON file per backend and read back on start, so a Fly machine waking from auto-stop serves the last hours at once.
- `/info` can reset the Toggl cache, in memory and on disk (`POST /toggl/reset`, admin-only).
- The Toggl client respects the hourly request quota: a 402 closes the backend until the reset instead of counting as a failure, the last good hours are served meanwhile, and the finance page says when hours refresh again.

### Changed
- Tracked hours are cached per calendar month instead of per year. A fetch covers one contiguous run of stale months in a single request; the background refresh asks only for the current month (and the previous month through the 7th), older months are refetched every 42 hours or on Reload, and a Reload of a month refetches that month alone.
- Month bounds follow the process location, so a day starts at local midnight on both APIs.
- `TOGGL_REFRESH_INTERVAL` no longer needs raising on Toggl's Free plan; the default fits every plan.

## [0.33.0] - 2026-09-03

### Changed
- The web app no longer reads `API2PDF_KEY`; only `pocket-cfo-ctl render` needs it.
- The Toggl 2.0 panel on `/info` stops guessing at the organization and workspace ids and says where to read them.

### Fixed
- The info page no longer quotes Toggl's expected 403 under the organization id, and shows a question mark for an id it cannot find.

## [0.32.4] - 2026-09-03

### Fixed
- One rules card is open at a time on `/info`, reset to the server's choice on load.
- The Toggl 2.0 client asks for 50 entries per page by default.

## [0.32.3] - 2026-09-03

### Fixed
- The Toggl 2.0 client shrinks its page size when Toggl refuses it.

## [0.32.2] - 2026-09-03

### Fixed
- The rules timeline opens only the current card and marks salary and target like the rest.

## [0.32.1] - 2026-09-03

### Fixed
- A Toggl 2.0 key alone boots, and `/info` finds the ids it needs.

## [0.32.0] - 2026-09-03

### Added
- Toggl 2.0 (focus.toggl.com) as a second source of tracked hours, configured with `TOGGL2_API_KEY`, `TOGGL2_ORGANIZATION_ID` and `TOGGL2_WORKSPACE_ID`.
- `TOGGL_MODE` selects Toggl Track, Toggl 2.0 or both; `both` adds the two APIs' hours together for a migration without live sync.
- The Toggl client remembers a rejected key, and the finance page warns when the key is rejected or about to expire (`TOGGL2_API_KEY_EXPIRES_AT`).
- The info page's configuration table names every setting the process reads, and shows a timeline of the dated finance rules.

### Fixed
- An unset `TOGGL_MODE` stays on Toggl Track when both credential sets exist.

## [0.31.2] - 2026-09-02

### Fixed
- A draft upload can never change an invoice's state.

## [0.31.1] - 2026-09-02

### Fixed
- The runtime image ships `catalog/notes.json`.

## [0.31.0] - 2026-09-02

### Added
- Draft invoices through the agent API: save, issue, read the document and download PDFs, as REST routes and as the MCP tools `get_invoice_document`, `save_draft_invoice` and `issue_invoice`.

### Fixed
- Inserting a number member into a created draft includes the quoted key.

## [0.30.0] - 2026-08-31

### Added
- `list_invoices` and `set_invoice_paid` on REST and MCP; recording a payment is idempotent in both directions.

## [0.29.2] - 2026-08-25

### Fixed
- An out-of-window budget category is not shown unless money moves on it.

## [0.29.1] - 2026-08-24

### Fixed
- Hour unit and compact format align in the Expected and Income rows.

## [0.29.0] - 2026-08-24

### Added
- Budget categories can step their amount at given months; a stepped category pays its in-force amount every month and the page points at the month its price moves.
- `schedule_amount_change` rewrites one category's step list, as an MCP tool and a REST route; the read surface carries the whole `amount_changes` list.

## [0.28.1] - 2026-08-24

### Fixed
- GitHub login sessions stay valid for 30 days.

## [0.28.0] - 2026-08-24

### Added
- Budget categories take a from/until window; a recurring category counts only inside it, and an ended or not-yet-started category is shown as such.

### Fixed
- An ended category stays in the year view it contributed to.
- A bounded recurring category is kept out of the one-off paths of the agent API.

## [0.27.2] - 2026-08-18

### Fixed
- The Content Security Policy blocked every script on the page; the scripts moved out of the page.
- Both directions of the director's loan are called a loan.

## [0.27.1] - 2026-08-18

### Fixed
- **Breaking** for the render pipeline: api2pdf ignores `outputBinary`, so the PDF is taken either way.

## [0.27.0] - 2026-08-17

### Added
- The header says which build this is and which data it is reading (`DATA_UPDATED_AT`, `DATA_COMMIT`).

## [0.26.0] - 2026-08-17

The release that worked through an external code review (1 critical, 7 high, 17 medium, 41 low findings; the review and the verdict on it are in `REVIEW.md`).

### Added
- The two parties decide the tax regime, and a consumer has none.
- JSON is checked against the schema itself, not against what the generator emitted.
- The business rules of §4.3 as pure functions, enforced by `pocket-cfo-ctl validate`, which CI now runs.

### Changed
- **Breaking:** there are two environments, `prod` and `development`; anything else refuses to boot.

### Fixed
- A discount only ever takes money off, and a zero subtotal splits nothing.
- A check that could not run says so instead of printing OK; the validators hold the rules the loader happened to catch.
- The rendered PDF comes back in the response, not from a link anyone can follow; a corrected payment date reaches the paid PDF; a logo is an SVG from the static directory and nowhere else.
- A half-edited draft does not take the invoicing page down.
- A month before every reading still has no balance.
- The login form stops answering faster for addresses that exist.
- The REST surface honours the filters `HERMES.md` tells the agent to use.

## [0.25.0] - 2026-08-17

### Fixed
- **Breaking:** a draw is money the owner has, and Available to spend says so.

## [0.24.0] - 2026-08-17

### Added
- The page says what the company is worth; cash and worth are two figures.
- The loan is declared to the agent, and sizes the dividend that clears it.

### Fixed
- **Breaking:** a declared dividend is not cash leaving the company; an owner draw is what takes the money out.

## [0.23.0] - 2026-08-17

### Added
- Company profit tax and dividend tax as dated legislation.
- A dividend can be planned in `budget.json`; it reaches net income and the company's close, and is charged before the salary.
- A statement line can say it moved money between you and the company; marked transfers get their own section.
- `accounts.json` can state what the company owes its owner; the director's loan accrues and is shown after the balance.
- The agent can write the movement marker and read the rates, the dividends and the loan.
- Untracked cash says which account it left.

## [0.22.0] - 2026-08-13

### Added
- Every imported month shows what the bank saw, not just the plan.

### Fixed
- **Breaking:** a balance reading that does not close its month is refused everywhere.

## [0.21.0] - 2026-08-13

### Added
- An account balance can be recorded through the agent API, and only at a month end; a balance just committed answers reads before it deploys.

## [0.20.1] - 2026-08-13

### Changed
- The dashboard shows an account as a name and a figure.

## [0.20.0] - 2026-08-13

### Added
- An account keeps every balance reading, not just the last.
- A closed month rolls forward on the bank, not the plan; the opening balance says where it came from.
- The running month shows what is spent beside what is planned.

## [0.19.0] - 2026-08-13

### Added
- A month can pay a fixed gross salary.
- The company balance carries and funds payroll; `targetBalance` holds the salary back until the company is funded, and the page says so when a target has no balance to measure.
- Untracked cash leads the spending page.

### Changed
- **Breaking:** an account in `accounts.json` says which pot it is, `company` or `private`.

## [0.18.0] - 2026-08-13

### Added
- The finance page says what rate was actually charged, not a blended one.
- A month pays a full salary, the minimum, or none.
- A configurable month where budgeting begins (`startMonth`).
- A committed month reads back through the agent API before the deploy lands.

### Changed
- **Breaking:** an MCP tool result is an object, never a bare array.
- Documentation rewritten around running your own data repo.

### Removed
- **Breaking:** the PDF signing step that never signed anything.

### Fixed
- The year view is legible on a phone.

## [0.17.0] - 2026-08-12

### Added
- Untracked is a third disposition for recorded cash not decided yet; the spending page shows it and marks the months that have it.
- `add_transactions` files each line by its own date; `edit_transactions` re-attributes recorded lines in a batch.

### Removed
- **Breaking:** `put_actuals` is retired; removal is no longer an operation of the agent API.
- The minimum-salary shortfall note.

### Fixed
- A rate nobody wrote down is not a rate.

## [0.16.0] - 2026-08-12

### Changed
- **Breaking:** contributions are per-party marginal bands, and a ceiling is a band.

## [0.15.0] - 2026-08-12

### Added
- A statutory minimum wage, enforced from the month employment began.
- One dated block for every payroll figure a legislature moves.

### Changed
- **Breaking:** every government figure lives in `legislation`, and nowhere else.

### Fixed
- A failed avatar falls back to the initials it was meant to show.

## [0.14.5] - 2026-08-12

### Fixed
- The dashboard ledger declares its columns too; row rules end together; login returns you where you were.

## [0.14.4] - 2026-08-12

### Fixed
- The phone layout rules were dead, and there are fewer of them now.

## [0.14.3] - 2026-08-12

### Fixed
- A phone-shaped spending page, and one less navigation.

## [0.14.2] - 2026-08-12

### Fixed
- Dates read day-first, as they do everywhere else.

## [0.14.1] - 2026-08-12

### Fixed
- The spending page is one grid with declared column widths, so its columns stop moving.

## [0.14.0] - 2026-08-12

### Added
- One statement line can pay for more than one thing.

## [0.13.3] - 2026-08-12

### Fixed
- The copy control never worked, and is now an icon.

## [0.13.2] - 2026-08-12

### Fixed
- The expense ledgers read as expenses again.

## [0.13.1] - 2026-08-12

### Added
- A tolerance band for actual spending; off-plan reads as weight, not colour; unplanned spending always flags, and a group carries its worst row.

## [0.13.0] - 2026-08-12

### Added
- The Hermes agent API: a read service and REST API, a write that commits a reconciled month through the GitHub Contents API, and a fix for a mistimed one-off; the same service exposed as MCP tools at `/mcp`.
- Per-month planned figures from the budget.
- Spending is a page of its own, quieter, with a copy link per transaction; the menu carries the month you are reading.

### Fixed
- Five gaps an external review found in the Hermes API.
- The group header aligns with the rows it totals; print titles for the invoicing and info pages; the copy link says it needs a secure context.

## [0.12.0] - 2026-08-12

### Added
- Actual spending recorded per month (`data/actuals/YYYY-MM.json`), shown beside the plan with mistimed one-offs flagged, an admin-only drill-down behind the figures, and a CLI check that refuses to let recorded spending vanish.

### Changed
- **Breaking:** every budget category has a stable id.
- The budget figures are named what they are: planned, not spent.
- Static files are served from `/static/{file}`, and spending sits under the month.

## [0.11.0] - 2026-08-11

### Added
- Toggl is refreshed in the background instead of on the request; a pending Income panel renders instead of holding the request.
- `data/paid-invoices.json`, and `invoices extract-paid`, the one-time migration off the old shape.

### Changed
- **Breaking:** payment moves out of the invoice into `paid-invoices.json`.
- Schema-generated Go types are no longer checked in; `go generate` produces them.

### Removed
- **Breaking:** annulment, until there is a real one to model.

### Fixed
- The last good Toggl figures are served when a refresh fails; Toggl has its own HTTP client with retries for transient failures; fetches are single-flighted and a failing key backs off.
- The stale badge judges the archived original and skips drafts.
- The `pocket-cfo-ctl` tests pass on Windows.

## [0.10.0] - 2026-08-07

### Added
- Avatar and icon logout, a segmented period toggle, tighter tables on phones.

## [0.9.0] - 2026-08-07

### Changed
- One content width, one header, and a responsive invoice table.

## [0.8.1] - 2026-08-07

### Fixed
- Negative money rows render red instead of green.

## [0.8.0] - 2026-08-07

### Added
- An Available to spend row; the opening balance moves next to net income.

## [0.7.2] - 2026-08-07

### Changed
- A quieter login page: an outlined GitHub button, email login as a link.

## [0.7.1] - 2026-08-07

### Fixed
- The login page never offered email login.

## [0.7.0] - 2026-08-07

### Changed
- Invoices belong to the budget panel, not the Income panel.

## [0.6.2] - 2026-08-07

### Fixed
- A stale balance nags; it no longer refuses to compute.

## [0.6.1] - 2026-08-07

### Added
- A nag when the account balance has not been read in 40 or more days.

## [0.6.0] - 2026-08-07

### Added
- Account balances; Expected is dropped for elapsed months.

### Fixed
- Every numeric api2pdf field is formatted on `/info`, not just the balance.

## [0.5.3] - 2026-08-07

### Added
- Masked configuration on `/info`; logged-out visitors are redirected to login.

## [0.5.2] - 2026-08-07

### Changed
- The site header is one real shared component.

### Fixed
- `pocket-cfo-data` is notified only after the release binaries are uploaded.

## [0.5.1] - 2026-08-07

Re-tag of 0.5.0 with no changes.

## [0.5.0] - 2026-08-07

### Changed
- Finance, Invoicing and Info share one layout.

### Removed
- `API_PASSWORD` and the `GET /api/net-income/...` JSON API.

## [0.4.1] - 2026-08-07

### Fixed
- Email login never worked for finance-only users.

## [0.4.0] - 2026-08-07

### Added
- The admin-only `/info` diagnostics page; the holiday country is configurable.
- Toggl client ids are fetched per project, with Workspaces and Clients diagnostics; invoice numbers link to their PDF in the Income panel.

### Changed
- **Breaking:** `tracking_project_id` becomes `tracking_client_id` in the recipient schema; invoiced income is keyed by Toggl client.
- `cmd/invoicectl` becomes `cmd/pocket-cfo-ctl`; the exposed configuration surface shrinks to `DATA_DIR` and a flat web layout.

### Fixed
- Invoice suppression resolves via the Toggl client, not the raw project id.
- Invoiced income is no longer double-shifted in the funding and Balance calculation.
- Invoices for unlinked recipients are no longer silently dropped.

## [0.3.1] - 2026-08-07

Re-tag of 0.3.0 with no changes.

## [0.3.0] - 2026-08-07

### Added
- A release notifies `pocket-cfo-data`.

### Changed
- Internal restructuring: the view, main and budget code split into named units; consistent error style with JSON error responses; broad test coverage for the web handlers.

## [0.2.0] - 2026-08-07

### Added
- Standalone release binaries, cross-compiled and attached to the GitHub Release.

## [0.1.1] - 2026-08-07

### Changed
- Skills live in `.agents/skills`, with `.claude/skills` a symlink to it.

## [0.1.0] - 2026-08-07

### Added
- PocketCFO: the finance tracker and the invoicing tool as one application, shipped as one Docker image with both executables, `pocketcfo` and `pocket-cfo-ctl`.
- Releases are cut from a human-confirmed proposal by the `release-it` skill instead of release-please.

### Fixed
- A zero-month recurring category previews its next occurrence.
- Leftover Invoicer branding and the `GITHUB_REPO` bug from the merge; the finance tracker's GitHub login link pointed at a nonexistent route.

[Unreleased]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.3.1...HEAD
[7.3.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.3.0...v7.3.1
[7.3.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.2.0...v7.3.0
[7.2.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.1.3...v7.2.0
[7.1.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.1.2...v7.1.3
[7.1.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.1.1...v7.1.2
[7.1.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.1.0...v7.1.1
[7.1.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.0.2...v7.1.0
[7.0.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.0.1...v7.0.2
[7.0.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v7.0.0...v7.0.1
[7.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v6.1.0...v7.0.0
[6.1.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v6.0.0...v6.1.0
[6.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.8.2...v6.0.0
[5.8.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.8.1...v5.8.2
[5.8.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.8.0...v5.8.1
[5.8.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.7.0...v5.8.0
[5.7.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.6.0...v5.7.0
[5.6.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.5.0...v5.6.0
[5.5.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.4.0...v5.5.0
[5.4.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.3.0...v5.4.0
[5.3.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.2.2...v5.3.0
[5.2.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.2.1...v5.2.2
[5.2.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.2.0...v5.2.1
[5.2.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.1.0...v5.2.0
[5.1.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v5.0.0...v5.1.0
[5.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.11.4...v5.0.0
[4.11.4]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.11.3...v4.11.4
[4.11.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.11.2...v4.11.3
[4.11.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.11.1...v4.11.2
[4.11.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.11.0...v4.11.1
[4.11.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.10.0...v4.11.0
[4.10.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.9.0...v4.10.0
[4.9.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.8.0...v4.9.0
[4.8.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.7.0...v4.8.0
[4.7.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.6.1...v4.7.0
[4.6.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.6.0...v4.6.1
[4.6.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.5.0...v4.6.0
[4.5.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.4.1...v4.5.0
[4.4.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.4.0...v4.4.1
[4.4.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.3.0...v4.4.0
[4.3.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.2.0...v4.3.0
[4.2.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.1.0...v4.2.0
[4.1.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v4.0.0...v4.1.0
[4.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v3.0.0...v4.0.0
[3.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v2.0.0...v3.0.0
[2.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v1.0.1...v2.0.0
[1.0.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.35.3...v1.0.0
[0.35.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.35.2...v0.35.3
[0.35.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.35.1...v0.35.2
[0.35.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.35.0...v0.35.1
[0.35.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.32.4...v0.33.0
[0.32.4]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.32.3...v0.32.4
[0.32.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.32.2...v0.32.3
[0.32.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.32.1...v0.32.2
[0.32.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.32.0...v0.32.1
[0.32.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.31.2...v0.32.0
[0.31.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.31.1...v0.31.2
[0.31.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.31.0...v0.31.1
[0.31.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.29.2...v0.30.0
[0.29.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.29.1...v0.29.2
[0.29.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.29.0...v0.29.1
[0.29.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.28.1...v0.29.0
[0.28.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.28.0...v0.28.1
[0.28.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.27.2...v0.28.0
[0.27.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.27.1...v0.27.2
[0.27.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.27.0...v0.27.1
[0.27.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.20.1...v0.21.0
[0.20.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.20.0...v0.20.1
[0.20.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.5...v0.15.0
[0.14.5]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.4...v0.14.5
[0.14.4]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.3...v0.14.4
[0.14.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.2...v0.14.3
[0.14.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.13.3...v0.14.0
[0.13.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.13.2...v0.13.3
[0.13.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.13.1...v0.13.2
[0.13.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.7.2...v0.8.0
[0.7.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.5.3...v0.6.0
[0.5.3]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/titaniumcoder/pocket-cfo/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/titaniumcoder/pocket-cfo/releases/tag/v0.1.0
