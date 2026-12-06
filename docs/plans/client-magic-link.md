# Client login by magic link

- **Status**: dropped
- **Part**: `docs/plans/clients.md` (card 7)
- **Card**: crd_01M93595F53B0Q1AK4XDXCHQMX
- **Pull request**: titaniumcoder/pocket-cfo#81
- **Needs**: card 6 (Portal invitation), done

> Dropped on 2026-12-06 in review (owner): clients ask the owner for a new link,
> who invites again. The code below was built and then removed again; the pull
> request only keeps the wording that tells clients to ask the owner.

## Goal

An invited client whose link has expired asks for a new one with their contact email,
without waiting for the owner.

## Approach

- **Page**: `/portal/log-in` asks for the email and always answers the same "If this
  address has a portal, a link is on its way", so nobody learns which addresses are
  clients. Same `/portal` scopes and `:portal` pipeline as card 6 (no owner login).
- **Context**: `Portal.deliver_login_links(email, url_fun)` finds every client with
  that contact email whose portal is on and who is not archived. The contact email is
  unique per company only, so one person can be a client of several companies: each
  such client gets its own mail, in its company's name. It works from the email the
  client types, not from an owner's scope, like the rest of `Portal`.
- **Index**: `clients.email` gets its own index; the lookup goes across companies, so
  the `(user_id, email)` index does not serve it.
- **Link**: the same invitation token as card 6 (valid 14 days, reusable). A new link
  replaces the earlier one, also the owner's invitation link. `portal_invited_at` does
  not change.
- **Mail**: `ClientNotifier.deliver_portal_link/3`, "Your link to <company>'s portal",
  the days from `ClientToken.invite_validity_in_days/0`.
- **Throttle**: at most one link per client per minute, so the form cannot flood a
  client's mailbox.
- **Ways in**: the "This link no longer works" page links to `/portal/log-in`, and so
  does `/portal` without a client session (instead of the home page). Signing out of
  the portal also ends there.
- **Not here**: revoking (card 12); the real portal page (card 8).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Portal invitation plan and part plan marked done.
- [x] 2. `Portal.deliver_login_links/2` and the mail, with tests for several
  companies, portal off, archived, unknown email and the throttle.
- [x] 3. The `/portal/log-in` page and its answer; the invalid link page, `/portal`
  without a session and Sign out lead there; controller tests.
- [x] 4. Pull request and guided review.

Review feedback (owner, 2026-12-06):

- [x] 5. Remove asking for a new link completely: the page, `deliver_login_links/2`,
  its mail and the `clients.email` index go; the invitation mail and the dead link
  page tell the client to ask the owner to invite them again.
- [x] 6. Back to review.

## Done when

- Asking with an invited client's email mails a working link; with any other email
  nothing is sent and the page answers the same (tests).
- A person who is a client of two companies gets one mail per company (test).
- `mix precommit` is green.

## Decisions

- 2026-12-06 Card 7 only adds asking for a new link; the session came with card 6
  (owner, Inbox thread "Portal invitation").
- 2026-12-06 One mail per company for the same address; the same answer for every
  address; at most one link per client per minute (Claude).

- 2026-12-06 Asking for a new link is dropped: no inflow of client emails, too
  risky; clients ask the owner (owner, review).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Portal invitation plan and part plan marked done (78190f6)
- 2026-12-06 · subtask 2 · `Portal.deliver_login_links/2` mails one link per company to invited, active clients with that email, at most one per minute; `ClientNotifier.deliver_portal_link/3`; index on `clients.email` (up and down; EXPLAIN on 10,000 test rows uses it); 6 new tests
- 2026-12-06 · subtask 3 · `/portal/log-in` asks for the email and answers the same for every address; the dead link page offers "Get a new link"; `/portal` without a session and Sign out go to `/portal/log-in`; 5 new controller tests, 4 changed
- 2026-12-06 · subtask 4 · pull request titaniumcoder/pocket-cfo#81 and guided review; checked on localhost:4000, which runs from this branch
- 2026-12-06 · subtask 5 · everything from subtasks 2 and 3 removed again (code back to v2, index rolled back in dev and test); invitation mail and dead link page say to ask the owner to invite again; card dropped in the part plan, card 8 needs card 6
- 2026-12-06 · subtask 6 · back to review; pull request renamed to "fix: clients ask the owner for a new portal link"
- 2026-12-06 · subtask 6 · approved by the owner; squash-merge next
