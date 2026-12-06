# Portal invitation

- **Status**: in progress
- **Part**: `docs/plans/clients.md` (card 6)
- **Card**: crd_01M93B5JCX2REM9D6QTGDTFWRT
- **Pull request**: <link, once opened>
- **Needs**: cards 1, 2 and 15, done

## Goal

A client's portal is off until the owner invites them: from the client form or the
client list the owner sends an invitation mail with a magic link, which turns the
portal on. Inviting again sends a new mail.

## Approach

- **Database**: `clients.portal_invited_at` (`utc_datetime`, null while the portal is
  off). Card 12 (revoke) adds the way back to off.
- **Context**: `Clients.invite_client(scope, client)` sets `portal_invited_at` in a
  query filtered by the scope's user and sends the mail; another company's client is
  `{:error, :not_found}`. `Client.portal_on?/1`. An archived client cannot be invited.
- **Client form** (edit only; a new client has no portal yet): a Portal card with the
  state ("Off" or "Invited on <date>") and "Invite to portal" / "Invite again".
- **Client list**: a Portal column showing the state, with the same button per row.
- **Mail**: `Clients.ClientNotifier` sends the invitation to the contact email, with a
  magic link. What the link does in this card is an open question (below).
- **Not here**: revoking (card 12); a client asking for a new link (card 7); the portal
  page itself (card 8).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Archive and delete plan and part plan marked done.
- [x] 2. `portal_invited_at` migration, `invite_client/2` and `portal_on?/1`, with
  tenancy tests.
- [x] 3. Invite buttons and portal state in the client form and the client list;
  LiveView tests.
- [ ] 4. The invitation mail and its magic link (depends on the open question).
- [ ] 5. Pull request and guided review.

## Done when

- Inviting sets the portal on and sends one mail to the contact email; another
  company's scope gets "not found" (tests).
- The client form and the client list show the portal state and invite (tests).
- `mix precommit` is green.

## Decisions

- 2026-12-06 Portal invitation is built before Client login by magic link (owner,
  Inbox thread "Client login by magic link").
- 2026-12-06 Archived clients cannot be invited; the form invites only when editing
  (Claude).

## Open questions

- What the invitation link does in this card: sign the client in onto a placeholder
  portal page, or a "coming soon" page until card 7 — asked in the Inbox: "Client
  login by magic link".

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Archive and delete plan and part plan marked done (8067125)
- 2026-12-06 · subtask 2 · `portal_invited_at` column (up and down); `invite_client/2` sets it in a query filtered by the scope's user, refuses archived clients; `Client.portal_on?/1`; 4 new context tests, 1 for tenancy
- 2026-12-06 · subtask 3 · Portal card on the edit form and Portal column in the list, each with Invite or Invite again (none for archived clients); the list fetches the id through the scope; 6 new LiveView tests; no mail yet
