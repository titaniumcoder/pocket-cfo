# Test specs

What Pocket CFO must do, by business area. The owner writes the cases, and each case has one test with the
same title.

| Area | What it covers |
|---|---|
| [Auth](auth.md) | logging in and out, getting back to the page I wanted, foreign logins and cookies |
| [Security](security.md) | HTTPS, forms from other sites, what a page may load and do |
| [Pages](pages.md) | the top bar, and addresses that do not exist |
| [Components](components.md) | readable, accessible, sizes, form fields, tables, status badges, messages |
| [Printing](printing.md) | what is on paper, page size and page breaks |

How a case is written is in [AGENTS.md](../../AGENTS.md), "Tests". `go run ./cmd/checkspecs` checks the format
and compares the titles with the tests. It also runs on every pull request.
