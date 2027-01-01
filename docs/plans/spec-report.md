# Check the specs against the tests, with a report

- **Status**: built, waiting for the owner's review
- **Card**: [TIT-46](https://linear.app/titaniumcoder/issue/TIT-46), second of two cards
- **Needs**: nothing, the first card is live (#100)

## Goal

The owner starts a skill and learns where the tests prove less than the specs say, and where specs contradict
each other. `cmd/checkspecs` already compares the titles on every pull request. The skill looks at the content.

## Decided by the owner

- The full check runs only when the owner starts it.
- The report goes only to the Inbox. It is not saved in the project.
- Gaps and conflicts come first, and what is okay comes after them.

## What is built

One file, `.claude/skills/check-specs/SKILL.md`. It is in this project only, so it does not show up in others,
and it is marked as explicit: Claude cannot start it by itself. The owner types `/check-specs`.

### What the skill does

1. It runs `cmd/checkspecs` and all tests, and notes the result of each case.
2. It reads each case next to its test: does the test do what WHEN says, and check all of THEN and AND?
3. It tries to prove each gap it suspects: it breaks the app on purpose in a throwaway copy, makes sure that
   the break is there, and runs the tests. If they still pass, the gap is proven.
4. It compares the cases and rules of all areas: contradictions, duplicates, titles that say something else
   than their case, and cases that cannot be read on their own.
5. It sends the report and asks what to do with each new finding.

It never changes a test, a spec or the app. What the owner decides becomes a card or a pull request as usual.

### The report

In this order. A part without findings is one line, such as "No failing tests".

1. **In short**: how many cases, how many are proven completely, and what is new
2. **Failing tests**, cases without a test, and cases that are not true today
3. **Proven gaps**: first those worth fixing, with what was broken and what the test does not look at, then the
   small ones, one line each
4. **Suspected gaps**: found only by reading, with the reason why there is no proof
5. **Conflicts** between cases: contradictions, duplicates, unclear wording
6. **Known gaps**: accepted by the owner, one line each
7. **Okay**: the number of cases for each area, and then their titles

Each case links to its spec.

### Known gaps

A new part "Known gaps" in `docs/specs/README.md`, so that a report does not ask again about what the owner
has already decided. It starts with these:

- "A printed page is A4 with a margin on all sides": the amounts on the right are not measured, because Chrome
  shrinks a page that is too wide.
- "Messages float over the page and move nothing in it": large text is tried only on the phone.
- "A form sent without a login does nothing": that the form is not carried out can be tested only when a form
  saves something.
- "On paper everything is light, whatever mode the app is in": the test sets the dark mode itself until the app
  has a switch (TIT-39).

## What is not built

- No run by itself, neither at fixed times nor on pull requests.
- No new library or tool, and no change to the app or its tests.

## Test spec

Proposed by the agent, for the owner to confirm: no cases, because the skill is not part of the app. Checked by
hand before the merge, in a throwaway copy:

- [x] A test that no longer checks a part of its case is reported as a proven gap
- [x] Two cases that contradict each other are reported as a conflict
- [x] A known gap is only in the part "Known gaps"
- [x] After a run, nothing in the project has changed
- [ ] The owner gets a real report of all specs and finds it useful

## Subtasks

- [x] 1. Owner's review of this plan
- [x] 2. The skill and the known gaps
- [x] 3. The checks by hand, and a first real report
- [ ] 4. Review against `REVIEW.md`, then the owner's review

## Progress log

- 2027-01-02 · plan · written, and approved by the owner
- 2027-01-02 · trial · a fresh agent followed the skill in a copy with one hidden gap and one hidden contradiction,
  and found both. It also proved many gaps with unlikely mistakes, so the skill now asks for realistic mistakes and
  separates gaps worth fixing from small ones. The changed text has not been run again
- 2027-01-02 · done · merged and live (#101)
- 2027-01-02 · `cmd/checkspecs` is removed, so the skill also compares the titles and the format
