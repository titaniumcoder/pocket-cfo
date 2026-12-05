# Plans

The Board says **what** to build: one card per piece of work. A plan says **how** a card
gets built, and records how far it is. Plans are written before the code, kept current
while committing, and stay here afterwards as the record of the card.

A larger part of the product (for example `clients.md`) has a **part plan**: the graph
of its cards, what each needs first, and the decisions taken for the part. It is
updated whenever one of its cards changes column. `docs/V2-SPEC.md` is the starting
reference for what v2 should do; it is not kept up to date, and new work goes on the
Board and into plans, not into the spec.

## Rules

1. **One plan per card**: `docs/plans/<card-slug>.md` (e.g. `client-form.md`), written
   from `TEMPLATE.md` before the first line of code. A plan is reviewed like code: the
   owner may change it before or during the work.
2. **One pull request per card, squash-merged.** A card is built on its own branch and
   reviewed as one pull request; the owner merges it with a squash, so every card is
   **exactly one commit on `v2`**. The pull request title follows Conventional Commits
   (`feat: client form`) and is what GitHub offers as the squash commit's message.
3. **Subtasks are commits on the card's branch.** Every subtask is small enough to be
   exactly one commit there, and every commit completes exactly one subtask. They make
   the work reviewable step by step inside the pull request; the squash folds them into
   the card's one commit.
4. **Every commit updates its plan, in the same commit**:
   - tick the subtask (`- [x]`);
   - add one line to the progress log: date, subtask number, a one-sentence summary of
     what the commit did;
   - update the status line and anything the work changed (decisions, open questions).
5. **Plans are living documents.** When the approach changes, change the subtasks and
   say why in the progress log. Never delete a done subtask; strike or replace open ones
   (`- [ ] ~~…~~ replaced by 5`).
6. **Status** is one of `planned`, `in progress`, `in review`, `done`, `dropped`, and
   matches the card's Board column. Each commit also updates the card (`say`). When the
   pull request is ready, the card moves to In review with the pull request linked, and
   the owner gets a guided review in the Inbox.
7. **Done** means every subtask ticked, `mix precommit` green, the part plan updated,
   the pull request squash-merged by the owner, the card shipped. Agents never merge.
8. Decisions taken during the work go into the plan's **Decisions** section with the
   date and who decided; questions for the owner go to the Inbox and are listed under
   **Open questions** until answered.
