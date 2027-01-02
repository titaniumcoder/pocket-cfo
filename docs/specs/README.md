# Test specs

What Pocket CFO must do, by business area. The owner writes the cases, and each case has one test with the
same title.

| Area | What it covers |
|---|---|
| [Auth](auth.md) | logging in and out, getting back to the page I wanted, foreign logins and cookies |
| [Companies](companies.md) | which companies and users there are |
| [Security](security.md) | HTTPS, forms from other sites, what a page may load and do |
| [Pages](pages.md) | the top bar, and addresses that do not exist |
| [Components](components.md) | readable, accessible, sizes, form fields, tables, status badges, messages |
| [Printing](printing.md) | what is on paper, page size and page breaks |

How a case is written is in [AGENTS.md](../../AGENTS.md), "Tests". The skill `/check-specs` compares the cases with
the tests and sends a report.

## Known gaps

Here the owner has accepted that a test checks less than its case says. `/check-specs` reports all other gaps.

- [A printed page is A4 with a margin on all sides](printing.md): the amounts on the right are not measured,
  because Chrome shrinks a page that is too wide.
- [Messages float over the page and move nothing in it](components.md): large text is tried only on the phone.
- [A form sent without a login does nothing](auth.md): that the form is not carried out can be tested only when a
  form saves something.
- [On paper everything is light, whatever mode the app is in](printing.md): the test sets the dark mode itself until
  the app has a switch (TIT-39).
