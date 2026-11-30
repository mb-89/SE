---
name: work-friction-and-observation
description: 'The work model: Rules for all roles, Friction and observation.'
---

### Friction and observation

Every agent reports all friction in its field report or equivalent final report, including
waiting, polling, limited tooling, workarounds and retries. For each, record the evidence,
impact and outcome; say `None` only when there truly was none
([wrk-010](../rules/wrk/wrk-010.md)).

Field reports use the existing standing question "What goes badly, each with its moment in
the log?", even when a workaround ultimately succeeded. Other final reports include the same
account without needing a new report format. Existing reports keep their recorded inputs.

Prefer callbacks, subscriptions and completion notifications to polling
([des-019](../rules/des/des-019.md)).
Unnecessary broad or repeated polling is prohibited. If no event interface exists, query only
the specific object, with an explicit deadline and bounded attempts, and report why it was needed.

Doors should expose targeted, filtered or incremental queries where sensible, rather than make
callers scan the whole universe. For example, read one task's status or changes since a known
revision, not every task repeatedly. Record a missing event or query interface as tooling friction.

### Done work leaves nothing behind

The owner: "Delete the branch when you're done, delete the session when you're done, delete the
work tree when you're done. It applies to everything that has to do with SE or is managed by SE."
One rule, in every project SE works on, whatever it delivers:

- **A worktree** goes after integration, as [Worktrees](worktrees/01-worktrees.md) says.
- **A branch** is the claim: the claim pushes it, and the branch-cleanup sweep deletes it once the
  claim is stale and it holds no commit beyond the integration branch ([the claim](worktrees/01-worktrees.md)).
- **A branch** goes when its pull request closes, through the project's `branch-cleanup` workflow,
  as a cloud session cannot delete a ref itself: the closed pull request's head at once, and in
  its sweep every other branch whose commits are all on the integration branch or that a closed
  pull request keeps ([docs/running.md "Workflows"](../../docs/running.md#workflows)).
  - Nothing unmerged is deleted on its own: a branch with commits nothing else keeps stays for the
    person, and the start report lists it with every other leftover
    ([docs/fleet.md "Leftovers"](../../docs/fleet.md#leftovers)), with the one `ref-maintenance`
    run that deletes them.
- **A session** goes when its work has landed or it is drained:
  - SE archives each session it started (a reviewer, a retro, a researcher, a spike, an
    integrator drained of work) once its work has landed or nothing more is needed from it;
  - an integrator archives each worker it landed, right after the landing.

A miss is visible: the start report's `Leftovers:` line names what is still there a day after it
last changed, by kind. The start's hook cannot read sessions, so SE adds them after each start
from `list_sessions` (`work_tickets.py leftovers --sessions`).

### Notes, reports and cleanup

Every kind of session (worker, integrator, SE, retro, reviewer) has the same three verbs of the
`se` binary (`components/wrapup`):

- **`se note "<text>"`** keeps a local note under `.se/sessions/<session>/`, never committed, as
  a note can hold private text; `se note --list` prints them.
- **`se report`** writes the session's field report from its notes. A worker's is its pull
  request's description (`deliver`). Every other kind's is the template `session-report`,
  posted on the last issue the session closed, else (SE, retro, reviewer) on the last it filed
  or commented on; `--issue N` names another. The public check runs on its text first.
- **`se cleanup`** is the session's destructor: it writes the report, then removes what the
  session left (merged local branches, clean worktrees on them, its notes) and names each
  session it created to archive. The plugin's SessionEnd hook runs it; a session that ends
  without it, such as a reclaimed container, is left to the stale-claim sweep.

To bring something to the retro, write it in your field report: `se note` it, and `se report`
carries it. There is no other promotion step. A retro asks every live integrator and SE session
for a report at its start (`se report request`); each writes one and keeps working, with no
cleanup, so cleanup calls the report, but not every report is part of a cleanup.
