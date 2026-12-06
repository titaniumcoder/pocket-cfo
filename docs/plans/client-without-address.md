# Client without address

- **Status**: done
- **Part**: `docs/plans/clients.md` (card 16)
- **Card**: crd_01M94FQWP4ZY98XFEXZT72817H
- **Pull request**: titaniumcoder/pocket-cfo#78
- **Needs**: card 1 (Client form), done

## Goal

The owner can save a client without street and postal code; city, country and the
contact email stay required (owner, review).

## Approach

- **Database**: a migration drops NOT NULL from `address_line1` and `postal_code` on
  `clients`.
- **Schema**: those two fields move from required to optional in `Client.changeset/2`;
  city and country stay required.
- **Form**: street and postal code lose `required`. `.input` ends the label of a
  required input with " *", in every form (owner, fourth review).
- **Client page**: the Address section in the details sidebar skips an empty street.
- **List**: unchanged; every client has a city and a country.
- **Not here**: checking that an address is complete before an invoice is sent;
  that belongs with invoicing.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Client list plan and part plan marked done.
- [x] 2. Migration and changeset: address fields optional; context tests.
- [x] 3. Form, client page and list handle a client without address; LiveView tests.
- [x] 4. Pull request and guided review.

Review feedback (owner, 2026-12-06):

- [x] 5. City and country stay required: only street and postal code are optional.
  "No address", the `nil` country name and the list's flag guard go again. The
  nil-safe trim stays: Ecto calls `update_change`'s function with `nil` when a field
  is emptied.
- [x] 6. Back to review.

Second review (owner, 2026-12-06):

- [x] 7. No text about what is required: the Address card's subtitle goes, and
  `.input` puts a star on the label of every required input, in every form.
- [x] 8. Back to review.

Third review (owner, 2026-12-06):

- [x] 9. The star in `.input` goes again; the client form's required labels end in a
  plain " *" instead.
- [x] 10. Back to review.

Fourth review (owner, 2026-12-06):

- [x] 11. The star moves into `.input`: a nested `<span :if={@rest[:required]}>&nbsp;*</span>`
  after the label; the client form's labels lose their typed " *"; component test.
- [x] 12. Back to review.

## Done when

- `create_client/2` saves a client without street and postal code; city and country
  are still required (tests).
- The form saves a client with only city and country and goes to its page (test).
- The client page shows city and country for it (test).
- `mix precommit` is green.

## Decisions

- 2026-12-06 A client without an address is valid; the contact email stays required
  (owner, client list review).
- 2026-12-06 ~~A partial address is valid too~~ replaced: city and country stay
  required; only street and postal code are optional (owner, review).
- 2026-12-06 What is required is shown by the fields, not in text (owner, second
  review): a plain " *" in the label, no component for it (owner, third review), added
  by `.input` itself for a required input (owner, fourth review).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Client list plan and part plan marked done (8259d42)
- 2026-12-06 · subtask 2 · migration drops NOT NULL from the address columns; address fields optional in the changeset; trim and upper-case skip emptied fields, which crashed on edit before; 5 new context tests
- 2026-12-06 · subtask 3 · Address card on the form optional with a subtitle, "No country" as the empty choice; the client page shows only the address lines it has, or "No address"; the list leaves out the flag without a country; `Countries.name/2` takes nil; 4 new LiveView tests
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#78 and guided review; review server on localhost:4000 from this branch
- 2026-12-06 · subtask 5 · city and country required again (schema, migration, form); "No address", `Countries.name(nil)` and the list's flag guard removed; tests follow
- 2026-12-06 · subtask 6 · back to review
- 2026-12-06 · subtask 7 · Address subtitle removed; `.input` stars the label of required text, select and textarea inputs; 3 component tests
- 2026-12-06 · subtask 8 · back to review
- 2026-12-06 · subtask 9 · `.input` star and its tests reverted; required labels on the client form end in " *"
- 2026-12-06 · subtask 10 · back to review
- 2026-12-06 · subtask 11 · `.input` ends a required input's label with a nested "&nbsp;*" span; typed stars removed from the client form; 2 component tests
- 2026-12-06 · subtask 12 · back to review
- 2026-12-06 · subtask 12 · approved by the owner; squash-merge next
- 2026-12-06 · done · squash-merged as f7057e6
