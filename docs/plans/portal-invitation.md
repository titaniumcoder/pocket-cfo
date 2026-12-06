# Portal invitation

- **Status**: done
- **Part**: `docs/plans/clients.md` (card 6)
- **Card**: crd_01M93B5JCX2REM9D6QTGDTFWRT
- **Pull request**: titaniumcoder/pocket-cfo#80
- **Needs**: cards 1, 2 and 15, done

## Goal

A client's portal is off until the owner invites them: from the client form or the
client list the owner sends an invitation mail with a magic link, which turns the
portal on. Inviting again sends a new mail.

## Approach

- **Database**: `clients.portal_invited_at` (`utc_datetime`, null while the portal is
  off). Card 12 (revoke) adds the way back to off.
- **Context**: `Clients.invite_client(scope, client, url_fun)` sets `portal_invited_at` in a
  query filtered by the scope's user and sends the mail; another company's client is
  `{:error, :not_found}`. `Client.portal_on?/1`. An archived client cannot be invited.
- **Client form** (edit only; a new client has no portal yet): a Portal card with the
  state ("Off" or "Invited on <date>") and "Invite to portal" / "Invite again".
- **Client list**: a Portal column showing the state, with the same button per row.
- **Mail**: `Clients.ClientNotifier` sends the invitation to the contact email in the
  owner's name (replies go to the owner), with a magic link valid for 14 days. Inviting
  again replaces the earlier link. If the mail fails, the portal stays on and the owner
  sees "could not be sent, try again".
- **Tokens**: a `client_tokens` table like `users_tokens`: the invitation token is
  stored hashed and signs the client in as often as they open it for 14 days after it
  was sent, also after signing out (owner, review). The session token lives 14 days.
  A token only works
  while the portal is on, the client is not archived and (for the invitation) the
  contact email is still the one it was sent to. The functions sit in a new
  `PocketCfoV2.Portal` context: they work from a token, not from an owner's scope.
- **Sign-in**: `/portal/log-in/:token` shows whose portal opens; its button (a POST,
  so mail scanners that prefetch links start no session) starts a client-only session
  (its own session key, next to an owner's session if there is one) and goes to
  `/portal`, a placeholder page with the client's name and Sign out; card 8 replaces
  it. Portal pages send `x-robots-tag: noindex`.
- **Not here**: revoking (card 12); a client asking for a new link (card 7); the real
  portal page (card 8).

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; the Archive and delete plan and part plan marked done.
- [x] 2. `portal_invited_at` migration, `invite_client/2` and `portal_on?/1`, with
  tenancy tests.
- [x] 3. Invite buttons and portal state in the client form and the client list;
  LiveView tests.
- [x] 4. `client_tokens` and the `Portal` context: invitation and session tokens.
- [x] 5. Sign-in from the link, the client session, the placeholder `/portal` page and
  Sign out.
- [x] 6. The invitation mail, sent by `invite_client/3`.
- [x] 7. Pull request and guided review.

Review feedback (owner, 2026-12-06):

- [x] 8. After the first sign-in the link keeps working for 5 minutes, so a double click
  on the sign-in button still signs in.
- [x] 9. Back to review.

Review feedback (owner, 2026-12-06):

- [x] 10. The link signs in as often as it is opened for 14 days after it was sent, also
  after signing out; this replaces the 5 minutes of subtask 8.
- [x] 11. Back to review, with the full guided review.

Review feedback (owner, 2026-12-06, thread "Review titaniumcoder/pocket-cfo#80"):

- [x] 12. The mail says only "invites you to your portal" and "This link is valid for
  14 days", with the 14 taken from `ClientToken`, not written into the text.
- [x] 13. Back to review.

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
- 2026-12-06 The invitation link already signs the client in, onto a placeholder portal
  page; card 7 only adds asking for a new link (owner, Inbox thread "Portal
  invitation").
- 2026-12-06 A client session lives 14 days, like an owner's (Claude).
- 2026-12-06 The invitation link signs the client in as often as they open it, also
  after signing out, for 14 days after it was sent; never longer. A new invitation, a
  changed contact email or archiving still end it. This replaces "7 days, used once"
  (Claude) and "5 minutes after the first sign-in" (owner, review), both earlier today.

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; Archive and delete plan and part plan marked done (8067125)
- 2026-12-06 · subtask 2 · `portal_invited_at` column (up and down); `invite_client/2` sets it in a query filtered by the scope's user, refuses archived clients; `Client.portal_on?/1`; 4 new context tests, 1 for tenancy
- 2026-12-06 · subtask 3 · Portal card on the edit form and Portal column in the list, each with Invite or Invite again (none for archived clients); the list fetches the id through the scope; 6 new LiveView tests; no mail yet
- 2026-12-06 · plan · owner: the invitation link signs the client in; subtasks 4 to 7 replace the old 4 and 5
- 2026-12-06 · subtask 4 · `client_tokens` table and `Portal.ClientToken`; `Portal` creates and uses invitation tokens (hashed, once, 7 days, same email) and session tokens (14 days), both only while the portal is on and the client active; 12 tests
- 2026-12-06 · plan · sign-in (now 5) before the mail (now 6), so the mail's link points at a route that exists
- 2026-12-06 · subtask 5 · `ClientAuth` keeps the client session under its own key next to an owner's; `/portal/log-in/:token` shows the client, its POST signs in once; placeholder `/portal` with Sign out; portal pages send `x-robots-tag: noindex`; 12 new controller tests, 1 context test
- 2026-12-06 · subtask 6 · `invite_client/3` makes the invitation token and has `ClientNotifier` mail the link in the owner's name, replies to the owner; a failed mail shows "could not be sent"; mail assertions in the context, form, list and sign-in tests, 3 new
- 2026-12-06 · subtask 7 · pull request titaniumcoder/pocket-cfo#80 and guided review; flow checked by hand on localhost:4000, which runs from this branch
- 2026-12-06 · subtask 8 · `client_tokens.used_at` (in the unmerged migration; dev and test rebuilt): signing in marks the link used, it keeps working 5 minutes; invalid page and mail wording follow; 2 new tests, 2 changed
- 2026-12-06 · subtask 9 · back to review; double click checked on localhost:4000 (two sign-ins with one link)
- 2026-12-06 · subtask 10 · the link is valid for 14 days and reusable, also after signing out; `used_at` taken out of the unmerged migration again (dev and test rebuilt), `use_invite_token/1` gone, the POST signs in through `get_client_by_invite_token/1`; mail and invalid page wording follow
- 2026-12-06 · subtask 11 · back to review with the full guided review; checked on localhost:4000: sign in, sign out, sign in again with the same link
- 2026-12-06 · subtask 12 · mail wording from the review; `ClientToken.invite_validity_in_days/0` gives the 14 to the mail and the invalid link page; mail test checks the sentence
- 2026-12-06 · subtask 13 · back to review
- 2026-12-06 · subtask 13 · approved by the owner; squash-merge next
- 2026-12-06 · done · squash-merged as 78190f6
