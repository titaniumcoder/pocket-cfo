# Review priorities

The owner sets the priorities, and they change over time. A review matches each finding against these
lines from top to bottom, and the first match decides. "Always P0 here" is checked first.

## Always P0 here

- A user can see, change or delete data of a company they do not belong to
- Business data is read or written without the current company from the session
- A company id is taken from a form, URL or message without checking the membership
- A table with business data has no `company_id` or no row-level security
- A test case from the owner's spec was changed, dropped or reinterpreted without the owner
- A test from the spec is skipped, or passes without checking what the spec says
- An issued invoice or its PDF can change
- Something reaches a client without the owner's click
- AI output is saved without being checked by code, or decides an amount, rate or tax
- The same hours can be booked or invoiced twice
- A secret, or a client's data, ends up in the repo, a log or an error page

## Priorities

- P0: loses, duplicates or corrupts data; security hole
- P1: wrong hours, amounts, dates or rounding; a crash or wrong result in a realistic case
- P1: a library, tool or outside service was added without the owner's OK
- P1: does something the card's plan does not name, or leaves out something it does
- P1: new or changed text or controls have too little contrast, in light or dark mode: below 4.5:1
  for text, or below 3:1 for large text, borders of controls and the focus ring
- P1: the web styles use a fixed distance, size or colour instead of a variable, or a layout that
  does not adapt. Variables hold relative sizes. Fixed sizes are allowed only in the print styles
- P2: only fails in rare cases, or makes the next change risky
- P2: one business area uses another area's tables directly
- P2: an obvious part of accessibility is missing: a label or text alternative, use by keyboard, a
  visible focus, a sensible order of headings, or something is shown by colour alone
- P2: a new or changed page or component is not covered by the print styles (from TIT-40 on)
- P2: a new component is missing from the component page (from TIT-29 on)
- P2: a test repeats the structure of the code instead of checking business behaviour

## Don't report

- Style, naming, "could be cleaner": anything a tool or taste settles. The design rules above are
  not taste
- Missing test cases as findings. List them separately as questions; the owner writes the spec
- Problems that were there before the change, unless the change makes them worse
