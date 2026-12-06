# Client without address

- **Status**: in review
- **Part**: `docs/plans/clients.md` (card 16)
- **Card**: crd_01M94FQWP4ZY98XFEXZT72817H
- **Pull request**: titaniumcoder/pocket-cfo#78
- **Needs**: card 1 (Client form), done

## Goal

The owner can save a client without an address; the contact email stays required.

## Approach

- **Database**: a migration drops NOT NULL from `address_line1`, `postal_code`, `city`
  and `country_code` on `clients`.
- **Schema**: those four fields move from required to optional in `Client.changeset/2`.
  A country, when given, must still be a known one. Any part of the address may be
  filled without the rest (only a country, say).
- **Form**: the address inputs lose `required`; the Address card says it is optional.
- **Client page**: the Address section in the details sidebar shows "No address" when
  every address field is empty, and skips empty lines otherwise.
- **List**: the City column stays empty for a client without city or country;
  `Countries.name/2` and `Countries.flag/1` accept `nil`.
- **Not here**: checking that an address is complete before an invoice is sent;
  that belongs with invoicing.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Client list plan and part plan marked done.
- [x] 2. Migration and changeset: address fields optional; context tests.
- [x] 3. Form, client page and list handle a client without address; LiveView tests.
- [x] 4. Pull request and guided review.

## Done when

- `create_client/2` saves a client with name, contact email, language and payment
  terms only; an unknown country is still refused (tests).
- The form saves a client with an empty Address card and goes to its page (test).
- The client page shows "No address" for it, and the list shows it without a city or
  flag (tests).
- `mix precommit` is green.

## Decisions

- 2026-12-06 A client without an address is valid; the contact email stays required
  (owner, client list review).
- 2026-12-06 A partial address is valid too; nothing depends on a complete address
  until invoices exist (Claude, told to the owner in the Inbox).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Client list plan and part plan marked done (8259d42)
- 2026-12-06 · subtask 2 · migration drops NOT NULL from the address columns; address fields optional in the changeset; trim and upper-case skip emptied fields, which crashed on edit before; 5 new context tests
- 2026-12-06 · subtask 3 · Address card on the form optional with a subtitle, "No country" as the empty choice; the client page shows only the address lines it has, or "No address"; the list leaves out the flag without a country; `Countries.name/2` takes nil; 4 new LiveView tests
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#78 and guided review; review server on localhost:4000 from this branch
