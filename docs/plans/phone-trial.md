# Phone trial

- **Status**: planned, not started; waits for the owner's go
- **Part**: `docs/plans/v2.md`, card 1
- **Needs**: nothing

## Goal

The owner finds out on their own iPhone and Android tablet whether a chat installed on the
home screen is quick and reliable enough to replace Toggl. If it is not, we change the plan
before anything is built on it.

## What is built

One page behind the login that looks and feels like the later chat, with a text field and a
list of messages. It understands nothing: every message is answered with "Received" and its
text.

- **Login** through WorkOS with an email code or GitHub. Only the owner can sign in.
- **Our own session** lasts 90 days, as planned for the real app, kept in a signed cookie.
- **Fast start**: the page is stored on the device and opens at once; the session is checked
  in the background. If it has ended, the page asks for a new login and keeps the unsent
  messages.
- It can be installed on the home screen, and opens without a connection.
- A message appears at once as "sending". Without a connection it stays on the device as
  "not sent yet" and goes out the next time the app is opened with a connection.
- Each message has its own id, and the server accepts it once.
- The server is a small Go program using only the standard library, also for WorkOS. It
  keeps no message text, only the ids, in memory. There is no database.

## What is not built

- No hours, clients or AI.
- No sign-out from another device. That needs the database and comes with the login card.
- No automated tests (owner). The checklist below replaces them.

## Where it lives

- **Code**: on the branch `phone-trial`, never merged. Only this plan with its results goes
  to `v2`.
- **Address**: https://pocket-cfo.titaniumcoder.com, on the existing Fly app
  `pocket-cfo-v2` (owner). The trial replaces the "Will come soon" page, and the real app
  replaces the trial later. The Elixir database was emptied on 2026-12-31 (owner).
- One server stays running, so the first start of the day does not wait.
- The trial's stored page must give way to the real app by itself. This is built in from
  the start, because devices keep a stored page.

## Needed from the owner

- The OK to change the WorkOS sandbox: email code on, password off, public sign-up off,
  Google, Microsoft and Apple off, the trial's address allowed, the owner added as user.
- Three secrets set on Fly from a separate terminal: the WorkOS API key, the WorkOS client
  id and a random session secret.

## Checklist

The owner goes through it on both devices and may change it before the trial.

| # | Check | iPhone | Tablet |
|---|---|---|---|
| 1 | Installing it on the home screen is easy to find and do | | |
| 2 | It opens from the icon without browser bars | | |
| 3 | Signing in with an email code works inside the installed app and returns to it | | |
| 4 | Signing in with GitHub works inside the installed app and returns to it | | |
| 5 | After closing the app and restarting the device, I am still signed in | | |
| 6 | After two weeks I am still signed in, without a new login in between | | |
| 7 | From tapping the icon to typing takes less than 2 seconds, also first thing in the morning | | |
| 8 | "3.5h Acme API review" can be typed and sent with one hand | | |
| 9 | The same sentence can be dictated with the keyboard's microphone | | |
| 10 | The keyboard does not cover the text field or the last message | | |
| 11 | In flight mode the app opens and accepts a message | | |
| 12 | After flight mode, opening the app sends the message, exactly once | | |
| 13 | A message sent just before closing the app arrives, exactly once | | |
| 14 | After restarting the device, unsent messages are still there | | |
| 15 | After a week without opening it, I am still signed in and an unsent message is still there | | |
| 16 | After some days of use, I would rather use this than Toggl | | |

Checks 6 and 15 run in the background and do not hold up the next cards. They need
different devices: one is used daily, the other rests for a week.

## Subtasks

- [ ] 1. The page and the server, running on the computer
- [ ] 2. Login and session
- [ ] 3. Installing, opening offline and unsent messages
- [ ] 4. Online at the existing address, in place of the Elixir version
- [ ] 5. The owner's checklist, with the results written down here
- [ ] 6. Decision recorded in `v2.md`

## Open questions

- none

## Progress log

- 2026-12-31 · plan · written
- 2026-12-31 · plan · owner's review: behind the login, and on the existing v2 app instead of its own
