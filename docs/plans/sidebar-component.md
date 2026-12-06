# Sidebar component

- **Status**: approved, waiting for the squash-merge
- **Part**: `docs/plans/clients.md` (card 14)
- **Card**: crd_01M9438N4XGYPDTSYV3BEG3C5F
- **Pull request**: titaniumcoder/pocket-cfo#74
- **Needs**: none

## Goal

Any page can keep secondary details in a sidebar that a button opens, and it behaves
the same everywhere: the client page's Details first.

## Approach

- **Component**: `<.sidebar>` in `core_components.ex`, with `show_sidebar/2` and
  `hide_sidebar/2` as the trigger, the same way Phoenix pairs `show/2` and `hide/2`.

  ```heex
  <.button phx-click={show_sidebar("client-details")} aria-controls="client-details">
    Details
  </.button>

  <.sidebar id="client-details" title="Details">…</.sidebar>
  ```

  - `id` and `title` are required; the content is the inner block.
  - The trigger is any element with `phx-click={show_sidebar(id)}`, so a button, a
    link or a table row can open it. The component sets the dialog roles; the trigger
    adds `aria-controls`.
- **Behaviour**, taken from the client page and moved into the component:
  - it slides in from the right over a dimmed backdrop, and the page behind stops
    scrolling;
  - focus moves into it and stays inside while open (Phoenix's `<.focus_wrap>`);
  - the close button, a click on the backdrop and Escape close it, and focus goes
    back to whatever opened it (`JS.push_focus` / `JS.pop_focus`), so the trigger
    needs no id.
  - Escape now listens on the panel instead of the whole window, so pressing it
    while the sidebar is closed does nothing.
- **Who moves onto it**: the client page's Details sidebar. Its helpers
  `open_details` and `close_details` go away.
- **Not here**: a left-hand variant or a footer slot, until a page needs one.

## Subtasks

Each subtask is one commit on the card's branch; the pull request is squash-merged
into one commit on `v2`.

- [x] 1. This plan; card 13 marked done in the part plan.
- [x] 2. `<.sidebar>` with `show_sidebar/2` and `hide_sidebar/2`; component tests.
- [x] 3. The client page's Details sidebar uses it.
- [x] 4. Pull request and guided review; no browser run, the review server stays off
  until the owner asks. Approved.

## Done when

- `<.sidebar>` renders a closed dialog with its title, close button and content.
- `show_sidebar/2` and `hide_sidebar/2` open and close it, moving focus in and back.
- The client page's tests pass with the Details sidebar on the component.
- `mix precommit` is green.

## Decisions

- 2026-12-06 Focus returns to whatever opened the sidebar (push and pop focus), not to
  a fixed id (Claude, for review).
- 2026-12-06 Focus stays inside the open sidebar, as it is a modal dialog (Claude, for
  review).

## Open questions

- none

## Progress log

One line per commit, newest last.

- 2026-12-06 · subtask 1 · plan written; card 13 done in the part plan
- 2026-12-06 · subtask 2 · `<.sidebar>`, `show_sidebar/2` and `hide_sidebar/2` in core components (focus wrap, push and pop focus, Escape on the panel); 4 component tests
- 2026-12-06 · subtask 3 · client Details sidebar on `<.sidebar>`; `open_details` and `close_details` removed; the close button is `#client-details-close`
- 2026-12-06 · subtask 4 · pull request and guided review
- 2026-12-06 · subtask 4 · approved by the owner; pull request link filled in; squash-merge next
