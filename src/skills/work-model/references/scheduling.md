# Scheduling

When work is paused, and how freshness and dependencies order it. Part of the [work model](../SKILL.md).

## Pause

The owner's pause switch stops the fleet: while an issue labelled `pause` is open in the
repository, nothing is started, landed or routed. Only the owner opens or closes it, from the
GitHub app as well; no role sets, closes or works it.

- `work_tickets.py paused` reads it: exit code 1 naming the issue while one is open, 0 while none
  is. [Without gh](without-gh.md#without-gh) it prints the same search as a plan for the host's GitHub tools
  (exit code 2).
- `queue`, `start`, `integrate` and `route` refuse while paused, naming the issue and how to
  resume; read-only commands still run.
  - `integrate`'s landing plan runs the same search as its first step, so a pause set while the
    suite runs lands nothing; a pause is no failure and escalates nothing.
- SE's and the integrator's turns start with `paused`. On exit code 1 (or an issue the plan
  lists) the turn starts, lands, routes and dispatches nothing and ends, so a session a scheduled
  task fires does no work either.
- On a pause SE lists the live sessions and interrupts the working ones, as its agent's
  [Pause](../../../agents/se.md#pause) says.
- Resuming is closing the pause issue; nothing else is reset.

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
  only through a native link. `ready` is only [SE's approval](../SKILL.md#issues); startable = `ready` and
  zero open blockers.
- Labels change only in these steps: SE's `file` and `route` ([Issues](../SKILL.md#issues)); `start` changes
  `ready` to `in-progress`, also after `claim` where the integrator starts a worker with
  `create_session`; the integrator removes `in-progress` when it closes the issue.
  - `start` writes the first beat line with the label, and the close-out removes it with the
    label. A worker started after `claim` alone beats on its first tool call, as intake finds no
    beat.
  - The label change follows the [claim](worktrees.md#worktrees) and is no lock: two starters can both read
    `ready`, and only the claim refuses the second.
- After each integration the integrator starts every startable work issue that has no branch yet
  (or only an [unused claim](worktrees.md#worktrees)) and that touches no part a running worker
  touches ([Same part, one issue](../SKILL.md#issues)), starts its session itself and comments on the landed issue what it started.
- A startable issue also waits on no person: none labelled `se-person` or `escalated`, none
  assigned to someone (`work_tickets.py ready`).
- **Dispatcher**: where no integrator runs, a four-hourly workflow with no model fires the
  scheduled task whose session is a fresh integrator, once, while startable work waits
  ([docs/fleet.md "Dispatcher"](../../../../docs/fleet.md#dispatcher)).
- Nobody watches for deliveries. Triggers: the worker's delivery notification (its only message
  to another agent, never a question); `work_tickets.py queue` at the start of every integrator and
  SE turn, so a missed notification is handled as soon as either session is talked to; in the
  cloud only, the scheduled task of the [dispatcher](../../../../docs/fleet.md#dispatcher).
- **Delivered, waiting for integration** is an open pull request to the integration branch whose
  description carries a complete field report (one that follows its template); `queue` lists them.
- **The landing queue**: no worker starts while more than `[workers] queue_limit` (default 10)
  delivered pull requests wait, as one started then works on a `main` several landings old;
  `start` and `claim` refuse ([docs/settings.md "Workers"](../../../../docs/settings.md#workers)).
- **Closing**: `integrate` closes the work issue with a comment that links the pull request and
  the release, and names the landing pull request with its `check` run. Where acceptance can only be seen after the merge, or a planned split has
  pieces left ([integrator](../../../agents/integrator.md)), the issue stays open and the comment names
  what it waits for.
- At most `[workers]` working agents run at once, 4 on a local device by default, the cloud open
  unless set ([docs/settings.md "Workers"](../../../../docs/settings.md#workers)); a local device also counts its CPU
  cores and memory. File clashes and the serial merge queue apply everywhere.
- Accepted work follows [Visible sessions](sessions.md#visible-sessions)' immediate cleanup rule.

## Expectations between modules

A module that reads a name another module provides states what it expects of it
in kern's expectation files: the expectations pool by name, and the modules loaded together claim
and meet them. The reader does not own the provider, so its
need is an input to the provider's design, never an order: the person's decision of 22 Nov,
after Pact's pending pacts.

- **Planned:** SE's design package names, for each module, the names it reads and what it expects
  of them ([decision skill](../../decision/SKILL.md), "Interfaces"). The providing module's work
  is filed first, and the reader's work issue is blocked by it.
- **Gated:** the suite every landing runs reads the expectations against the integration branch,
  so `integrate` refuses a branch whose own expectation is still pending, naming the claimer that
  must meet it and the expectation, as it refuses a failing test; once the claimer's own work
  meets it, the branch lands.
- **Found mid-work:** a worker that needs behaviour another module does not provide yet stops at
  its box's edge.
  - It adds no expectation the provider does not meet yet, and it never changes the provider.
  - Under "Not delivered" it writes one item opening with `Expectation:`, naming the name, the
    providing module, what it needs and why, with a drafted ticket for that module: a proposal,
    never an order.
  - The integrator escalates it to SE and does not decide it. SE owns the designs and decides:
    declined, the reader's issue is re-scoped; accepted, SE files the provider's work and blocks
    the reader's issue by it; a design change goes to the person as a deck.
- **Counted:** `retro.py collect` counts each `Expectation:` item as a planning miss, since the
  design should have named the interface before the work started.

## Needed by first

A piece that other work depends on lands first, whatever its size, and the dependency is written
into both issues when SE files them, so the worker who starts only reads its own issue. The
person, 29 Nov: "first of all, make sure you are not blocking anybody else. That's the first
thing you should do."

- **The split of scope:** a worker's scope is its own work; SE's scope is the whole system, and
  SE does not do the work. The person: "Like a worker, the scope of a worker is its own work, not
  the whole system. The scope of SE is the whole system, but it doesn't do the work."
- **At filing:** a piece another open or planned issue depends on is never grouped. `file` files
  it alone where an open issue on the same part names it under Blocked by or Needed by, or where
  it is blocked by that issue, and refuses `--attach` to such an issue; the same-part rule holds
  for everything else.
- **Both entries:** where the new issue needs another, `file --blocked-by <n> [--piece <text>]`
  names `#<n>` under the new issue's Blocked by and writes `#<new> <title>: <piece>` under
  #<n>'s Needed by; `block` does the same for an issue already filed.
  - Where the new issue makes something an open issue needs, the two entries go the other way.
  - SE writes both in the same step whenever it changes an issue (a rider, a redesign, a moved
    piece) in a way another then depends on.
- **The worker:** it does the pieces under its issue's Needed by first and delivers them first,
  from its own branch, with `deliver --part-of`: the description names the issue `Part of`, so
  the landing keeps it open and claimed. It merges main back and continues; its last pull
  request, from the same branch, closes the issue. It never searches other issues for
  dependents.
- **Found during work:** a dependency a worker finds goes to SE through the integrator, and SE
  records it in both issues; the worker does not.
