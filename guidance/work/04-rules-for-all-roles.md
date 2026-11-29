---
name: work-rules-for-all-roles
description: 'The work model: Rules for all roles.'
---

## Rules for all roles

Framework repositories (the process plugin and document format/converter) carry every capability
that is generically useful. Application repositories carry only their content and
application-specific code.

When an application reveals a generic capability, it becomes a framework work issue (SE files it,
from a worker's "Tickets for other repositories"), and the application's copy is deleted after the
framework provides it. A framework never names, special-cases or
depends on an application; for public repositories, the public check's local list enforces this
boundary.

- **Two texts that contradict**: the person's decision wins, otherwise the newer, more specific
  text, otherwise the note that owns the rule; the change that finds a contradiction corrects the
  losing text.
- Packages are worker-sized: one separately reviewable change. Larger work is split into issues
  linked by "Blocked by", each owning its part of shared files.
- Packages that touch the same hot file get one owner or run one after the other; the next one
  merges `main` before touching that file.
- Work issues quote the user's requirement word for word; the field report quotes it back.
- **Writing work issues**:
  - an issue that renames an identifier says whether the code emits it or only documents it;
  - a docs issue that asks to point instead of restating quotes the text to replace and names each
    note by its repository path;
  - a docs requirement names the test file its regression test belongs in;
  - each requirement is one checkable statement, one sentence without a word nobody can check
    (`templates/requirement.md`); filing refuses one that is not, naming it;
  - content a worker needs from another repository (a list, a decision, a spec passage) is quoted
    inline with its source named, because a cloud worker reads only its own repository: a
    cross-repository link is never the only copy (`intake` warns on one with no quoted block next
    to it).
- Every error message names where it comes from (the command, file or input) and, where
  possible, the remedy.
- Inputs are frozen at the start of work, including template versions, nested templates and rules
  ([gen-006](../rules/gen/gen-006.md)). A reopen starts a new input phase;
  `templates.py renew <template> --body-file <file>` also explicitly opts into newer inputs.
- Work follows the user's priority order; no new investigation starts while a top-priority bug is
  open.
- Workers run focused tests and what their issue's acceptance names, the complete suite only
  where it names the suite; the integrator runs the complete suite, one integration at a time,
  while SE talks with the human.
- **A session ends with its work complete; a leftover is a failure.** Where a question is
  trivial, take the good solution, do it, and name it in the field report's Decisions, for the
  next retro: ask forgiveness, not permission. Every such ask for forgiveness is named there, and
  the retro collects them.

  No hard time boxes: workers deliver whole items, and a worker never
  ends its turn without delivering.

  No work issue is too big for one pull request: a worker delivers its whole issue in one and
  splits nothing off for size. The person, 29 Nov: "We don't have things that are too big for one
  PR." Pushing the session's branch and opening its pull request are the worker's assigned job.
- **Quality before speed**: no role hurries or cuts a step to finish sooner. The person, 29 Nov:
  "I'm more interested in quality than in speed. I'm just saying 5 iterations means that our
  process doesn't work. It's not about the time. It's about failing repeatedly and not learning
  from it."
- **Analyze, fix, then retry**: every role analyzes a failure and fixes its cause before it
  retries; a second identical failure stops the work until the cause is fixed, as a repeated
  failure is the process's. The person, 29 Nov: "retrying without fixing the cause, that's
  insane. [...] we always analyze, fix, and then retry."
- **What another issue owns**: a worker never makes a change another open issue owns, such as a
  component pin, a shared file's format or a rename. It names that issue as its blocker, says so
  to the integrator, and builds on that issue's branch once it lands.
- **Unblock others first**: issues are atomic, a dependency is GitHub's native link meaning the
  whole issue, a box delivers what another waits on before the rest of its batch, and SE, whose
  scope is the whole system, creates every link; a worker reads only its issues
  ([Unblock others first](scheduling/04-unblock-others-first.md)).
- **Every turn ends with what the person is needed for.** An agent that talks to the person ends
  each turn with a last line saying what it needs from them: each decision or action with its
  link, or `Nothing from you right now.` An agent that reports to another agent (a worker, a retro
  agent, the integrator) ends its final report the same way, and SE passes the needs on.
- **Disagree and commit**: ambiguity is a decision. Investigate the repository, contracts and
  tests, make the best defensible, reversible decision within scope, record it with its
  confidence for the field report, and continue. This never grants authority to bypass policy,
  disclose private data, act destructively or publish without approval.
- **Preserve capabilities**: removing or narrowing an existing user-visible capability, or
  deleting or weakening its protecting test, is a product decision for the human. "Disagree and
  commit" never covers it: the worker escalates instead. SE never writes a work issue that leaves
  "keep or remove" to the worker.
  - Deleting or condensing authored content is recorded in the field report with what was dropped
    and where it moved, unless the work issue names the change.
- **Mechanical first**: a procedure that repeats becomes a command in `work_tickets.py`
  (`intake`, `refresh`, `sync`, `guard`, `deliver`, `escalate`, `block`, `file`, `route`, `ready`,
  `capacity`, `queue`, `start`, `close`, `config`); prose steps remain only for judgment. Escalations and product decisions stay
  manual.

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
