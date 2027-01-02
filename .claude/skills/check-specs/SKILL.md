---
name: check-specs
description: Check whether each test proves its whole case in docs/specs, find cases that contradict each other, and send the owner a report.
disable-model-invocation: true
---

# Check the specs against the tests

The owner wants to know where a green test proves less than its case says. Report and ask: the specs, the tests and
the app stay as they are. Breaks happen only in a **throwaway copy** in the scratch folder.

## 1. Run everything

Compare the specs with the tests by a small script in the scratch folder, not by eye. Each `#### Scenario:` title has
exactly one test with the same title, each test has a case, and no title is there twice. Each rule has a MUST and at
least one case, and each case has a WHEN and a THEN. What does not fit goes into part 2 of the report.

Then run `go test -count=1 -json ./...` with the output in the scratch folder. Note the
commit, and whether the project has uncommitted changes. Parse the output as JSON. There, a test has the title of its
case with `_` instead of spaces.

Run a failing test again alone. If it passes then, report it as unreliable, not as failing. Look in `docs/plans/backlog.md` for a card
about it first.

Done when every case and every test is matched or reported, and every case has a result.

## 2. Read each case next to its test

Go through `docs/specs/`, one area after the other. Take a case apart: each condition in GIVEN, each action in WHEN and
each claim in THEN and AND. For each part, find the line in the test, or in `internal/testkit`, that does or checks it.
A part without such a line is a **suspected gap**. Typical ones:

- The test looks at one example, and the case says "each", "every" or "all".
- The test asks for a name or a role, and the case says that I see something.
- A script does what the case says I do, such as setting the focus instead of pressing Tab.
- One of several situations is missing: phone, dark mode, large text, a second page.
- The check would also pass if nothing were there.

A claim about the test itself, such as "no rule is switched off", is settled by reading. Note separately each case that
is **not true today**: the app does something else than the case says, whatever its test expects.

Done when every part of every case has its line or is a suspected gap.

## 3. Prove the gaps

Leave out what is in "Known gaps" in `docs/specs/README.md`, but only that point: the same case can have other gaps. For
each other suspected gap, make the break in the app that the test should notice. A break is a **realistic mistake**: what a
normal change could do without anybody noticing, such as a forgotten page, a wrong colour or a lost line. Look at the code
first. What one place does for all pages does not go wrong on a single page.

1. Copy the files that git knows, with uncommitted changes, to the throwaway copy. Keep any backup outside of it.
2. Show each break with a small test of your own inside the copy, once with and once without the break. Remove the small
   tests afterwards.
3. Put in all breaks that do not disturb each other, and run all tests. If a test fails, find the break that caused it,
   take it out or make it smaller, and run again, because it can hide the others.

A break that is there and that no test noticed is a **proven gap**. Decide for each one:

- **Worth fixing**: the mistake is realistic, and it would hurt a user, the security or what we send to clients.
- **Small**: everything else. If no realistic mistake leads there, it is small, even when it is easy to prove.

If another test noticed the break for the right reason, the app is protected: dismiss the gap. If no break can be made, the
gap stays suspected, with the reason.

Done when every suspected gap is proven, dismissed or has its reason.

## 4. Look for conflicts

Compare the cases and rules of all areas with each other:

- **Contradiction**: two cases cannot both be true, or one is true only under a condition it does not name.
- **Duplicate**: a case is fully contained in another one.
- **Title**: it promises more than the case, or something else.
- **Not readable alone**: the case needs another case, a plan or an old change to be understood, or uses a second name for
  the same thing.
- **Known gap out of date**: the reason for a known gap is gone.

Done when each rule has been compared with the rules of every area, and each case with the cases it could touch.

## 5. Report

Delete the throwaway copy and check that `git status` is the same as at the start.

Send the report to the Plannotator Inbox, in the simple English of the plans: a message with parts 1 to 6, and the full
report with all parts as an attachment from the scratch folder. Keep this order. A part without findings is one line, such
as "No failing tests". Each case links to its spec.

1. **In short**: the commit, how many cases, how many are proven completely, and what is new since the last report in the
   Inbox
2. **Failing tests**, unreliable tests, cases without a test, tests without a case, mistakes in the
   format, and cases that are not true today
3. **Proven gaps**: first those worth fixing, with the case, what was broken, and what the test does not look at. Then the
   small ones, one line each
4. **Suspected gaps**: what is not checked, and why there is no proof
5. **Conflicts**
6. **Known gaps**: one line each
7. **Okay**: a table with the number of cases for each area, then their titles

Ask what to do with the new findings, with your recommendation: fix the test, change the case, or accept it as a known gap.
One question for each decision, not for each finding, and eight at most. For a changed case, show the text before and
after.
