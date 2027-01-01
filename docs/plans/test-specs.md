# All test specs in one place

- **Status**: built, waiting for the owner's review
- **Card**: [TIT-46](https://linear.app/titaniumcoder/issue/TIT-46), first of two cards
- **Needs**: TIT-48

## Goal

All cases that are valid now are in one folder, by business area, and can be checked regularly.
Today 77 cases are spread over 9 plans. One is a duplicate and is removed, so 76 remain.

## Decided by the owner on 2027-01-01

- Five areas: auth (everything around authentication and authorization), security, pages, components, printing.
- OpenSpec's format, without the tool OpenSpec. Linear stays.
- "Without login, the component page does not open" is removed, because "Every address needs a login, unless it
  is public" already covers it.
- New cases are written directly in the spec file. Links always go in both directions.
- Format and titles are checked on every pull request, in this card. The full check is a skill, in the second
  card, and its report goes only to the Inbox.

## What is built

### The specs

`docs/specs/<area>.md`. Each area has a few rules with MUST, and each rule has its cases. The rules are new
text, which the owner confirms.

| Area | Rules, with the number of cases | Cases |
|---|---|---|
| Auth | every page needs a login 3, back to the page I wanted 5, failed and foreign logins 3, log in with WorkOS and log out 3, cookies 1 | 15 |
| Security | HTTPS only 3, forms from other sites 5, security headers 7 | 15 |
| Pages | top bar 5, "Log out" on the phone 2, addresses that do not exist or accept no form 5 | 12 |
| Components | readable, accessible and usable by keyboard 5, sizes 2, component page 1, form fields 3, tables 2, status badges 1, messages 10 | 24 |
| Printing | what is on paper 4, page size and page breaks 5, print stylesheet 1 | 10 |

- Situation becomes GIVEN, Action becomes WHEN, Expected becomes THEN. "Must not happen" becomes the last
  lines, AND with "not".
- All titles stay, so no test changes.
- Auth gets 7 cases from the other areas: 4 from security and 3 from pages. Later it gets the cases about
  companies and roles.
- The login cases and their new wording are taken over from the trial.
- 12 more cases need a clearer wording: they say "home page" instead of "start page", or refer to another
  case, to a plan or to an old change. The owner sees each one before and after, and decides.

### The overview

`docs/specs/README.md`: the areas, what each covers, and a link to each spec. No results and no numbers of
cases, because they would soon be out of date.

### Links

- The spec links to its tests and its plans.
- Each test file and each plan links to its spec.
- The cases are removed from the plans, so each is in one place only.

### The checks on a pull request

One small Go program of our own, without a new library. It fails if

- a rule has no MUST or no case, or a case has no WHEN or no THEN
- a case has no test, a test has no case, or a title is there twice

### The working rules

`AGENTS.md` says where the cases are, shows the new format, and replaces step 2 of "How a card is built":
the owner writes the cases into the spec of the area, on the branch of the card.

## What is not built

- The skill and its report (second card).
- No change to the app or to what the tests check.
- Nothing of the tool OpenSpec. It is removed from the computer, and its files from the trial are deleted.

## Test spec

Confirmed by the owner on 2027-01-01: no new cases, because nothing new can be experienced in the
app. The 76 remaining cases are the spec. No second company, because there is no real data yet.

### Checked by hand before the merge

- [x] The 76 remaining titles are the same as before, and each is there once
- [x] The titles check fails for a removed case, a removed test and a title that is there twice
- [x] The format check fails for a case without THEN
- [x] Every link opens

## Subtasks

- [x] 1. Owner's review of this plan
- [x] 2. The five specs, the overview and the links
- [x] 3. The owner confirms the rules and the 12 new wordings
- [x] 4. The check, and the working rules
- [ ] 5. Review against `REVIEW.md`, then the owner's review

## Progress log

- 2027-01-01 · trial · login area and the wording of three cases, with OpenSpec's whole process
- 2027-01-01 · plan · written
- 2027-01-01 · plan · changed after the owner's review: area Auth, no OpenSpec, our own format check
- 2027-01-01 · report · the owner removed the duplicate case; the gaps in the tests are fixed separately
- 2027-01-02 · plan · approved by the owner, and built
- 2027-01-02 · review · the owner confirmed the rules and the 12 wordings
- 2027-01-02 · done · merged and live (#100)
- 2027-01-02 · the owner removed the program `cmd/checkspecs`, as it is more code and one more step on each pull
  request. The skill `/check-specs` compares the titles and the format instead
