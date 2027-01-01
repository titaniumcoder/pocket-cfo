# Remaining components on the component page

- **Status**: built, waiting for the owner's review
- **Card**: TIT-38 in Linear, part of TIT-5
- **Needs**: TIT-29 (done)

## Goal

Everything that later pages are made of exists once, can be seen on the component page in light and
dark mode, and is tested there.

## How it works today

The component page shows text, links, buttons, the error text and the data block. There are no form
fields, tables, status badges or messages.

## What is built

The card is not split, so there is one review.

### Form fields
- A label, the field, a help text and an error. The label belongs to the field: a click on it puts
  the cursor there, and a screen reader says it.
- A screen reader also says the help text and the error, and that the value is wrong.
- States on the page: empty with help, filled, reached by keyboard, with an error, switched off.

### Tables
- Column headings, amounts and hours at the right with digits of equal width, a total or net row.
- Two examples: invoices, and profit and loss with a positive and a negative net row. The sign of the
  amount and the text say what the colour says.
- On a phone each row is a block, and every value has the name of its column beside it.

### Status badges
- Draft, issued, paid and overdue. Each says its status in words.

### Messages
- Success, warning and failure, each with its own sign. The sign has a name, so a screen reader can
  say which kind it is. A failure is marked as an alert, the others as a status.
- A real screen reader has not been tried. Without scripts the message is already there when the page
  loads. So it is not certain that a screen reader says it by itself after the page has loaded.
- At the right on a desktop, centred on a phone.

### The automatic checks
- Fields are now also put into the keyboard state. Their border, ring and typed text are measured,
  and a field that looks the same when reached by keyboard fails the test.
- The accessibility check waits until a message has faded in.
- The two modes of the component page now stand side by side only from about 60rem, so a table has
  room in each.

## Decided in this card

Each one is open to change by the owner.

- **No close button on messages.** The app has no scripts. A button that closes without a script
  needs a trick that a screen reader does not understand as "close".
- **Messages are part of the page, they do not float.** A floating message without a close button
  would cover something for as long as the page is open.
- **Three kinds of message.** `DESIGN.md` has three colours with a meaning: success, warning, error.
- **A field with an error keeps its normal border.** `DESIGN.md` names only the text and the sign.
- **Only one-line fields.** The card names no other kind.
- **Tables hide their headings on phones**, and each value shows the name of its column instead.
- **Rows do nothing when pointed at**, because they cannot be clicked yet.

## What is not built

- No collapsible groups and no indented rows under a group.
- No dialogs and no navigation.
- No list to choose from, no text area, no checkbox.
- No close button, and no message on any other page than the component page.
- No new library. The three new icons are from Lucide 1.98.0, and `web/icons.html` has the notice.

## Test spec

Proposed by the agent. The owner confirms or changes them in the review; nothing is merged before.
No second company, because there is no real data yet.

The cases of TIT-29 also cover the new components: readable, accessible, keyboard, large text and no
fixed distances.

> **Title:** A screen reader says what a field is for and what is wrong with it
> **Situation:** I am logged in and use a screen reader. A field has a help text and an error.
> **Action:** I go to the field.
> **Expected:** I hear its label, the help text, the error and that the value is wrong. I see the
> error with a sign below the field.
> **Must not happen:** A field without an error is announced as wrong.

> **Title:** A click on a label puts the cursor into its field
> **Situation:** I am logged in and on the component page.
> **Action:** I click the label of a field.
> **Expected:** I can type into that field.
> **Must not happen:** The cursor lands in the field of the other mode.

> **Title:** On a desktop, amounts stand under their heading and line up on the right
> **Situation:** I am logged in on a desktop.
> **Action:** I look at a table with amounts.
> **Expected:** All amounts and the heading "Amount" end at the same place.

> **Title:** On a phone, each row of a table is a block that names its values
> **Situation:** I am logged in on a phone.
> **Action:** I look at a table of invoices.
> **Expected:** Each invoice is a block. Every value has the name of its column beside it. I do not
> have to scroll sideways.

> **Title:** A status badge says its status in words
> **Situation:** I am logged in. There are invoices that are draft, issued, paid and overdue.
> **Action:** I look at the table.
> **Expected:** I read "Draft", "Issued", "Paid" and "Overdue".
> **Must not happen:** Only the colour tells them apart.

> **Title:** A message says what kind it is, also to a screen reader
> **Situation:** I am logged in. I see the page, or I use a screen reader.
> **Action:** I read a message.
> **Expected:** I see its sign and its text. A screen reader finds the kind by name: success, warning
> or error. An error is marked as an alert.

## Subtasks

- [x] 1. This plan with the proposed test spec
- [x] 2. Components, component page and tests
- [ ] 3. Review against `REVIEW.md`, then the owner's review

## Open questions

- Is it right to have no close button on messages? The other way is to allow one small script.
- Should a field with an error also have a red border?
- Do the first forms need a list to choose from or a text area already now?

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · build · components and six tests; each test was seen failing with a fault built in on
  purpose, also the checks of field borders, rings and typed text
- 2027-01-01 · review · a fresh reviewer found two tests that passed although the column names or the
  error sign were hidden; both now fail then. The message case no longer promises that a screen reader
  announces it. Hours are now at the right, and the first column of profit and loss is "Item"
