# Remaining components on the component page

- **Status**: done, live since 2027-01-01 (#95); the owner confirmed all 16 cases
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
- A field with an error also has a red border. With the keyboard, a gap separates it from the ring.
- States on the page: empty with help, filled, reached by keyboard, with an error, with an error and
  reached by keyboard, switched off.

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
- They float one below the other, with a soft shadow. On a desktop they are at the top right: below
  the top bar, and at the top of the screen when the page is scrolled.
- On a phone they are at the bottom of the screen and as wide as it. The close button has no border
  there.
- They take no place in the page, so nothing in it moves when one comes or goes.
- The empty area beside them can be clicked. A stack higher than 60 % of the screen scrolls.
- Each has a close button. After closing by keyboard I am on the next message's button, or the one
  before, or at the start of the content.
- A success disappears after 8 seconds: long enough to read a short sentence twice. It stays while
  the mouse is on it or the keyboard is in it. Then its place is given up (on a desktop the ones
  below move up, on a phone the ones above move down), but not while the mouse or the keyboard is on
  any message.
- The component page shows every state for good, so its messages stay. "Show real messages" shows
  the same page with real floating ones, and there the success disappears.

### Script or not

Only the close button needs a script (`web/app.js`). The timer is plain CSS.

| Way to close without script | Why not |
|---|---|
| `popover` with `popovertargetaction="hide"` | A popover is hidden until a button or a script opens it. The message must be there when the page arrives |
| `command` and `commandfor` | Only open or close popovers and dialogs, so the same problem. New since December 2025 |
| `<dialog open>` with `<form method="dialog">` | Closes without script, but a screen reader hears a dialog, not a notice. `role="status"` is not allowed on a dialog. Nothing says where the focus goes after closing |
| A checkbox or `details` with CSS | A screen reader hears a checkbox or "expanded", not "close" |

With a script, the button removes the message and keeps the keyboard focus. A double-click or a held
key closes only one message. The server sends the button hidden and the script shows it. So without
JavaScript, or when the script does not arrive, there is no dead button, and everything else works.
The place of the button is kept, so nothing jumps.

The disappearing is two CSS animations with a delay, paused on hover and focus: one hides the
message, one gives up its place. The floating is `position: sticky`. The fade-in is
`@starting-style`. No new script.

The policy of TIT-34 gets `script-src 'self'`. Its test "Every answer of the app carries the
security headers" holds the policy as text, so that text got these words too. The case itself is
unchanged.

### The automatic checks
- Fields are now also put into the keyboard state. Their border, ring and typed text are measured,
  and a field that looks the same when reached by keyboard fails the test.
- The accessibility check waits until a message has faded in.
- A button that is only a sign, without a border or a fill of its own, is measured by its sign: it
  needs 3:1 against what is behind it.
- The disappearing and the keyboard tests use real waiting or a faster clock of Chrome.
- The two modes of the component page now stand side by side only from about 60rem, so a table has
  room in each.

## Decided in this card

Each one is open to change by the owner.

- **Close button on messages**, owner on 2027-01-01: "A close button with script and info level
  messages should disappear after some seconds on their own too". And: "Also verify that we really
  use modern CSS and tools. JavaScript is needed but last resort."
- **Only success counts as "info level"** and disappears. The app has success, warning and error.
- **8 seconds.** Enough for a short sentence, also for slow readers.
- **Messages float**, owner on 2027-01-01: "Floating at the top right". And: "I mean if there are
  multiple messages they will just float and ideally there is nothing but dont enforce it. Also about
  the 8 seconds: create a new issue in linear for a later Settings page and that goes there too."
  Read as: several messages float one below the other; ideally nothing lies under them, but this is
  not enforced. The time stays 8 seconds until the Settings page.
- **A soft shadow, only for messages**, owner on 2027-01-01. Only floating messages have it. The
  samples on the component page lie in the page, so they have none.
- **Messages at the bottom on phones**, owner on 2027-01-01: "There must be a better possibility on
  the phone because that is disturbing" (a message hid the page title). From pictures of three ways:
  "A · At the bottom".
- **The stack is at most 60 % of the screen high.** CSS does not know how high the top bar is. With
  large text the bar is high, and the rest of the stack must still be on the screen.
- **The place of a success is given up later while any message is used**, so nothing moves under the
  pointer. It can stay empty for up to 8 seconds after I left the messages.
- **The page scrolls further for the keyboard** (`scroll-margin` on what is in the content), so that
  what it reaches is not under a message.
- **A field with an error has a red border**, owner on 2027-01-01: "Red border too".
- **Three kinds of message.** `DESIGN.md` has three colours with a meaning: success, warning, error.
- **Only one-line fields.** The card names no other kind.
- **Tables hide their headings on phones**, and each value shows the name of its column instead.
- **Rows do nothing when pointed at**, because they cannot be clicked yet.

## What is not built

- No collapsible groups and no indented rows under a group.
- No dialogs and no navigation.
- No list to choose from, no text area, no checkbox.
- No message on any other page than the component page.
- No TypeScript. There is a card for it.
- No new library. The four new icons are from Lucide 1.98.0, and `web/icons.html` has the notice.

## Limits

- In a background tab the time probably runs on, so a success can be missed.
- A message can lie over content. It can always be closed.
- What the keyboard reaches near the top of the page (on a phone: near its end) cannot be scrolled
  out from under a message. It can be hidden completely until the message is closed (WCAG 2.4.11 is
  then not met).
- On a phone a message can lie over a button at the bottom until it is closed.
- A touch screen has no pointer before the tap. When a success disappears, a message above it can
  move just as the finger goes to it.
- The home bar of an iPhone: the viewport tag has no `viewport-fit=cover`, so Safari keeps the page
  above it. The room the style leaves for it counts only with that. Not tried on an iPhone.
- A bottom menu bar for phones (`DESIGN.md`, not built) needs the messages above it.
- The scrolling for the keyboard was tried in Chrome only. Safari and Firefox may not do it.
- On paper a floating message would lie over the content. The print stylesheet must put the messages
  back into the page.
- A double-click is recognised by the click count of the browser. The test sends that count itself.

## Test spec

Proposed by the agent. The owner approved the first 14 cases in the review on 2027-01-01. No second
company, because there is no real data yet.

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

> **Title:** I close a message with its button
> **Situation:** I am logged in. A success, a warning and an error are shown.
> **Action:** I click the close button of each.
> **Expected:** That message is gone, the others stay. The button is at least 2.5rem high and wide
> and is called "Close message". A success still disappears after I closed the others.
> **Must not happen:** A double-click closes two messages.

> **Title:** After I close a message by keyboard, I go on from where it was
> **Situation:** I use the app without a mouse.
> **Action:** I close the middle message, then the others. Another time I hold Enter, and another
> time I close after the success has disappeared.
> **Expected:** I am on the button of the next message, or of the one before, and it can be seen.
> After the last one I am at the start of the content, and Tab leads to the first link there.
> **Must not happen:** Holding Enter closes more than one message.

> **Title:** A success message disappears by itself, warnings and errors stay
> **Situation:** A success, a warning and an error are shown.
> **Action:** I wait 10 seconds.
> **Expected:** After 5 seconds all are there. After 10 seconds the success is gone.
> **Must not happen:** A warning or an error disappears.

> **Title:** A message does not disappear while I am on it
> **Situation:** A success message is shown.
> **Action:** I keep the mouse on it, or the keyboard focus in it, longer than its time. Then I
> leave it.
> **Expected:** It stays while I am on it, and disappears afterwards.

> **Title:** With less motion asked for, a message is just there and still goes away
> **Situation:** My system asks for less motion.
> **Action:** A page with messages appears.
> **Expected:** They do not fade in. The success still disappears.

> **Title:** Without JavaScript, or when the script does not arrive, a message has no button that does nothing
> **Situation:** JavaScript is off in my browser, or the browser refuses the script.
> **Action:** A page with messages appears.
> **Expected:** I see the messages without a close button. The success still disappears.

**Proposed by the agent, confirmed by the owner on 2027-01-01.** Replaces the approved case "A message covers
neither the top bar nor anything I can use", which no longer fits floating messages.

> **Title:** Messages float over the page and move nothing in it
> **Situation:** I am on a desktop, or on a phone, also with the text set to 200 %.
> **Action:** A page with messages appears. I scroll, and I close them.
> **Expected:** On the desktop the messages are at the top right, below the top bar. On the phone
> they are at the bottom, as wide as the screen. One lies below the other, and they stay on the screen
> when I scroll. The top bar and every message can be used. On the desktop I can click the page beside
> a message. A tooltip of the top bar lies above the messages.
> **Must not happen:** Something in the page moves when a message comes or goes.

> **Title:** A field with an error has a red border, also when reached by keyboard
> **Situation:** A field has an error, in light or dark mode.
> **Action:** I look at it, then go into it.
> **Expected:** Its border is red. With the keyboard ring around it, I still see the red border.
> **Must not happen:** A field without an error has a red border.

**Two more, proposed by the agent, confirmed by the owner on 2027-01-01.**

> **Title:** A success that has disappeared leaves no gap, and nothing moves while I am on a message
> **Situation:** A success, a warning and an error are shown.
> **Action:** I keep the mouse or the keyboard on the warning until the success has disappeared.
> Then I leave. Another time, on a phone, the success is below the warning.
> **Expected:** The warning stays where it is. After I left, it moves up to where the success was, on
> the phone down.
> **Must not happen:** A message moves under my mouse or my keyboard.

> **Title:** What I reach by keyboard further down is not hidden under a message
> **Situation:** I have scrolled down, and a field lies behind a message.
> **Action:** I go to the field by keyboard. Another time I go back through the messages with
> Shift+Tab, and I type into a field that I clicked near a message, on a desktop and on a phone.
> **Expected:** I can see the field, and the button of each message I am on.
> **Must not happen:** Going to the button of a message scrolls the page. Typing makes it jump.

## Subtasks

- [x] 1. This plan with the proposed test spec
- [x] 2. Components, component page and tests
- [x] 3. Review against `REVIEW.md`, then the owner's review
- [x] 4. The two changes the owner asked for
- [x] 5. Owner's review of the two changes and the cases
- [x] 6. Floating messages
- [x] 7. Messages at the bottom on phones, with a shadow
- [x] 8. Owner's review of the floating messages and the three proposed cases

## Open questions

- none for this card. A list to choose from and a text area are not built; the card of the first form
  that needs one decides.

## Progress log

- 2027-01-01 · plan · written
- 2027-01-01 · build · components and six tests; each test was seen failing with a fault built in on
  purpose, also the checks of field borders, rings and typed text
- 2027-01-01 · review · a fresh reviewer found two tests that passed although the column names or the
  error sign were hidden; both now fail then. The message case no longer promises that a screen reader
  announces it. Hours are now at the right, and the first column of profit and loss is "Item"
- 2027-01-01 · review · approved by the owner with two changes: close button with disappearing
  success messages, and a red border
- 2027-01-01 · build · both built, with eight more proposed cases; each was seen failing with a fault
  built in on purpose
- 2027-01-01 · review · a fresh reviewer's findings fixed: a double-click or a held Enter closed more
  than one message; a refused script left a dead button; the keyboard test did not prove the order
- 2027-01-01 · review · approved by the owner with all 14 cases; the owner decided that messages float
- 2027-01-01 · build · floating messages, without new script; the changed and new cases were seen
  failing with a fault built in on purpose
- 2027-01-01 · review · a fresh reviewer's findings fixed: typing and Page Down moved the page, and
  Shift+Tab reached a hidden button; a wide message covered the "Log out" tooltip
- 2027-01-01 · build · on the owner's wish a shadow, and messages at the bottom on phones; the new
  checks were seen failing with a fault built in on purpose
- 2027-01-01 · review · floating messages approved by the owner, with the three new cases
- 2027-01-01 · fix · GitHub's wider font showed that an email address did not fit its field on a phone
  with the text at 200 %. The space at the sides of a field no longer grows with the text there
- 2027-01-01 · merge · the fix approved by the owner; merged and live (#95)
- 2027-01-01 · closed with TIT-5
- 2027-01-02 · TIT-48 · the tests now check all of four cases: signs, tables on the phone, closing on the
  phone, and the Tab key
