# Client form

- **Status**: approved, waiting for the squash-merge
- **Part**: `docs/plans/clients.md` (card 1)
- **Card**: crd_01M9358QMBW6SRQV7VVVTM1ZZF
- **Pull request**: titaniumcoder/pocket-cfo#71
- **Needs**: none

## Goal

The owner enters a client once, with everything an invoice needs about them, and can
correct it later.

## Approach

- **Table `clients`**, one row per client of a company (tenant = user):
  `id` (a random UUID, so addresses like `/clients/<id>/edit` reveal nothing about
  other companies), `user_id` (NOT NULL, FK, indexed, never cast), `number` (assigned by the app: the
  company's highest number + 1, starting at 1; unique per company), `legal_name`,
  `address_line1`, `address_line2`, `postal_code`, `city`, `country_code`,
  `language` (`de`, `en`, `fr`, `bg`, `ro`, `pl`; default `en`),
  `print_second_language` (boolean, default on: invoices also print the company's
  second language), `payment_terms_days` (≥ 0, default 30),
  `email` (contact address, later the portal login; citext, unique per company),
  `billing_email` (optional, may be shared), `tax_id`, `vat_id` (optional).
  Which second language is the company's decision, set later in its own settings; a client can only switch it off. Fields as v1 §4.2, minus what later cards bring (portal access,
  invoice mail, Toggl id).
- **Context `PocketCfoV2.Clients`**: `get_client/2`, `create_client/2`,
  `update_client/3`, `change_client/3`, scope first, filtered in the query.
- **Countries** come from Unicode CLDR (`PocketCfoV2.Cldr`, `ex_cldr_territories`):
  every ISO country, names in each invoice language; REF-2 adds EU membership and VAT
  prefixes. Choosing a country preselects its invoice language.
- **Stubs** until their parts exist: the four invoice languages are a
  fixed list (REF-1 replaces it).
- **Screens**: one LiveView `ClientLive.Form` for `/clients/new` and
  `/clients/:id/edit`, in the existing `live_session :require_authenticated_user`
  (an owner page: it needs a login). After creating or editing, it goes to the
  client's page (`/clients/<id>`: a placeholder `ClientLive.Show` with the name and
  number, which card 4 replaces); the client list (card 2) and detail page (card 4) come later, so
  there is no link to the form yet: QA opens `/clients/new` directly.
- **Validation** (v1 §7 "Recipients", made a form): required legal name, line 1,
  postal code, city, country, language, payment terms, contact email; emails are bare
  addresses; the contact email is unique per company, case-insensitive; payment terms
  0–365 days; country and languages from the lists.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan.
- [x] 2. `clients` table, `Client` schema and changeset, `Clients` context with
  scope-first functions; tests for validation, numbering and tenancy.
- [x] 3. `ClientLive.Form` for new and edit, routes, country and language lists;
  LiveView tests including another company's client giving "not found".
- [x] 4. Manual run in the browser and screenshots for the review; pull request opened.

Review feedback (owner, 2026-12-05):

- [x] 5. Focus the legal name when the form opens.
- [x] 6. Remove the second-language setting from clients: the company decides it, later.
- [x] 7. After creating a client, go to the client list (`/clients`, built in card 2).
- [x] 8. Back to review, with the review server running the branch.
- [x] 9. Client ids are random UUIDs, not a counter shared by every company; new tables default to UUIDs.
- [x] 10. Back to review.

Second review (owner, 2026-12-05):

- [x] 11. Invoice language defaults to English; a per-client on/off switch for printing the company's second language; tax id trimmed and upper-cased with the VAT id; Romanian and Polish added; the client number's origin noted in the schema.
- [x] 12. Contact email uniqueness: the owner kept it per company, case-insensitive; no code change.
- [x] 13. Every country from Unicode CLDR (`ex_cldr_territories`), names per invoice language; choosing a country preselects its invoice language (its most-spoken official language we support, else English).
- [x] 14. Back to review.

Third review (owner, 2026-12-05):

