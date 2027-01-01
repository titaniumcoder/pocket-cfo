# Print stylesheet

- **Status**: done, live since 2027-01-01 (#97)
- **Card**: TIT-40 in Linear, part of TIT-5
- **Needs**: TIT-38 (done)

## Goal

Every page of Pocket CFO can be printed, or saved as a PDF from the browser, and looks like a
document: light, without controls, on A4, with tables that break in the right places.

## How it works today

There are no print styles. A printed page has the top bar and the buttons, can be dark, and a table
can break anywhere.

## What a user notices

Printing a page gives A4 with a margin of 15 mm:

- Always light, on white, whatever mode the app is in.
- No top bar, no buttons, no tooltips, no "Back to the start".
- No boxes around the parts of a page. Text uses the whole width, at about 10 points.
- A table repeats its column headings on each page. A row is never cut in two. The total stays with
  the last row. A heading stays with what follows it.
- The table looks like on a desktop, also when printed from a phone or with large text.
- The component page prints every component once, from its light side.

## What is built

- `web/print.css`, linked on every page with `media="print"`. It has its own address with a version,
  its own checksum, and is public like `/app.css`. Both files share the code for this
  (`internal/ui/files.go`).
- `app.css` changes in one way: the three rules for phones now say `screen`. So they never apply
  on paper.
- The class `screen-only` for parts that make no sense on paper.
- For the tests: `internal/testkit/paper.go` makes the PDF with Chrome and reads which words are on
  which page. No new library or tool.

## Decided in this card

Each point is open to change by the owner.

- **A4, always upright, with 15 mm margins.** The usual paper in Switzerland and Germany. Chrome then
  prints upright even when landscape is asked for. A wide table that needs landscape gets its own rule
  with the card that brings it.
- **Link addresses are not printed.** The links lead to pages that need a login.
- **The text is about 10 points** (`83.333%`), and still grows with the user's text size.
- **The component page prints only its light side.** On paper both sides are light, so the second one
  would repeat the components. The list of dark colours with their contrast is not printed.
- **Colours stay.** Nothing depends on them: a badge has its word and now a frame, a net row has its
  text and sign, each kind of message has its own sign.
- **No boxes on paper.** A box would be left open at the end of a page.
- **Blocks instead of grids on paper.** With grids, Chrome printed the second table of the component
  page on top of the first one.
- **Form fields are printed**, with what is typed in them.

## Which browsers

Checked on 2027-01-01 with MDN's browser data, and tested only in Chrome.

- **Chrome**: everything above.
- **Firefox and Safari** know `break-after: avoid` and `break-before: avoid`, but do not act on them.
  There a heading can end up alone at the bottom of a page, and a total alone at the top of one.
  Safari before 18.2 also ignores the paper size and margins.

## What later cards must know

- A new control that is not a button needs the class `screen-only`. This matters for the light and
  dark switch (TIT-39), if it is ever made of something else than buttons.
- A new page is checked on paper too (`REVIEW.md`).
- A PDF of an invoice (TIT-21) keeps these page breaks only if the tool behind it acts on them.

## What is not built

- No PDF files made by the app (TIT-21).
- No "Print" button.
- No page numbers, no header or footer of our own.
- No new library.

## Test spec

Proposed by the agent. The owner confirms or changes them in the review; nothing is merged before.
No second company, because there is no real data yet.

The tests print with Chrome. Where they need a long table, they repeat a row of the table on the
component page in the browser. The app has nothing only for the tests.

> **Title:** On paper everything is light, whatever mode the app is in
> **Situation:** My system is in dark mode, or I chose dark mode.
> **Action:** I print a page of the app.
> **Expected:** Dark text on white paper, on every page.

> **Title:** On paper there are no menus and no buttons
> **Situation:** I am on any page, before or after the login.
> **Action:** I print it.
> **Expected:** I see the content of the page.
> **Must not happen:** The top bar, a button, a tooltip or "Back to the start" is printed.

> **Title:** The component page prints each component once
> **Situation:** I am logged in.
> **Action:** I print the component page.
> **Expected:** Each component is there once.

> **Title:** A status, a total and a message are clear without colours
> **Situation:** I print in black and white, without background colours.
> **Action:** I read the page.
> **Expected:** Each status badge has its word and a frame. Each net row says what it is and has its
> sign. The three kinds of message have three different signs.

> **Title:** A printed page is A4 with a margin on all sides
> **Situation:** A page with a long table.
> **Action:** I print it.
> **Expected:** Every page is A4, and nothing of the table is in the margin.

> **Title:** A long table repeats its headings on each page and keeps every row whole
> **Situation:** A table is longer than a page, and its rows have several lines.
> **Action:** I print it.
> **Expected:** Each page with rows of the table has the column headings. Each row is on one page.

> **Title:** The total of a table is never alone on a page
> **Situation:** A long table ends near the end of a page.
> **Action:** I print it.
> **Expected:** The total is on the same page as the last row.

> **Title:** A heading is never left alone at the end of a page
> **Situation:** A heading or the title of a table is near the end of a page.
> **Action:** I print it.
> **Expected:** What follows it is on the same page.

> **Title:** A narrow screen or large text does not give the phone layout on paper
> **Situation:** I use a phone and have set large text.
> **Action:** I print a page with a table.
> **Expected:** The table has its headings above and each row side by side.

> **Title:** A print stylesheet that was changed on the way is not used
> **Situation:** Somebody changes the print stylesheet between the app and my browser.
> **Action:** I open the app.
> **Expected:** The changed stylesheet has no effect.

Not covered by a test:

- The page "Form not accepted" and the login page with an error message on paper.
- A single table row that is longer than a page.
- Chrome's own print window, Firefox, Safari and a real printer.

## Subtasks

- [x] 1. The stylesheet and the proposed tests
- [x] 2. Owner's review of this plan, the test spec and the code
- [ ] 3. The owner prints the component page once, on paper (not reported when the card was closed)

## Open questions

- none. The card was approved as built: headings and totals are kept in place in Chrome only, and the
  component page prints "Light mode" as its heading.

## Progress log

- 2027-01-01 · plan and build · written and built together, as the owner asked for the whole of
  TIT-5. Each test was seen failing with a fault built in on purpose
- 2027-01-01 · review · a fresh reviewer found nothing serious and no change on the screen. Fixed: the
  frame of a field was cut off at the edge, a colour sample was white instead of its colour, and the
  plan now says that landscape is not possible
- 2027-01-01 · review · approved by the owner, who chose: always upright A4. The PDF work of version 1 has
  its own card, TIT-42
- 2027-01-01 · TIT-39 · the switch between light and dark is not built now, so this card no longer sits
  on top of it
- 2027-01-01 · on top of the changes to TIT-38 · both stylesheets and the script are served by the same
  code. A close button is not printed, and a success message that has disappeared stays away on paper
- 2027-01-01 · on top of the floating messages of TIT-38 · on paper messages stand above the content, so
  they hide nothing
- 2027-01-01 · merge · the changes after the first approval approved by the owner; merged and live (#97)
- 2027-01-01 · closed with TIT-5
