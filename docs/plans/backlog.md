# Backlog

All open cards, in the order of the blocks in [v2.md](v2.md). Moved here from Linear on 2027-01-02.

- The cards keep their numbers, because plans and specs refer to them. The next new card is TIT-58.
- The owner decides which card comes next. It then gets its own plan in this folder.
- A card is removed from this file when it is done. Its plan and its cases in `docs/specs/` stay.
- "Needs" names the cards that must be done first.

## 1. Base

### TIT-6 Companies and tenant locks

**Related:** TIT-28, TIT-37

Memberships, row-level security, the two-company test helper. The tables for users and companies are there since TIT-55.

**Decided by the owner (2027-01-02):** a user always belongs to a company, and can later belong to several, with a
different role in each. Today the login saves a user without one, and the first user and company are not linked yet. How a new
user gets a company is part of the sign-up (TIT-28).

### TIT-7 Login, remaining part

**Needs:** TIT-6\
**Related:** TIT-32, TIT-39, TIT-44

The 90-day session, sign out a lost device. Users are saved at the login since TIT-55.

### TIT-8 Change history

**Needs:** TIT-6

Who changed what and when, per company.

### TIT-39 Switch between light and dark mode

**Related:** TIT-7, TIT-34

The user can switch between light and dark mode inside the app, quickly, for example for a presentation (owner, 2027-01-01).

**Not now.** The owner moved this card back on 2027-01-01. A first version had been built and was deleted. Only this spec stays.

**Decided by the owner (2027-01-01)**

- One button only, which switches between dark and light.
- The system setting is what the user starts with. Going back to it is not supported.
- The button is in the top bar. On a phone the bar may then have two rows.
- JavaScript may be used. The choice has to be stored somewhere anyway.
- The choice follows the user to all devices, as a later card. It needs the database (TIT-7).

**Still true from the first version of this card**

- The choice stays after closing the browser.
- The page opens in the chosen mode at once, without a flash of the other one.
- It can be used by keyboard and with a screen reader.
- Every colour follows one setting (TIT-29), so the switch changes only that.

**To settle in the plan**

- Where the choice is stored until it follows the user. "Log out" empties the browser's storage, but keeps cookies (TIT-34). With a cookie the server can send the right mode at once.
- A script needs a checksum and a place in the security headers.

#### Test cases from the first version

Proposed by the agent, never confirmed. They were written for three buttons and have to be adapted to the decisions above. The case "I can always go back to the system setting" is dropped.

- **Until I choose, the app follows my system setting.** I open the app with my system in light mode, then in dark mode. The app is light, then dark.
- **In the top bar I switch between light and dark with one press, and stay on my page.** It stays so when my system changes. A page that I go back to is in my choice too.
- **After my login has expired, the switch still works and I come back to my page.** The component page has been open for more than 24 hours. I switch to dark and log in. The login page is dark, and after logging in I am on the component page, in dark mode.
- **My choice is still there after I close the browser.** Also after logging out and in again.
- **Every page is shown in the mode I chose.** The start page, the not found page, "Form not accepted", the login page, and the login page with an error.
- **The page arrives in my mode, without a flash of the other one.** The empty page already has the chosen mode, before its stylesheet is there.
- **The switch works by keyboard and tells a screen reader what is chosen.** Colour is not the only sign. A mouse that rests on the button shows its name.
- **In the chosen mode the switch is easy to hit and everything stays readable.** At least 2.5rem wide and high, also on a phone with large text.
- **The component page shows light and dark, whatever I chose.** The example bars there change nothing.
- **Switching never leads to another site.** Only needed if switching loads a page again.
- **Nothing but light and dark can be chosen.** A made-up value has no effect.
- **On the live address, another app cannot choose the mode for me.** A cookie that another app under titaniumcoder.com planted has no effect.

### TIT-43 Write the scripts in strict TypeScript

**Related:** TIT-34, TIT-38

The scripts of the app are written in strict TypeScript instead of JavaScript (owner, 2027-01-01). Until then plain JavaScript is fine.

- A script stays the last resort: what HTML and CSS can do by themselves needs none.
- The strict mode of TypeScript is on, and GitHub's check fails when a type is wrong.
- Scripts that exist by then are changed over. The app behaves as before.

**To settle in the plan**

- Which tool checks the types and which one makes the JavaScript for the browser. Each new tool needs the owner's OK.
- Whether the JavaScript is made during the build or is stored in the repository.
- The security headers allow a script only with a checksum (TIT-34).

## 2. Clients, minimal

### TIT-9 Client form

**Needs:** TIT-7, TIT-8\
**Related:** TIT-45

Name, contact, address, short names for the chat.

### TIT-10 Client list

