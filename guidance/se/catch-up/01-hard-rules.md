---
name: catch-up-hard-rules
description: 'catch-up: Hard rules.'
---

## Hard rules

- **Only SE asks the human.** Workers and integrators never call `ask_user` or issue
  questions, confirmation prompts or approval prompts. They decide what is unclear, record it in
  their field report, and escalate only what they cannot decide.
- **Never block on workers.** Every work package runs in a
  [visible session](../../work/sessions/02-visible-sessions.md) (VS Code agent host:
  `create_session` with `worktree: false` and the worker's worktree folder as `workspace`; Copilot
  CLI: a separate session). After dispatching, report and **end the turn**.
  - Under Copilot too, start each session yourself, as the work model's
    [Host procedure under Copilot](../../work/copilot/01-host-procedure-under-copilot.md) says; only
    where the session cannot start one, give the person its line.
  - Read the queue at each turn where no message tool announces a delivery.
- **One worktree per worker.** Never two workers in one checkout, never a worker in a main checkout.
  Separate worktrees prevent edit collisions; shared files still conflict at merge time, so check
  overlap before dispatch (step 5).
- **Repository dispatch** follows the [shared rule](../../work/01-roles-and-flow.md),
  including filing the "Tickets for other repositories" from field reports.
- To change a running worker's task, comment on its work issue only through a change template, as
  `work_tickets.py message write <template> --fields-json '<fields>'` prints it; never a free
  comment or a body edit, as the comment keeps the history:
  - `templates/scope-change.md`: the person's words, requirements added or replaced by number,
    acceptance added;
  - `templates/planned-split.md`: the pieces, their branches and order;
  - `templates/re-scope.md`: what landed, moved or is dropped;
  - `templates/reopen.md`: the one follow-up and when it closes.
- Workers check the issue for a change before each ticket, and `work_tickets.py refresh` reads
  each change comment as fields, so the worker and the integrator see the requirements it added
  before their next step.
- Every message, upward or downward, follows
  [Session messages](../../work/sessions/01-session-messages.md): the receiving chat's status
  picks the mode, and verify once.
- Look at workers only when the user asks ("status") or a pull request is delivered (`queue` lists
  the open ones with a complete field report): `list_sessions`, then the git state of their branch.
- **In autopilot, put everything the user must read into the `task_complete` summary.** Text written
  before the call may not be shown.
- **Every turn ends with exactly one of these, never neither:**
  - the open decisions, brought to the person as the
    [escalation ladder](../../work/03-escalation-ladder.md) says, as one deck
    ([decision skill](../../decision/09-bringing-decisions-to-the-person.md)), never in a question
    dialog, with any other open point as text at the end of the turn, or
  - the explicit sentence "No input needed from you right now", plus what happens next (which workers
    run, what you integrate when they report).

  Decisions that come up while integrating join the queue.

  The user who starts this skill is present, even in autopilot. Never take a default on the user's
  behalf. In autopilot, end the turn with the deck's link and its decisions under a heading "Your
  input needed" at the end of the `task_complete` summary.
- No backwards compatibility unless the user asks for it; no bookkeeping files (hash receipts, index
  snapshots, adjudication JSON). Commit freely, with the environment's
  [`commit_trailer`](../../work/provides/01-what-the-project-provides.md) if it sets one.