- [x] 15. After creating or editing, go to the client's page (`/clients/<id>`, card 4, no page yet); the schema comment on the second-language switch removed; the part plan's second-language line corrected.
- [x] 16. Back to review.

Fourth review (owner, 2026-12-05):

- [x] 17. A placeholder client page at `/clients/:id` (name and number, scoped, not found for another company) so the form links to it with a verified `~p` route.
- [x] 18. Back to review.

## Done when

- A client is created at `/clients/new` and gets number 1, the next one number 2;
  numbers are per company.
- Editing changes the fields but never the number.
- Every required field missing, a bad email, a duplicate contact email (any case) or
  negative payment terms is shown on the form and nothing is saved.
- Another company's client gives "not found" for reading and for editing, in the
  context and on the page (tenancy tests).
- `mix precommit` is green.

## Decisions

- 2026-12-05 Contact email unique per company, not across companies: the same person
  can be a client of several companies (part decision: one account for both).
  (agent, from the part plan)
- 2026-12-05 ~~`second_language` stored as one field~~ removed: a client has one
  language; whether invoices get a second language is the company's setting, added
  later. (owner, review)
- 2026-12-05 A client has a boolean "print second language" (default on) instead of
  naming its own second language; the company names the language. (owner, second
  review)
- 2026-12-05 Contact email stays unique per company, not across companies: a check
  across companies would tell one company another's clients. (owner, second review)
- 2026-12-05 Countries from Unicode CLDR with names per invoice language; a country
  preselects its most-spoken official language among ours, else English (Belgium →
  French, Switzerland → German). (owner, second review)
- 2026-12-05 After creating or editing, the form goes to the client's page, not the
  list; the client detail page card moves to to do. (owner, third review)
- 2026-12-05 Payment terms default to 30 days and are capped at 365. (agent; the owner
  can change this in review)

- 2026-12-05 Client ids are random UUIDs (v4) instead of a counting number shared by
  all companies; the per-company client number stays as the business number. New
  tables get UUIDs by default (generator setting). (owner, review)

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-05 · subtask 1 · plan written from the part plan and v1 §4.2 and §7
- 2026-12-05 · subtask 2 · clients table, schema, context with company numbering and per-company unique contact email; 15 context tests incl. tenancy
- 2026-12-05 · subtask 3 · ClientLive.Form at /clients/new and /clients/:id/edit in the authenticated live_session; 8 LiveView tests incl. another company's client not found
- 2026-12-05 · subtask 4 · ran create, missing fields, duplicate email and edit by hand: nothing to change; screenshots sent with the review; PR #71 opened
- 2026-12-05 · subtask 5 · legal name focused on open; review feedback added as subtasks 5 to 8 (address lookup moved to its own card)
- 2026-12-05 · subtask 6 · second-language setting removed from the client table, form and tests
- 2026-12-05 · subtask 7 · creating a client now goes to /clients, the client list's address
- 2026-12-05 · subtask 8 · review server on localhost:4000 runs the branch; back to review (153 tests green)
- 2026-12-05 · subtask 9 · clients use random UUIDs as ids; generators default to UUIDs for new tables
- 2026-12-05 · subtask 10 · back to review with UUID ids (154 tests green)
- 2026-12-05 · subtask 11 · language defaults to en, print-second-language switch, tax id upper-cased, ro and pl added; second review's open points added as subtasks 12 to 14
- 2026-12-05 · subtasks 12–13 · email uniqueness kept per company (owner, no code change); countries from CLDR with names per language and a preselected invoice language
- 2026-12-05 · subtask 14 · back to review as a guided review of the whole PR
- 2026-12-05 · subtask 15 · saving goes to /clients/<id>; schema comment removed; part plan's second-language line fixed
- 2026-12-05 · subtask 16 · back to review with the changes since the last review
- 2026-12-05 · subtask 17 · placeholder ClientLive.Show at /clients/:id with tenancy tests; the form links to it with ~p
- 2026-12-05 · subtask 18 · fourth review approved by the owner; ready to squash-merge