**Needs:** TIT-9

List, archive and restore.

## 3. Expected income and hours

### TIT-57 Expected income

**Needs:** TIT-6\
**Related:** TIT-25, TIT-51

An estimate of what a company will earn: an amount for each day. The rest of the app, such as the forecast, knows only this
amount and not where it comes from.

**Decided by the owner (2027-01-02)**

- A time tracker is one possible source, and the only one at first. The estimate does not depend on it: later, someone could
  just enter an amount per day, without any time tracker.
- It has no fixed link to invoices.

**To settle in the plan**

- How tracked hours become an amount, for example with an hourly rate per client.
- What is shown as long as there is no source.

### TIT-51 Connect a time tracker

**Needs:** TIT-7, TIT-57

The first source for the expected income (TIT-57). Nobody has to connect one.

A company connects its Toggl account with an API token, and can disconnect it again. One connection per company, token stored encrypted.

The hours area only knows "a time tracker" that delivers projects and entries. Everything specific to Toggl stays behind that line, so another tracker can be added later without changing the rest. Toggl is the only one for now.

### TIT-52 Match projects to clients

**Needs:** TIT-9, TIT-51

The company says which client each project in its time tracker belongs to. The app may suggest a match, but the user confirms every one; nothing is linked automatically. Projects without a client are shown clearly, so no hours go missing unnoticed.

### TIT-18 Import from Toggl

**Needs:** TIT-52

The history first, then regular updates. Safe to repeat: an entry is never imported twice, and entries changed or deleted in Toggl are changed or deleted here too. It stays within Toggl's hourly request limit.

Invoices do not depend on the entries, so a later change in Toggl never touches an invoice.

### TIT-11 Time entries

**Needs:** TIT-9, TIT-18

Shows the imported entries: date, client, duration, description, billable. Read-only: an entry is added, corrected or deleted in the time tracker, and the change arrives with the next import.

### TIT-13 Week and month view

**Needs:** TIT-11

Entries by day, totals per client.

### TIT-14 Hours report

**Needs:** TIT-13

Per client and day: total and descriptions, quarter-hour rounding on or off, copy a day's line.

Rounding applies to the day's total per client, to the nearest quarter hour. It never changes the entries.

## 4. Company and invoice

### TIT-4 Phone trial

Throwaway page on the owner's iPhone and Android tablet: login, staying signed in, install, open offline, dictation, unsent message kept. It shows whether an installed chat is quick and reliable enough before anything is built on it.

Postponed together with the chat to the invoices.

### TIT-15 Chat actions

**Needs:** TIT-21

The fixed actions, read by plain code, no AI yet: list open and overdue invoices, draft an invoice, mark as paid, look up one of your own clients. No recording of hours; that happens in the time tracker.

### TIT-16 Chat app

**Needs:** TIT-4, TIT-15

The installable chat screen, cached, with unsent messages.

### TIT-17 AI for unclear messages

**Needs:** TIT-15

One small model call that picks an action, daily limit per company.

### TIT-21 Company and invoice

**Needs:** TIT-9\
**Related:** TIT-40

Company profile, tax rules, draft, PDF, issue, paid.

**Decided by the owner (2027-01-02):** an invoice is based on what the user enters, never on time tracking. Tracked hours can at
most be a proposal that the user takes over or changes.

Outline only. It is cut into smaller cards when it comes up.

### TIT-42 Take over the invoice PDF from version 1

**Related:** TIT-22, TIT-23, TIT-34, TIT-40

A lot of work already went into the layout, the styling and the Chrome part of the invoice PDFs in version 1. This card takes that work over instead of starting again (owner, 2027-01-01).

**What version 1 has** (branch `main`)

- **Layout and styling:** `templates/invoice.html.tmpl`. Header with logo, parties, lines table, totals, tax note, payment card, draft watermark and paid stamp. A4, font PT Sans.
- **Pages 2 and later:** a small header with logo, issuer, number and the column headings. A row is never split.
- **Languages:** German, English, French and Bulgarian, with Bulgarian as the second language on the others (`internal/render/bilingual.go`, `labels.go`, `localized.go`).
- **Chrome:** `internal/render/chromium.go` starts a Chrome on the same machine, waits until the pages are laid out, and prints. Invoice data goes to no PDF service.
- **Rules for the files:** an issued PDF is never written again, and a change of the template does not touch it (`manifest.go`, `staleness.go`).
- **Lessons learned:** `ARCHITECTURE.md` section 6 and `docs/V1-SPEC.md` section 8. They say what was tried and why it failed.

**To settle in the plan**

