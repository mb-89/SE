---
name: scheduling-freshness-dependencies-and-scheduling
description: 'scheduling: Freshness, dependencies and scheduling.'
---

## Freshness, dependencies and scheduling

Pull requests built on an old `main` cause most integration trouble.

- **No "require branches up to date" protection**: it causes contention. The integrator is the
  merge queue: it merges each pull request into the newest `main`, resolves mechanical conflicts
  and runs the complete suite on the merged result. A semantic conflict, or a branch whose work no
  longer fits, is escalated back.
- Branches take `main` by merging it. A pushed branch is never rebased.
- A worktree and its branch are created when work starts, from the newest `main`. The worker
  syncs first, before each ticket and before the pull request; the field report names the `main`
  commit it was tested against.
- A blocker is an open issue that a native GitHub "blocked by" link or the body's Blocked by
  names (`#n`), both set by SE; blocked state is computed, never a label. One closed as not
  planned still holds until SE takes it out; another repository's, or one named by a link, holds
  only through a native link. `ready` is only [SE's approval](../02-issues.md); startable = `ready` and
  zero open blockers.
- Labels change only in these steps: SE's `file` and `route` ([Issues](../02-issues.md)); `start` changes
  `ready` to `in-progress`, also after `claim` where the integrator starts a worker with
  `create_session`; the integrator removes `in-progress` when it closes the issue.
  - `start` writes the first beat line with the label, and the close-out removes it with the
    label. A worker started after `claim` alone beats on its first tool call, as intake finds no
    beat.
  - The label change follows the [claim](../worktrees/01-worktrees.md) and is no lock: two starters can both read
    `ready`, and only the claim refuses the second.
- After each integration the integrator starts every startable work issue that has no branch yet
  (or only an [unused claim](../worktrees/01-worktrees.md)) and that touches no part a running worker
  touches ([Same part, one issue](../02-issues.md)), starts its session itself and comments on the landed issue what it started.
- A startable issue also waits on no person: none labelled `se-person` or `escalated`, none
  assigned to someone (`work_tickets.py ready`).
- **Dispatcher**: where no integrator runs, a four-hourly workflow with no model fires the
  scheduled task whose session is a fresh integrator, once, while startable work waits
  ([docs/fleet.md "Dispatcher"](../../../docs/fleet.md#dispatcher)).
- Nobody watches for deliveries. Triggers: the worker's delivery notification (its only message
  to another agent, never a question); `work_tickets.py queue` at the start of every integrator and
  SE turn, so a missed notification is handled as soon as either session is talked to; in the
  cloud only, the scheduled task of the [dispatcher](../../../docs/fleet.md#dispatcher).
- **Delivered, waiting for integration** is an open pull request to the integration branch whose
  description carries a complete field report (one that follows its template); `queue` lists them.
- **The landing queue**: no worker starts while more than `[workers] queue_limit` (default 10)
  delivered pull requests wait, as one started then works on a `main` several landings old;
  `start` and `claim` refuse ([docs/settings.md "Workers"](../../../docs/settings.md#workers)).
- **Closing**: `integrate` closes the work issue with a comment that links the pull request and
  the release, and names the landing pull request with its `check` run. Where acceptance can only be seen after the merge, or a planned split has
  pieces left ([integrator](../../../src/agents/integrator.md)), the issue stays open and the comment names
  what it waits for.
- At most `[workers]` working agents run at once, 4 on a local device by default, the cloud open
  unless set ([docs/settings.md "Workers"](../../../docs/settings.md#workers)); a local device also counts its CPU
  cores and memory. File clashes and the serial merge queue apply everywhere.
- Accepted work follows [Visible sessions](../sessions/02-visible-sessions.md)' immediate cleanup rule.
