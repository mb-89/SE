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
- A blocker is an open issue that a native GitHub "blocked by" link names, set by SE, or a routed
  issue's routing section names; the work template has no Blocked by, as the native link is the
  one record of a blocker.
  - Blocked state is computed, never a label. One closed as not planned still holds until SE
    takes it out.
  - `ready` is only [SE's approval](../SKILL.md#issues); startable = `ready` and zero open blockers.
- Labels change only in these steps: SE's `file` and `route` ([Issues](../SKILL.md#issues)); `start` changes
  `ready` to `in-progress`, also after `claim` where the integrator starts a worker with
  `create_session`; the integrator removes `in-progress` when it closes the issue.
  - `start` writes the first beat line with the label, and the close-out removes it with the
    label. A worker started after `claim` alone beats on its first tool call, as intake finds no
    beat.
  - The label change follows the [claim](worktrees.md#worktrees) and is no lock: two starters can both read
    `ready`, and only the claim refuses the second.
- After each integration the integrator starts every startable work issue that has no branch yet
  (or only an [unused claim](worktrees.md#worktrees)) and whose part no box leases
  ([Atomic issues, batched boxes](#atomic-issues-batched-boxes)), starts its session itself and comments on the landed issue what it started.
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
  the release, and names the landing pull request with its `check` run. Where acceptance can only be seen after the merge
  ([integrator](../../../agents/integrator.md)), the issue stays open and the comment names what it
  waits for.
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
  is filed first, and the reader's work issue is blocked by it through GitHub's native link
  (`file --blocked-by`, `block`).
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

## Atomic issues, batched boxes

Every issue stays atomic, one goal closed by the landing that completes it, and a box runs a batch
of them, so a box does not restart for small things. The person, 29 Nov:

> So the reason why I said put multiple things into one issue is actually just because I don't
> want boxes to restart for small things, right? If you have to do 10 things that all belong
> together, just do them all together. That doesn't necessarily mean that they all have to be in
> one issue. It could be 4 issues.

> Okay, so basically from now on, a box owns a part, and as long as there's something to do on
> that part, that one box will do it. I guess that's the way to do it. A box could also own
> multiple parts.

> And I guess at no point can there be two boxes that own the same part running at the same time.

- **A part is a label** `part:<name>` with a one-line description, which `work_tickets.py part add
  <name> --says "<text>"` creates and `part list` lists; the repository's labels are the list of
  parts.
  - SE gives every work issue exactly one at filing, `file --part <name>`, which refuses an
    unknown part or a second; `--fix` labels a bug fix `fix`.
  - An issue that needs two parts is two issues, the one natively blocked by the other.
- **A box owns its parts through leases**, as a Kafka consumer owns its partitions and a Kubernetes
  lease has one holder: the branch `claims/part/<name>`. Its commit names the box, which its one
  branch names; the leases are the one record of which parts a box owns.
  - It is written by git push under a lease on the ref (`--force-with-lease`), and is a branch as
    a cloud session's proxy refuses a push outside `refs/heads/`; the branch sweep and the leftover
    report leave the branches below `claims/part/` alone.
  - A take expects no ref and git refuses it where one stands, so two boxes never hold one part
    at once; a renewal or an end expects the commit it read.
- **`se box start [--part <name>]...`** takes the leases of the parts given, else of the oldest
  ready issue's part (a fix only where no other work is ready).
  - It claims every ready issue on them whose native blockers are closed or in the batch, each
    with a Started comment naming the box's one branch: the first as `start` starts it, the rest
    on the same branch.
  - Its session title names every issue, `SE/<repo>/worker/<n>+<m>/<first issue's title>`, and
    its prompt names the others as Scope rows and the box's branch.
- **`se queue pull --box <branch>`** is the box's poll: it renews the box's leases, where it holds
  none takes the part of the oldest ready issue no box holds, and claims each ready issue on its
  parts, blockers first, one another box or batch waits on first, oldest first among equals.
  - A new fix or an issue whose blocker landed comes back on the next pull.
  - An empty answer means the box is done, and its leases are released.
- **Renewal and the sweep:** each pull renews; `se box end` releases a box's leases.
  - The sweep (`se box sweep`, and every pull and box start) frees a lease whose last renewal is
    older than `[workers] claim_timeout_hours` or whose box's branch is gone.
  - A box that works one issue past that timeout loses its lease, keeps its claims and takes no
    new work on that part.
- **Delivery:** the box delivers each issue from its one branch in that order, one landing each,
  closing what its report fixes. While an issue of its batch stays claimed on the branch, the
  landing keeps the branch and its worktree; the box merges the integration branch back and goes
  on. `start <n>` leases its issue's part too, and refuses one another box holds, naming it.

## Unblock others first

Issues are atomic, a box runs a batch of them, and what others wait on lands first. The person,
29 Nov: "first of all, make sure you are not blocking anybody else. That's the first thing you
should do. And then you can do stuff that doesn't block anybody."

- **Issues are atomic:** a new feature is its own issue, and so is a bug fix, labelled `fix`,
  which rides on the box that holds its part ([Atomic issues, batched boxes](#atomic-issues-batched-boxes)).
- **Dependencies are GitHub's native links**, each meaning the whole issue: as issues are atomic,
  no link needs a note, and no body text repeats it. The person: "I feel like issues in GitHub
  have a way of being, like there is metadata that you can use to see if they are blocked by
  something else, right?"
- **Unblock others first:** a box delivers the issue another issue or box waits on before the
  rest of its batch.
- **The split of scope:** a worker's scope is its own batch, SE's is the whole system, and SE
  does not do the work. The person: "Like a worker, the scope of a worker is its own work, not
  the whole system. The scope of SE is the whole system, but it doesn't do the work."
  - SE creates every dependency link when it files an issue, or when it changes one that others
    then depend on.
  - A worker reads only its issues and never searches for dependents; a dependency it finds
    during work goes to SE.
