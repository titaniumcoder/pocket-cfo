# Client detail page

- **Status**: approved, waiting for the squash-merge
- **Part**: `docs/plans/clients.md` (card 4)
- **Card**: crd_01M9358WBYQ1N451NWTC6C5PYR
- **Pull request**: titaniumcoder/pocket-cfo#72
- **Needs**: card 2 (client list) to be opened from; built first by the owner's choice,
  reached after saving a client or by its address until the list exists

## Goal

The owner opens one client and sees everything the app keeps about them, with the
place where their invoices will appear.

## Approach

- **Screen**: `ClientLive.Show` at `/clients/:id` replaces the placeholder from card 1,
  in the existing `live_session :require_authenticated_user` (an owner page).
- **Content** (owner, third review): header with a "Clients" back link, the legal
  name, "Client <number>", a Details button and an Edit button (`/clients/:id/edit`);
  then one column with what matters day to day (CRM details join it later):
  - **Contact**, the two emails side by side: contact email; billing email, or "same
    as contact email".
  - **Invoices**: an empty card reading "Invoices" (part rule: no invoice data, not
    even dummy data).
- **Details sidebar**: Details opens a panel from the right and moves focus into it;
  the close button, the backdrop and Escape close it and focus returns to Details.
  It holds
  - **Invoicing**: invoice language, payment terms, and "Print our own language
    additionally" as a read-only checkbox.
  - **Address**.
  - **Tax IDs**: tax id and VAT id, or "none".
- **Data**: `Clients.get_client/2`, scope first; another company's client or an
  unknown id is "not found". No new context function.
- **Navigation** (owner, review): a placeholder client list at `/clients`
  (`ClientLive.Index`: heading and New client, card 2 fills it); "Clients" in the top
  navigation when signed in; a "Clients" link back on this page; Cancel on the form
  (to the list for a new client, to the client's page when editing).
- **Not here**: the list's table (card 2), portal status and invite
  (cards 6 and 12), archive and delete (card 3).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan.
- [x] 2. The detail page: header with Edit, address, contact, invoicing and the empty
  Invoices card; LiveView tests including another company's client not found.
- [x] 3. Manual run in the browser, screenshots, pull request and guided review.

Review feedback (owner, 2026-12-05):

- [x] 4. A placeholder client list at `/clients` with New client, "Clients" in the top navigation, a back link on the client page and Cancel on the form.
- [x] 5. Back to review.

Second review (owner, 2026-12-05):

- [x] 6. Contact first in two columns; address and tax ids as collapsed cards, tax and VAT id side by side; "our own language" wording on the page and the form.
- [x] 7. Back to review.

Third review (owner, 2026-12-05):

- [x] 8. Details sidebar for invoicing, address and tax ids; the page keeps contact and invoices in one column; our own language as a read-only checkbox.
- [x] 9. The two contact emails side by side again (owner, in the thread).
- [x] 10. On the new and edit form, the Contact card comes before Address (owner, in the thread).
- [x] 11. Back to review: full review approved.

## Done when

- `/clients/<id>` shows every field the form keeps, with country and language by
  name and empty optional fields shown as such.
- The Edit button opens the form; saving there comes back to this page with a notice.
- The Invoices card is present and empty.
- Another company's client, an unknown id and a non-UUID id are "not found".
- `mix precommit` is green.

## Decisions

- 2026-12-05 Invoicing, address and tax ids live in a Details sidebar; the page shows
  the contact emails and the invoices, and grows towards CRM later. "Our own
  language" is a checkbox, as on the form. (owner, third review)
- 2026-12-05 The company is "us": the switch reads "Print our own language
  additionally" on the form and "Our own language" on the page. (owner, second review)
- 2026-12-05 A placeholder list at `/clients` so links and navigation are real routes;
  card 2 replaces it with the table. (owner, review)
- 2026-12-05 Built before the client list, at the owner's request; reached after
  saving a client or by address until card 2 exists. (owner)

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-05 · subtask 1 · plan written from the part plan and card 1's placeholder
- 2026-12-05 · subtask 2 · ClientLive.Show shows address, contact, invoicing and an empty Invoices card with Edit; 7 LiveView tests incl. tenancy; card 1's plan marked done
- 2026-12-05 · subtask 3 · PR #72 opened, review server on localhost:4000; screenshots skipped because the browser tab froze while memory was low, LiveView tests cover the page
- 2026-12-05 · subtask 4 · placeholder ClientLive.Index at /clients, Clients in the top navigation, back link on the client page, Cancel on the form; 6 new tests
- 2026-12-05 · subtask 5 · back to review with the list placeholder and navigation
- 2026-12-05 · subtask 6 · contact first, address and tax ids collapsible, own-language wording; order test added
- 2026-12-05 · subtask 7 · back to review with the new order and wording
- 2026-12-05 · subtask 8 · invoicing, address and tax ids moved into a Details sidebar (focus in, Escape closes); one column for contact and invoices; own language as a disabled checkbox
- 2026-12-05 · subtask 9 · contact and billing email side by side on wider screens; only those two
- 2026-12-05 · subtask 10 · client form: Contact card moved above Address
- 2026-12-05 · subtask 11 · full review approved by the owner; squash-merge next
