# Plans

The spec (`docs/V2-SPEC.md`) says **what** to build, one feature per Board card. A plan
says **how** a feature gets built, and records how far it is. Plans are written before
the code, kept current while committing, and stay here afterwards as the record of the
feature.

## Rules

1. **One plan per feature**: `docs/plans/<ID>-<slug>.md` (e.g. `INV-1-invoice-totals.md`),
   written from `TEMPLATE.md` before the first line of code. A plan is reviewed like
   code: the owner may change it before or during the work.
2. **Subtasks are commits.** Every subtask is small enough to be exactly one commit, and
   every commit completes exactly one subtask. No commit without its subtask, no
   subtask spread over several commits.
3. **Every commit updates its plan, in the same commit**:
   - tick the subtask (`- [x]`);
   - add one line to the progress log: date, subtask number, a one-sentence summary of
     what the commit did (the commit itself is found with `git log -- <plan file>`; a
     commit cannot name its own hash);
   - update the status line and anything the work changed (decisions, open questions).
4. **Plans are living documents.** When the approach changes, change the subtasks and
   say why in the progress log. Never delete a done subtask; strike or replace open ones
   (`- [ ] ~~…~~ replaced by 5`).
5. **Status** is one of `planned`, `in progress`, `in review`, `done`, `dropped`, and
   matches the feature's Board card. Each commit also updates the card (`say`).
6. **Done** means every subtask ticked, `mix precommit` green, the spec feature marked
   done, the card shipped.
7. Decisions taken during the work go into the plan's **Decisions** section with the
   date and who decided; questions for the owner go to the Inbox and are listed under
   **Open questions** until answered.