- What is taken over: the code itself, or the look and the lessons. `AGENTS.md` says that no code is copied from version 1, so taking over code is an exception that the owner confirms.
- paged.js, the script that lays out the pages. It is a library and needs the owner's OK. Is it still needed, or can Chrome now do enough by itself?
- Where Chrome runs. In version 1 it runs outside the app, because it made the image about half a gigabyte bigger. The version 2 machine has 256 MB of memory.
- The font and paged.js come from other sites in version 1. Version 2 blocks other sites on its pages (TIT-34).
- How it fits with the print stylesheet (TIT-40), which is always upright A4.

**Not included:** sending invoices (TIT-22) and importing the old PDFs (TIT-23).

## 5. Sending

### TIT-22 Sending

**Needs:** TIT-21\
**Related:** TIT-42

Mail texts, preview, send.

Outline only. It is cut into smaller cards when it comes up.

## 6. Import from v1

### TIT-23 Import from v1

**Needs:** TIT-21\
**Related:** TIT-42

Clients, invoices, PDFs, payments.

Outline only. It is cut into smaller cards when it comes up.

## 7. Spending

### TIT-24 Spending

Bank accounts, statements, categories.

Outline only. It is cut into smaller cards when it comes up.

**Needs:** the block "Base"

## 8. Forecast

### TIT-25 Forecast

**Needs:** TIT-21, TIT-24, TIT-57

Budget, salary, taxes, "yours today".

Outline only. It is cut into smaller cards when it comes up.

## 9. Portal

### TIT-26 Portal

**Needs:** TIT-21\
**Related:** TIT-37

Invitation, the client's invoices and PDFs.

Outline only. It is cut into smaller cards when it comes up.

### TIT-37 Open a page by link and email code

**Related:** TIT-6, TIT-26

Someone without an account can open one page through a link we send them. Postponed until a page needs it (owner, 2027-01-01).

1. The person opens the link. It shows the email address it was made for, with only the first and last letters visible.
2. They confirm with a button that the address is theirs. They never type an address.
3. We send a code to that address, and they type it in.
4. They see that one page, nothing else in the app.

The code only ever goes to the address the link was made for. Opening the link sends nothing, so a mail scanner cannot trigger a code. Someone the link was forwarded to sees only the shortened address.

**To settle in the plan:**

- Which page uses it first, probably a client's invoice.
- Which letters are shown, also for very short addresses, and whether the part after the @ is shortened too.
- What someone sees who says the address is not theirs.
- How many codes can be requested and how many attempts are allowed.
- How long the link and the code work, and how long the page stays open afterwards.
- How a link is withdrawn.
- Who sends and checks the code: WorkOS or our own code. WorkOS sends codes for logins; whether that fits people without an account is not checked. Our own code needs the database and mail sending.

## 10. Assistant

### TIT-27 Assistant

MCP and REST access.

Outline only. It is cut into smaller cards when it comes up.

**Needs:** the data it reads

## 11. Open sign-up

### TIT-28 Open sign-up

Registration, terms, privacy.

Outline only. It is cut into smaller cards when it comes up.

**Needs:** the block "Base"\
**Related:** TIT-6

**Decided by the owner (2027-01-02):** there are two ways for someone who signs up.

- **Unknown**: they can create a new company.
- **Known**, because a company has invited them: the user already exists and is linked to that company directly.

## Go-live

### TIT-56 Restore and backup of the live data

Before real data is in the live database (owner, 2027-01-02):

- **How far back it can be restored.** Neon keeps 1 day now; our plan allows up to 7, for $0.20 per GB a month.
  Recommended: 7 days.
- **A second copy outside Neon.** Restoring works only as long as the Neon account does.

**To settle in the plan**

- Where the copy is kept, in the EU, how often it is made, how long it is kept, and who can read it.
- How we notice that a backup did not work.
- Restoring is tried once for real before go-live.

## Without a block

### TIT-44 Settings page

**Related:** TIT-7, TIT-38

A page where users set how Pocket CFO works for them. For later (owner, 2027-01-01).

**What goes there so far**

- How long a success message stays before it disappears by itself. Until then it is 8 seconds for everybody (TIT-38).

**To settle in the plan**

- Which times can be chosen, and whether a user can switch the disappearing off.
- Whether a setting belongs to the user or to the company.
- Saving settings needs the database (TIT-7).

### TIT-45 Show errors in a form only after typing

**Related:** TIT-9, TIT-38

A field shows that its value is wrong only after the user has typed something and left it, not while the form is still empty (owner, 2027-01-01).

- Modern CSS can do this without a script: `:user-invalid`. It works in all current browsers.
- It looks like an error that the server found: red border, and red text with a sign (TIT-38).
- The server still checks everything. The check in the browser only helps earlier.

It is useful as soon as the first real form is built, which is the client form (TIT-9).

