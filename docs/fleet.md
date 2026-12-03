# Fleet and delivery checks

## Fleet check

```toml
[fleet]
lease_hours = 3
restart_after_limit = false
```

`work_tickets.py fleet-check` lists what is stuck or stray, each with its remedy (its `--help`
names the kinds), and says `healthy` otherwise; it only reads.

`lease_hours` is how long in-progress work may go without a push to its branch, built in 3. The
time of a push is the committer time of the branch's tip, as git fetches it.

An in-progress issue whose branch origin does not have yet is listed as `starting`, which is
healthy, until the lease has passed since its newest `Started:` comment; then it is `no branch`.
Where the issue has no such comment, or its comments were not read, the lease cannot be counted:
it is `no branch` at once, saying why.

Blocks are the lines a routed issue's routing section names under `### Blocked by`; a work issue's
blockers are GitHub's native links alone, which `work_tickets.py block` and `file --blocked-by`
make, and the work template has no Blocked by.

Where the core running in the checkout carries SE's fleet component and has read the open issues
and the open pull requests each as a whole list, it answers from the core's `fleet/findings`
instead, live, naming how many issues and pull requests the core has read and since when
([components/README.md](../components/README.md#who-reads-them)); the Python check stays the path
everywhere else.

A partial view is no verdict: where the core holds only some issues or pull requests, the check
says how many it has seen and since when, and reads the fleet itself.

Where `gh` reaches GitHub, signed in or over REST, it reads the fleet itself in one call.
Without gh it prints its GitHub plan; the session runs it with its GitHub tools, saves the three
lists as JSON (each in-progress issue with its comments) and passes them as `--open-issues`,
`--closed-issues` and `--pulls`.

`work_tickets.py turn-start` prints the findings together with everything else SE reads at a
turn's start ([se agent "Turn-start check"](../src/agents/se.md)).

With `--sessions <file>` it also reports each worker session stopped on a usage limit before it
delivered, and each SE session waiting for input. The file holds the session tools' answers: the
sessions `list_sessions` lists, each with the `list_events` answer of its `result`,
`rate_limit_event`, `control_request` and `control_response` events as `"events"`.

The core holds no sessions, so the check then reads the fleet itself.

A session titled `SE/...` whose status bucket is `blocked` is `waiting for input`, named with its
title and the newest request it waits on: an unanswered permission prompt, else its summary's
`needs_action`, else the refused tool calls and last paragraph of its newest result. The remedy
is to answer it, or redirect it to SE, in the same turn
([integrator](../src/agents/integrator.md)).

`restart_after_limit` is off, built in: the report is all that happens. On, the remedy is to
resume the session once the limit lifts and comment on its issue the line it quotes, which
`templates/limit-restart.md` writes, at most once per issue. [scripts/limit_restart.py](../scripts/limit_restart.py) owns what counts, for both kinds.

## Work queue

`se work-queue` answers what each role does next, from what is open in the work root: one ordered
queue per role, `--head` the one next item, with nothing written, claimed or branched. The
component `work-queue` owns its places, their steps, guidance and templates, its eligibility and
its order ([components/README.md](../components/README.md#the-work-queue)).

- **The work root** is the repositories the host opened: under Claude Code the project and its
  added folders, in a cloud session also the sources checked out beside it, each by its origin.
  Where a host opens none, as on CI, `se.toml` `[work] repositories` names them. `--roots` prints
  each with its source.
- **Roles and places.** The worker: its held tickets, then Next. The integrator: Waiting for the
  integrator, Stuck, Next. The reviewer: Review. SE: Escalations, Stuck, Due, Next where the
  [worker limit](settings.md#workers) leaves room. The person, only with `--role person`: Needs
  you, Owner steps. No agent role is offered what needs the person.
- **Idle.** Once a role's places are empty its queue goes on with Clarify backlog, Open notes and
  Not delivered; while the fleet is [paused](../guidance/work/scheduling/01-pause.md)
  every agent role's one item is Paused.
- **Order.** Within a place: most open issues unblocked first, then the oldest, then the
  repository's place in the work root, then the lowest number; each item's `why` names them.
- **Reads.** Where the core holds a repository's open lists only in part, `se work-queue` asks
  them itself (`work-root read`). A partial read says how much it read and since when, never
  "nothing to do". `--json` is what the MCP tool `work_queue` answers; at a person's terminal it
  opens one page.

`ready`, `start`, `dispatch`, `queue`, `turn-start`, `fleet-check`, the Timeline and the start
greeting take their answers from it; a script asks `se work-queue answer` with what it read.

## Leftovers

Done work leaves nothing behind ([work model "Done work leaves nothing behind"](../guidance/work/05-friction-and-observation.md#done-work-leaves-nothing-behind)).
`work_tickets.py leftovers` lists what is still there a day after it last changed, by kind, each
with its last commit and age; it only reads. The start report names them in one line, `Leftovers:`,
with the command.

- **Branches** of origin that no open pull request heads and no open in-progress issue works on (its
  title), beside the integration branch, `se` and `rehearsal`: of a closed pull request whose head
  is still its tip, merged (every commit on the integration branch, by GitHub's comparison, as a
  cloud clone is shallow), a session's (`ccr-`, `claude/`), else unmerged.
- **Worktrees** of the checkout whose branch is merged or a closed pull request's head, and no open
  pull request's.
- **Sessions**, with `--sessions <file>`, the sessions `list_sessions` lists: those titled `SE/...`
  that are completed and not archived.

The `branch-cleanup` workflow deletes on its own only the branches nothing can lose, those of a
closed pull request and the merged ones ([Workflows](running.md#workflows)).

The report ends with the one run of the `ref-maintenance` workflow that deletes every branch it
lists, each under its lease, which the person starts from the repository's Actions page with
`dry_run` off. Worktrees go with `work_tickets.py close --remove`, sessions with `archive_session`.

## Dispatcher

`work_tickets.py dispatch` starts a fleet that stopped, with no model: an hour with nothing to start
costs no model tokens. It reads from GitHub alone:

- the startable work issues, as `ready` lists them: the worker's Next of the
  [work queue](#work-queue);
- whether an integrator runs: an open landing pull request (`land/<branch>`), or in-progress work
  whose issue or branch moved within the [fleet lease](#fleet-check).

- Where startable work waits, no integrator runs, the [worker limit](settings.md#workers) leaves room and the
  fleet is not [paused](../guidance/work/scheduling/01-pause.md), `--fire`
  fires the scheduled task whose session is a fresh integrator, once, and names its session;
  `--dry-run` prints that fire and makes none. Anything else fires nothing and says why.
- The workflow [.github/workflows/dispatch.yml](../.github/workflows/dispatch.yml) runs it every four
  hours. The integrator starts the next startable issue itself after each landing
  ([integrator](../src/agents/integrator.md)); the dispatcher only restarts a fleet where none runs.
- Two repository secrets configure it, so no committed file names the task, its token or the
  service's host: `SE_DISPATCH_TRIGGER`, the fire URL of the scheduled task's API trigger as it
  shows it (an https URL ending in `/trig_<id>/fire`, which names the task's id), and
  `SE_DISPATCH_TOKEN`, that trigger's token. While either is unset, the workflow runs `--dry-run`.
- Setting them, and creating the scheduled task, are steps only the person takes
  ([Steps only the person approves](../guidance/work/03-escalation-ladder.md#steps-only-the-person-approves)).
- Switch it off by disabling the workflow (the Actions tab, or `gh workflow disable dispatch.yml`)
  or by deleting either secret; an open `pause` issue holds it with the rest of the fleet.

## Settings check

`fleet/settings.toml` records settings SE works with outside the repository: the GitHub settings
every repository that works with SE needs ([Repository settings](#repository-settings)), the
scheduled tasks and the cloud environment. `scripts/fleet_settings.py` owns its format and the
doors.

`work_tickets.py settings-check` compares it with what the live doors read and prints each
difference in one line: the GitHub settings of every repository that holds an `se.toml`, through
gh, and the scheduled tasks and the environment, from the session tools' answers. It is advisory:
it exits 0 unless `--strict` is given, and nothing runs it on its own.

## Repository settings

Working with SE means needing its GitHub settings, so SE owns them, not each repository: the
`[repository]` merge options, the `[actions]` workflow permissions, main's `[ruleset]` and the
`[labels]` of `fleet/settings.toml`, where `<name>` stands for each repository's own name, such as
the label `repo:<name>`.

- **The workflow:** `.github/workflows/repo-settings.yml` runs `work_tickets.py settings-apply` on
  every push to main, daily and by hand. It applies the settings to every repository of SE's owner
  whose `se.toml` the token reads, found by query, and leaves every other alone.
- **The managed repositories:** the token's own repository access is their list. A repository whose
  `se.toml` the token cannot read (HTTP 403 or 404) is listed as outside the token and skipped,
  and the run goes on with the rest.
- **The summary:** the run's summary names each change, each setting it could not apply, with
  where on GitHub the owner sets it, and each repository outside the token. Only a setting of a
  reachable repository that could not be applied fails the run.
- **The token:** the repository secret `SE_SETTINGS_TOKEN`, a fine-grained token whose repository
  access is the repositories SE manages, which the workflow hands gh as its `GH_TOKEN` and no step
  prints. While it is unset the run fails, naming it. Creating it is a step only the person takes
  ([Steps only the person approves](../guidance/work/03-escalation-ladder.md#steps-only-the-person-approves)).
  - Its permissions on each repository: Administration read and write (merge options, ruleset,
    Actions permissions), Issues read and write (labels) and Contents read (se.toml).
- **A change:** a setting changes in `fleet/settings.toml`, and its landing on main applies it
  everywhere; `se new repo` applies the same file to a new repository
  ([New repository](applications.md#new-repository)).

## Source parity

The same tree may be held by more than one remote or checkout
([More than one remote](../guidance/work/other-repositories/03-more-than-one-remote.md)).
`work_tickets.py parity` compares two commits' trees, such as `origin/main` and
`mirror/main`, path by path, by mode and object id, and only reads (`git ls-tree`).

- **The lockfile rule:** a tracked file named `se.lock` or `uv.lock` is a dependency lockfile at any
  depth (`kern/template/uv.lock` too), since it records what resolved, which may differ where the
  source does not. Its content, presence and absence pass, and the command names it on one line,
  `lockfiles excluded:`. `work_tickets.py` `PARITY_LOCKFILES` owns the list; nothing else is excluded.
- **Every other path fails:** a path that differs is listed as `changed:`, or `only in <ref>:` for
  the side that holds it. Generated outputs (the layout, `components/*/component.toml`) compare
  like source, and no text is normalized, whitespace included. Exit code 1 with any such path, 0
  without (`tests/test_parity.py`).

## Bug fixes ride along

A bug fix is an atomic issue of its own, labelled `fix` beside its part (`work_tickets.py file
--part <name> --fix`): the box that holds its part takes it at its next pull, and a fix starts a box
of its own only where no other ready work exists (the work model's
[Atomic issues, batched boxes](../guidance/work/scheduling/04-atomic-issues-batched-boxes.md)).

The person, 29 Nov, which the rule follows: "Bugfixes then could also be their own issues, right?
The idea is just a bug fix just gets put onto an already running box. It doesn't start its new box."

Before it, 27 Nov:

The person, 27 Nov: "In the future, I don't want you to file any more issues for bug fixes. I just want to add bug
fixes as a comment to one of the next issues. And really only if no issue is running, then you file
an issue for a bug fix."

A piece a partial landing leaves is no such fix: its home is an issue that holds its work,
natively blocked outside the worker's batch
([Every piece is the worker's](../guidance/work/worktrees/03-every-piece-is-the-worker-s.md)).

## Retro due

A retro and an overhaul are the two kinds of one review of SE's own work. They share one trigger,
its inhibitor, the filing, the gate and the hand-over; a kind adds only what it counts and its
share of the time.

The one trigger is [components/review-due](../components/review-due/review.go): the greeting,
`retro.py due`, `retro.py collect`, `overhaul.py read` and the filing check all ask it, and no
other place computes when a review is due.

The person, 29 Nov: "There's one place that calculates the retro triggers. So basically we have
triggers that are how many things landed. We have kind of an inhibitor that is don't trigger it too
often. And it's only one logic."

```toml
[retro]
due_after = 20      # what came back, weighed: a landing 1, a failure failure_weight
failure_weight = 5  # an escalated work issue: an escalation or a refused landing
days = 7            # or this many days after the last retro started, with anything come back; 0: off
budget = 7          # its share of the time in percent, which its min gap holds; 0: no inhibitor
```

A retro falls due by what comes back to the project, never by what is opened: filing 20 issues in
one session makes none due.

Each work issue that landed since the newest retro started adds 1, a partial landing among them;
each other work issue labelled `escalated` (an escalation, a refused landing) updated since then
adds `failure_weight`. At `due_after`, or `days` days after that start with anything counted, one
is due, unless its min gap holds it.

- **Failure marks.** A work issue labelled `red-main` or `limit-stop` updated since that start adds
  `failure_weight` for each, beside its landing's 1 where it landed.
  - `red-main`: its landing's post-merge `check` on the integration branch failed.
  - `limit-stop`: its worker stopped on a usage limit before delivering.
  - The integrator writes them with `work_tickets.py mark` (the label and a comment naming the
    failing run or the stopped session); the fleet check's remedy for a stop names it. The trigger
    owns the list (`components/review-due` `FailureMarks`).

- **The min gap.** No run of a kind is due before its `min_gap` since that kind's newest run
  started. It starts at 2 days and is derived from the recorded runs, never stored.
  - After each closed run, its share is its blocking time (filed to closed)
    over its window (the previous run's start to its start).
  - The gap becomes `gap × share ÷ budget`, never under 1 day: above its budget it grows, below it
    shrinks, proportionally to the error.
- **Ten percent.** The budgets are retro 7% and overhaul 3%; together they may take at most 10% of
  the time, and the trigger refuses budgets that take more. Each kind's loop holds its own share.
  The person, 29 Nov: "So overall, our review of our own work should not eat more than 10%."
  Scrum's events take about 12% of a sprint, its retrospective about 2%.
- **Filed first.** `work_tickets.py file` and `backlog file` run the filing check before they file
  anything: a due retro or overhaul is filed first, from its issue template (labelled `retro` or
  `discovery`, not `ready`), and the filing asked for is refused, naming it. `retro.py due --file`
  files only the due run, the retro first where both are, and nothing while a run is open.
- **Blocking.** Every run kind that holds filing, a retro and an overhaul alike, files its own
  findings, so no run can deadlock the filing it holds: `scripts/retro.py` `RUN_KINDS` is their one
  table, which the filing check and `retro.py outcome` read.
  - While a run is running, filing is refused with its number.
  - Once its report is in, `file --finding <run>:<finding>` may file only that finding's work issue,
    naming `<kind> #<run> finding <finding>`; every other filing is refused. A finding may instead
    be recorded as declined or merged into another finding with `retro.py outcome`.
  - A finding that rides along on an existing open work issue, in this or another served
    repository, is recorded as that issue: `retro.py outcome <run>:<k> --issue <owner>/<repo>#<n>`,
    where the issue's body or one of its comments names the finding.
  - Running work goes on, and issues keep coming back; they count towards the next run.
- **Blessing opens the gate.** The person checks the prefilled report and blesses it;
  `retro.py bless <issue>` records that approval, immediately releases this retro's gate, posts
  the report and closes the issue, without a landing or another session. Network calls share one
  minute; retrying the same command resumes partial writes without duplicate comments.

  An overhaul's report is its blessing: `overhaul.py file` posts it, the gate open, and the
  overhaul's last finding outcome closes it. A blessed run's findings stay fileable with `file
  --finding <run>:<finding>` and `retro.py outcome`, open or closed; they do not hold the gate. The older `retro.py file` path
  still leaves a report-state retro open until its outcomes are recorded.
- **Scope and reset.** Each kind counts from the start of its own newest run (its issue's
  creation), so a late retro never makes the next one due at once.
  - A run's window is the count the trigger made at its start: from the previous run of its kind's
    start up to its own, a first one the whole history.
  - `retro.py collect` writes that count into the draft, the number `due` and the greeting gave.
- **Hand-over.** The run posts its report and outcomes on its issue, where SE reads them, and
  sends SE one short report message, `templates/run-closed.md`; it never asks SE for the person's
  decisions ([retro agent](../src/agents/retro.md)).
- **Own session.** A [retro agent](../src/agents/retro.md) runs each retro and overhaul in its own
  session; SE presents the completed report deck to the person.
- **One owner.** The trigger owns what counts, the min gap, the built-ins and the ranges; SE's
  scripts ask it through `scripts/review_door.py` (`se review-due`), the greeting through the
  retro-due component ([components/README.md](../components/README.md)). `retro.py due` prints
  both countdowns; it reads back to the older kind's start, all with no retro yet (`recent_reads`).
- **One filing stage.** The filing stage in Go owns a run's state, its markers and the filing
  check's verdict (`se review-filing`); SE's scripts read and write GitHub around it.

## Overhaul due

```toml
[overhaul]
due_after = 3  # retros closed since the last overhaul started; 0: off
days = 30      # or this many days after it started, with a retro closed; 0: off
budget = 3     # its share of the time in percent, which its min gap holds; 0: no inhibitor
```

An overhaul falls due after `due_after` retros closed since the newest overhaul started, or `days`
days after that start with a retro closed; a retro closed as a duplicate or as not planned does
not count. It is the review's other kind: the same trigger, min gap and filing as a retro
([Retro due](#retro-due)), and `overhaul.py read` reads the retros its countdown counted.

- **On unless both are 0.** With `due_after` and `days` both 0 the countdown is off: the greeting
  names no overhaul, and the retro and the overhaul score earlier findings as they did before it.
- **Too early to score.** With it on, an earlier finding that an issue still open takes is listed
  as `too early to score`, by `retro.py collect` and `overhaul.py read`, not scored as a failure.

## Stop hook

```toml
[stop]
refusals = 5
```

The plugin hands every `Stop` and `SubagentStop` to `work_tickets.py stop-check`, so a worker's turn
ends only with its work issue delivered; Copilot hands its `Stop` the same way
(`.github/hooks/se.json`), a check that fails open.

The hook scripts read both hosts' payloads alike: [scripts/hosts.sh](../scripts/hosts.sh), the host
table, names the project variable, the host and cloud marks, the hook file's host selector and
Copilot's camelCase fields.

- The check is Go's: `se delivery stop-check`
  ([components/delivery](../components/delivery/stopcheck.go)), to which
  `work_tickets.py stop-check` routes.
- kern answers it within the hook: `wiring.toml` binds both events to the delivery component's
  `stop-check`, its warm process handing each to `se delivery stop-check` ([Kern](start.md#kern)).
- Where no command of kern's answers (no binary, no core, the component's process not attached
  yet, or it failed), the session hook ([components/hook](../components/hook/hook.go)) runs the
  same check in its own process, with the same verdict; without a binary,
  [scripts/se_hook.sh](../scripts/se_hook.sh) runs `work_tickets.py stop-check`.
- A check asks `gh auth status` once: a gh found unusable is held 60 s, a usable one for the
  process.

| measured on 13 Nov in a Claude Code cloud container, Linux amd64, gh not signed in, 6 runs | wall time |
|---|---|
| a Stop through `se_hook.sh`, answered by kern's delivery component: the first; the later ones | 319 ms; 24 to 57 ms |
| a Stop through `se_hook.sh`, answered by `stop-check` directly through `uv` (its Python original) | 434 to 586 ms |

What it judges:

- Where it refuses: a checkout whose ticket queue (`.se/work/`) is for a work issue (intake's
  snapshot, or what was recorded as read of it), on a branch other than the integration branch.
- What it refuses: the stop, while the branch has no open pull request whose description carries a
  field report that passes `field-report --check` at the branch tip. The refusal names what is
  missing and the commands that deliver.
- What counts as delivered too: with none open, a pull request of the branch that landed at the
  branch tip, merged itself or closed by the merged landing pull request `land/<branch>` that
  names it. One that landed behind the tip is refused, naming the commits after it.
- `refusals` is how often in a row it refuses, built in 5; then it lets the turn end and says so,
  and counts afresh. A passing stop resets the count.
- Under Copilot it never refuses unless `[copilot] refuse_stop` is true: it names what is
  undelivered as Copilot's hook warning, as each refusal costs the person a model turn
  ([docs/copilot.md "What a session costs"](copilot.md#what-a-session-costs)).
- A `SubagentStop` is judged only for a worker sub-agent (`worker`, `se:worker`), in the checkout
  it works in, one whose queue is for a work issue:
  - one its prompt names, else the one whose ticket queue its transcript (the event's
    `agent_transcript_path`) last touched, a path into `.se/work/` or a `--worktree`;
  - only where neither names one, the hook's `cwd`; where that holds none either, it lets the
    sub-agent end and says why.
- It also refuses in any checkout it judges, worker or not, while a changed file a template claims
  breaks it ([Templates](templating.md#templates)).
- Anywhere else (SE's own session, a person's session) it never refuses. Where it cannot judge it
  lets the turn end and says why: advice fails open.
- Without gh it judges by the answer file `.se/work/pull-request.json`, which
  `stop-check --pull <number> --pr-description <file>` writes from the pull request the session's
  GitHub tools opened; without either, it cannot judge.

## Work publication

A work branch is published only to the repository its work issue is for, never to whatever
origin happens to be. An explicitly authorized fix with no issue instead requires a checked field
report declaring `Work issue: none, authorized fix`.

`work_tickets.py push`, and `deliver` through it, check this before anything is pushed or a pull
request opened; the integration branch and landing branches keep their own guards.

- The work issue is the one the checkout records (`intake`), titled like the branch.
- The repository it is for is its one `repo:<name>` label, which every work issue SE files
  carries. Without one, it is the repository holding the issue, or the checkout's own where that
  repository is the tracker the checkout routes its issues to.
- Origin passes where its repository name is that name, in any case: a name, not a host or an
  owner, so the rule holds wherever the project lives.
- Refused, naming the remedy, with nothing pushed: no recorded work issue and no such report, a
  report naming another branch, a recorded issue titled like another branch, more than one
  `repo:` label, no origin, and an origin of another name.

## Late push

```toml
[deliver]
late_push = "warn"
```

A push of the work branch after its delivery makes the field report's Branch tip stale, and the
integrator refuses it at the landing. The pre-push hook names it at the push instead
([components/delivery/latepush.go](../components/delivery/latepush.go)).

- `deliver` (`se delivery deliver`, [components/delivery/deliver.go](../components/delivery/deliver.go))
  records the tip it delivers in the checkout, `.se/work/delivered-tip.json`; without
  gh, `stop-check --pull` records the Branch tip of the description it is given.
- The hook's guard, `work_tickets.py verified` (`se delivery verified`), prints one line for a push of that branch at
  another commit: the delivery is now stale, the integrator will refuse it, and `deliver` must run
  again after the push. Before any delivery it says nothing.
- `late_push` is `"warn"`, built in: the push goes through. `"refuse"` refuses it; then the
  redelivery pushes through `deliver`, which records its tip first, or without gh through
  `work_tickets.py push --redeliver`.

## Review gate

```toml
[integrate]
review_gate = false
review_gate_risky = ["major", "rule-book", "role-file", "history"]
```

`review_gate` is off, built in: `integrate` reads no review. On, `integrate` refuses a risky change
whose work pull request has no reviewer's `pass` or `pass with open points` of the head that lands
(`review.py file`'s comment), before anything is pushed, naming the risks and this setting.

`review_gate_risky` lists the kinds that count as risky, all four built in: a major release, a
change to the rule book (AGENTS.md, a rule's note under `guidance/rules/`), to an agent's role file
(`src/agents/`), or one that rewrites history. [scripts/review_gate.py](../scripts/review_gate.py)
owns each kind and the decision.

Without gh the comments are read only for a risky change: the session saves them with its GitHub
tools (`issue_read get_comments`) and passes them as `--pr-comments <file>`.

## Godmode

When the owner says "push this now", one exact tree lands past SE's own gates for a limited time:

```sh
uv run python scripts/work_tickets.py godmode --rev <commit> --reason "<the owner's words>" [--minutes 60]
```

- The lease ([scripts/godmode.py](../scripts/godmode.py)) is the ref `refs/godmode/<tree>`: a commit of
  exactly that tree whose message records the tree, the grantor (the owner, by role), the reason and
  the expiry. Every worktree shares it, and the command pushes it to origin.
- Until it expires, the suite records a passing verdict that carries the lease's line; the
  acceptance (`deliver`, `push`, the pre-push hook, integrate's push guard, CI's `accept`) takes the
  lease in place of the suite's verdict ([components/delivery/lease.go](../components/delivery/lease.go)).
- Under a lease, `integrate` skips the field report's guard, the project checks, the surface proof,
  the claimed files, the upgrade guide and the review gate.
- CI's reuse decision ([scripts/ci_reuse.py](../scripts/ci_reuse.py)) fetches the lease and decides
  `bypassed`. Each one logs `godmode lease <tree> (<reason>, expires <time>)`.
- The public check never takes a lease. Any other tree, and an expired lease, meets the normal gates.
  `integrate` carries the lease to the landing tree it makes and consumes every lease it used when
  the landing finishes.
- GitHub's required status check `check` on main is GitHub's, not SE's: godmode covers SE's own
  gates and CI's reuse decision, and CI's steps outside that decision (the issue rule, the release
  kind, the commit gate, the field report) still run.