**To settle in the plan**

- How the error text is shown and how a screen reader hears it. CSS alone can show a prepared text, but does not tell a screen reader that the value is wrong.

### TIT-47 Closing the floating messages by actively clicking anywhere on them

**Related:** TIT-38, TIT-46

Today I close a floating message only by clicking its X. On a phone, messages cover the page more often, so closing them has to be easier: a click or tap anywhere on a message closes it.

From the owner's review of the test report for TIT-46 on 2027-01-01.

**To decide in the plan**

- Does the X stay? Keyboard and screen reader users close a message with this button today.
- Can I still select and copy the text of a message?
- What happens to a link inside a message, if there is one later?

**Affected cases**

- "I close a message with its button", also "A double-click closes two messages" under "Must not happen"
- "After I close a message by keyboard, I go on from where it was"
- "Messages float over the page and move nothing in it"

### TIT-49 Some browser tests sometimes fail without a reason

A test that fails without a reason can block a merge, and we learn to ignore it.

**Login tests**, seen on 2027-01-01 and 2027-01-02, only on the owner's computer under heavy load, also on `v2` at 8b23bd3.

- "When the login fails, I can try again and still get to my page": `Could not find node with given id (-32000)`, at the log out after a successful login. Probably the test clicks while the page is still changing. Not proven yet.
- "The way back never leads to another site": failed once after 24.8 seconds. A browser in the tests has 20 seconds, and this test logs in and out eight times.

To repeat it: build the tests of `internal/auth` with `-race` and run them eight times at the same time, four rounds each. 3 of the 8 runs failed that way.

**A test of the messages**, seen on 2027-01-02, also on GitHub: it stopped the deployment of #108, which only changed docs. The second run was green.

- "A message says what kind it is, also to a screen reader": `the sign of success is not shown`, sometimes for all signs. Perhaps the test looks before the page is fully drawn. Not proven yet.

To repeat it: build the tests of `internal/ui` with `-race` and run this one three times at the same time, six rounds each. 1 of 6 such runs failed.

### TIT-50 Tests notice the mistakes from the spec report

**Related:** TIT-46

The first report of `/check-specs` (TIT-46) found cases whose tests do not notice realistic mistakes. The app itself does not have these mistakes. Only tests and specs change.

**Tests to fix**

1. The login page after a failed login, with "The login did not work. Please try again.": contrast, keyboard, and large text on a phone. Cases: "The login page with an error message is readable and accessible too", "Everything can be used by keyboard", "Large text breaks nothing"
2. After the log out, also look for cookies that are hidden from scripts. Case: "After I log out, nothing that the app stored stays in my browser"
3. Also open the page "Form not accepted". Case: "My browser blocks nothing of the app itself"
4. Measure all borders of a field, not only the top one. Cases: "Everything on the component page is readable", "A field with an error has a red border, also when reached by keyboard"
5. On a phone, messages do not overlap. On a desktop, a message does not hide the field I reach with Tab. Cases: "Messages float over the page and move nothing in it", "What I reach by keyboard further down is not hidden under a message"
6. Notice content that is missing on paper. Cases: "On paper there are no menus and no buttons", "The component page prints each component once"

**Wording, approved by the owner on 2027-01-02**

- "I can log out from every page", GIVEN: I am logged in and on any page with the top bar, also the not found page
- "On a phone, each row of a table is a block that names its values", THEN: The first value is the title of the block. Every other value has the name of its column beside it.
- "A success message disappears by itself, warnings and errors stay", GIVEN: a success, a warning and an error are shown, and neither my mouse nor my keyboard is on them
- "The component page prints each component once", THEN: each component that belongs on paper is there once
- "A status, a total and a message are clear without colours", THEN: Each net row says what it is, and a negative one has a minus.
- Rule "The top bar": Every page after the login MUST have the top bar. The login page and the page "Form not accepted" MAY NOT have it. (The owner does not want MUST NOT here, because it is too hard for the future.)

**Known gap, accepted by the owner on 2027-01-02**, to be added to `docs/specs/README.md`

- "In an older browser my own forms work, and those of other sites do not": the test checks the answer, but not that I am really logged in or out.

The 17 small gaps stay as they are.

### TIT-53 Import from Clockify

**Needs:** TIT-18

Clockify as a second time tracker, behind the same abstraction as Toggl. Later: Toggl comes first.

### TIT-54 Import from Harvest

**Needs:** TIT-18

Harvest as another time tracker, behind the same abstraction as Toggl. Later: Toggl comes first.

## Dropped

- TIT-12 Timer, TIT-19 Hours API and TIT-20 v1 reads v2: cancelled on 2027-01-02, because hours come from Toggl.
