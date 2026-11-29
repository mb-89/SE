---
name: work-model
description: 'The shared rules of how we work, for every role (SE, worker, integrator): one work issue in, a pull request out whose description is the field report; the box; escalation; freshness, dependencies and scheduling; worktrees; local tickets and notes; what a project provides. Load it whenever you act as SE, worker or integrator, write or read work or retro issues or field reports, or use <se>/scripts/work_tickets.py.'
---

# Work model

This skill owns the rules that are the same for every role. Each role's own rules live in its
agent definition: [SE](../../agents/se.md),
[worker](../../agents/worker.md), [integrator](../../agents/integrator.md). The
SE's procedure is the [catch-up](../catch-up/SKILL.md) skill.

Issue formats are the templates in [`.github/ISSUE_TEMPLATE/`](../../../.github/ISSUE_TEMPLATE/).
Everything specific to one project (its commands, design notes, quality rules, hot files) is owned
by the project's `AGENTS.md`; see [What the project provides](#what-the-project-provides).

## Roles and flow

One work issue in, one issue out; an explicitly authorized fix may instead use the issue-free
delivery path below. The same rules apply to local sessions and cloud agents.

- **Work issue (in)**: one GitHub issue per package from `work.md`, carrying only the task. Title
  = branch name, a name as [Issues](#issues) says, labelled as it says. Everything that
  is the same for every package lives in the agent definitions and this skill, never in issues.
  - A session prompt is its role's template filled (`templates/<role>-prompt.md`): the agent, the
    issue or authorized-fix request, the repository, and the worktree or branch.
- **Authorized fix (issue-free)**: only work explicitly authorized without filing an issue may use
  this path. Its field report says exactly `**Work issue:** none, authorized fix`.
  - The report remains the evidence record, is complete with `None` under "Not delivered", and the
    pull request still passes the public check, suite, review and landing gates.
  - No other missing or unrecorded issue is accepted; partial work needs a work issue.
- **The box**: a worker changes only its own worktree. Any other checkout it reads (for example a
  related repository its tests use) is read-only.
  - Everything comes in through its work issue, checked for a change before each ticket so it can
    change in flight ([Check before rereading](#issues)), or through the explicit authorization for
    an issue-free fix.
  - Everything goes out through its pull request, whose description is its field report. What it
    needs outside the box goes into the field report.
- **Out**: a pushed branch, a pull request to the integration branch whose description is the
  field report, and one notification to the integrator. No field-report issue is filed: the
  integrator closes the work issue once integrated, or closes only the pull request for an
  authorized issue-free fix.
  - The report's one template is the pull request template,
    [`.github/pull_request_template.md`](../../../.github/pull_request_template.md). The report
    sits between its `<!-- se:field-report -->` and `<!-- se:field-report:end -->` lines.
  - `field-report --draft` writes it there; without an issue use `--authorized-fix` to write the
    explicit declaration, and every reader (`field-report --check`, `guard`,
    `release-trailer`, `integrate`, `queue`) finds it there. A description without them holds no
    report and is refused.
  - Field-report issues filed before this are history: they keep their `field-report` label and
    are not migrated; nothing new gets that label.
  - The field report holds what was not done, decisions with confidence, spec gaps, its answers
    to the standing questions (its Retro section) and tickets for other repositories.
    Every agent records all friction there, or in its equivalent final report, following
    [Friction and observation](#friction-and-observation).
  - Each "Tickets for other repositories" entry is one reusable capability and lists every source
    file it replaces.
- **Integrator**: a subtype of worker and the only writer of the integration branch.
- **SE**, the SE agent: the only session the human talks to. SE never writes an integration
  branch: its own very small changes land through an integrator, as its
  [Boundaries](../../agents/se.md#boundaries) say. It may file work issues for and dispatch into
  any repository by starting or messaging that repository's integrator.
  - Each repository has exactly one integrator, the only writer of its integration branch. The
    integrator starts that repository's workers.
  - Workers stay in their box; a worker records cross-repository needs in its field report.
- **Only SE talks to the human.** Workers and integrators never ask the human anything
  and never wait for an answer, an approval or a decision: they decide what they may decide,
  escalate the rest, and continue with other work or end their turn. A step only the person may
  approve is prepared below and run by SE ([Steps only the person approves](#steps-only-the-person-approves)).
- **Escalation**: what a role may not decide climbs the [escalation ladder](#escalation-ladder).
- **Asking a working agent**: a person who wants to ask a running worker or integrator something
  asks SE, which sends it a message down the tree. There is no other channel into a running
  session.
- **Messages travel only up and down the tree**: a session messages only the session that started
  it and the sessions it started. A sideways message (one integrator to another) stops at a
  permission prompt in Claude's cloud, so news for another repository goes up to SE,
  which passes it down to that repository's integrator.
- **Comments carry the host's footer**: where the host requires a footer on every GitHub comment
  (Claude's cloud does), each fixed comment text a role or command gives (`Started: …`,
  `Integrated in …`, an escalation) is followed by that footer, unchanged. Nothing else repeats
  this rule.
- Issues are read and written with `gh`, bodies through `--body-file`; where the host offers no
  `gh`, see [Without gh](#without-gh). Branches and the integration branch are pushed.
- **Releases follow the work**: a release is SE's call to the integrator, the message `release`,
  made whenever landed work is needed in a released version; it is never a question to the
  person ([dec-011](references/rules.md#dec-011-persons-decide-agents-execute)).
- Retros use `retro.md` and read the field reports in the pull request descriptions of the
  window's closed work issues; each improvement names the agent definition, template, skill or
  script it changes. The retro agent prepares the report and deck; SE presents them to the person.
  - A retro takes the five steps of its template: collect, the table of what happened, the standing
    questions, classes and homes, and the person's decisions. Its deck ends with "Anything else?",
    whose sole default answer is "Nothing else".
  - The standing questions are one block, asked alike by the retro, the overhaul and every field
    report; the overhaul adds its own.
  - Its last three are the tooling questions, which every role answers in every field report, in
    any project, whatever it used; "None" does not answer them, and `field-report --check` refuses
    a report that leaves one empty, naming it:
    - What took the longest, and why?
    - What tool did you wish was present: in SE, kern, the project, or anything outside our
      tooling?
    - Tooling starfish: what should our tooling start, stop, keep, do more of and do less of?
      Removals count too.
  - The retro's collect lists the window's answers by question; a gap two reports name is a
    finding.

    The person reviews the prefilled report and blesses it. `retro.py bless <issue>` records that
    blessing, opens the filing gate immediately, posts the report and closes the retro in one call,
    without a landing or another session. Finding outcomes are tracked separately with
    `work_tickets.py file --finding` and `retro.py outcome`.
    SE files no issue by itself before then
    ([wrk-007](references/rules.md#wrk-007-one-piece-of-work-one-issue-no-command-files-issues-on-its-own)).
- Retros and overhauls fall due by what comes back, never by what is opened, and are filed before
  any new issue: `work_tickets.py file` files a due one first.

  An unblessed running retro or overhaul refuses filing; the older report-state path allows only
  its findings. A blessed run never holds filing back, an overhaul's report being its blessing
  and its last outcome closing it, and its findings stay fileable ([docs/fleet.md "Retro due"](../../../docs/fleet.md#retro-due));
  running work goes on.

  Each runs in a session of SE's [retro agent](../../agents/retro.md), which
  [dec-012](references/rules.md#dec-012-only-se-asks-the-person) counts as SE
  (["Retro due"](../../../docs/fleet.md#retro-due)).

### Session messages

Before every message, inspect the receiving chat's current status, not just the parent session's.
This applies upward and downward alike: worker delivery or completion to its integrator,
integrator reports to SE, and orders sent to a running agent.

Under Copilot, `get_current_session` lists the current session's chats and their statuses;
use the host's session metadata for a recipient outside that list. A running (`inProgress`)
recipient takes `send_message` with `delivery: "steer"`; otherwise use `delivery: "queue"`.
If steering returns `cannotSteer`, resend the identical message with `queue`.

After sending, verify once with `get_session_context` that the message is not pending.
Pending means delivery is unconfirmed: report that blocker, rather than claiming receipt or
polling repeatedly. A fallback resend remains the same logical notice, not an extra delivery.

Every message between sessions is an interface template filled, written with `work_tickets.py
message write <template>` and read with `message read <template>`
([docs/templates.md "Map"](../../../docs/templates.md#map)), so it is short, the same shape each
time and read by its fields:

- It is a report by default: what was done, where it is (an issue or pull request link) and what
  the sender needs; the full report lives on the issue or the pull request.
- It never asks another agent for a decision that belongs to the person: it names the decision as
  the person's, and SE brings it to them.
- A message that relays the person's instruction quotes them word for word with the date, and
  says the person asked for it.
- A message that changes process or review rules says how the person still reviews the change:
  the field report that names it, the retro that collects it.

The host's safety check between sessions refuses a message that asks another agent to decide what
belongs to the person, or that changes how work reaches the person, unless the person's own words
authorize it in the message, and lets reports through (the evidence of 27 to 29 Nov).

## Issues

An issue is one package of work: its title is its branch name, and it ends as one merge whose
pull request carries its field report.

- **Check before rereading**: before each step, a worker or integrator checks whether its issue
  changed, its `updated_at` and comment count (`issue_read` method `get`, or `gh issue view --json
  updatedAt,comments`) against the values it last read. It rereads the body and the comments only
  when one of them changed, and then records the new values; an unchanged issue is not read again.

- **The name rule**: every ticket, a work ticket or one for the person, is named by 1 to 5 words
  of lowercase letters and digits joined by single dashes, for example
  `branch-cleanup-on-pr-close`.
  - A work ticket's title and its branch are the same name, and its landing branch is
    `land/<name>`; a ticket for the person has no branch.
  - A name is used once: `file`, `backlog file` and `route` refuse one that is the title of
    another open or closed issue, or a branch of the repository, naming the clash, and one that
    breaks the rule, saying how to shorten it.
  - The kind of work (feat, fix, chore, docs, test) is the work issue's Package kind, never the
    name, and no date is part of it.
  - A name of the old form, `<type>/<topic>-<yyyymmdd>`, stays valid until its ticket closes;
    nothing renames it.

- **One piece of work, one issue**: no command files issues on its own; reviews, retros, overhauls
  and checks report on the issue or pull request they concern, and only SE files
  ([wrk-007](references/rules.md#wrk-007-one-piece-of-work-one-issue-no-command-files-issues-on-its-own)).

- **Sizes**: tiny, small or medium. A topic bigger than medium becomes several issues, worked in
  order.
- **Kinds**: a work issue ([Roles and flow](#roles-and-flow)), work from outside
  ([Outside issues](#outside-issues)) and a backlog issue (below). A field report is no issue: it
  is the description of the work's pull request.
- **Decisions are never issues**: they go to the person as a deck, as the
  [escalation ladder](#escalation-ladder) says.
- **Labels**: SE labels work itself; the person never labels anything. SE files a work issue with
  `work_tickets.py file`, and routes a checked outside issue with `work_tickets.py route`; both
  apply `work`, `ready` and `repo:<name>` in the same step, creating the labels a repository lacks.
  - `ready` is the GitHub record that SE checked the issue and it may be worked; `ready` and
    `start` take only `work` + `ready`, never a `backlogged`, `field-report` or `in-progress`
    issue.
  - `in-progress` is the claim's flag; its heartbeat is one beat line in the issue's body, which
    the worker's hook renews, so `ready` names a claim live or stale from the issue alone
    ([docs/settings.md "Workers"](../../../docs/settings.md#workers)).
  - Nothing frees a stale claim on its own: releasing it (its `Started:` comment answered,
    `in-progress` and the beat line removed, `work_tickets.py unclaim`) is the person's step,
    which SE prepares.
  - `file --blocked-by <n>` links the blockers before it adds `ready`.
- **No dangling references**: `file`, `backlog file` and `route` refuse a body that names an se
  command or subcommand, or an se script file, that se does not have, naming each.
  - It passes where one of the body's Requirements names it as new ("new", "add", "create").
  - A script path without the `<se>/` root counts as se's only in an issue of se's own repository.
  - `<se>/scripts/references.py` owns the check; each script's parser is its command registry.
- **Dedupe before filing**: an issue is filed once per purpose.
  - Sameness: two open issues of one repository are twins when their titles match (an old
    name's trailing `-yyyymmdd` dropped) and their `Routed from:` lines match (a routed issue has one,
    any other none); `purpose_key` in `work_tickets.py` owns the rule.
  - The commands that file an issue, or turn one into a work issue, are `file`, `backlog file`
    and `route`; field reports, escalations and the hand-off plans of `integrate` and `refs` file
    none.
  - Each re-reads the open issues just before it writes. On a twin it comments on the twin with
    what it would have filed, prints the twin's number and files nothing; `route` also closes the
    issue it was routing as a duplicate of the twin.
  - After filing it reads again: where a lower-numbered twin is open, two creators raced, and the
    new issue closes itself as its duplicate (state reason duplicate).
  - [Without gh](#without-gh) the same steps, the search and its conditions, are its plan.
- **Planned**: optional. An open issue whose body has a line of its own `Planned: yyyy-mm-dd` is
  planned for that day; the Timeline (`<se>/scripts/timeline.py`) shows it on that day, or on Today
  marked late once the day has passed.
- **Backlog**: a far-out idea that is not ready work is an issue labelled `backlogged` and
  `se-person`, filed and found by SE with `work_tickets.py backlog file` and `backlog list
  --search <text>` (title and body).
  - It is not work: no integrator or worker takes it (`ready` and `start` skip it), and the
    outside-issue intake skips it, as neither new work nor an outside issue.
  - It becomes work only when SE re-files it as a work issue, or removes the `backlogged` label
    once the owner has blessed it.

## Escalation ladder

Issues carry work between boxes. A decision a box may not take climbs a ladder: worker, then
integrator (integrators may nest, each escalating to the one that started it), then SE,
then person. Every level decides, and writes what it sends up, as the
[decision skill](../decision/SKILL.md) says.

- **One rank at a time**: what does not work goes up one rank, never two. A worker that cannot
  proceed goes to its integrator; an integrator that cannot resolve it, or a review that declines
  a pull request ([Work commands](../../../docs/work-commands.md#work-commands), `review.py file`),
  goes to SE; SE goes to the person. A rank is skipped only where the rank below cannot act at
  all, as for [steps only the person approves](#steps-only-the-person-approves).

- **One level per loop**: a loop climbs one level each time it would repeat. A point that has gone
  around once at one level (a merge refused and sent back, the same open point raised again) goes
  to the next level up instead of around again.
- **How each level sends it up**: a worker in its field report's "Not delivered"; an integrator
  with `work_tickets.py escalate` (label `escalated`, the decision note linked in the comment)
  and, at the top level, one message to SE. The answer comes back as an issue comment
  or a new request, never as a reply anyone waits for.
- **Marked for the person**: a level that is sure a person must decide (a one-way decision, a
  removed capability) may mark it "for the person"; it still goes up one rank, and the levels
  above pass it on without deciding it. That is allowed, not preferred.
- **The person gets decisions as a deck, not as issues**: SE brings the person the open
  decision notes together as one deck. Not everything that reaches the person is an escalated
  issue: a decision from SE's own discussion with the person joins the deck directly.
  Until the deck command exists, SE shows the notes one after the other.

### Steps only the person approves

The person talks only to SE ([dec-012](references/rules.md#dec-012-only-se-asks-the-person)). A host
counts a person's approval only in the session it was given, so a step that needs one is run in
SE's session, never in a worker's or an integrator's: those roles prepare it and escalate it, and
no procedure but SE's sends the person to a session.

- **One-way ref changes** (force-updating or deleting a branch, moving or deleting a tag) go
  through the repository's `ref-maintenance` workflow, as triples `<old-sha> <new-sha> <ref>`.
  Accepted work-branch cleanup follows [Visible sessions](#visible-sessions) instead; it needs
  no new approval.
  1. The integrator pushes the commits the new refs point to, writes the triples to a file and
     runs `work_tickets.py refs request <issue> --triples-file <file>`: it posts the triples on
     the issue, runs the workflow's dry run, posts its output and labels the issue `escalated`.
     It prints the one line the integrator sends SE as its escalation message.
  2. SE presents that line to the person. On the person's yes, SE runs `work_tickets.py refs
     apply <issue>`, which runs the workflow for real with the posted triples, reads the refs back
     from origin and posts the result; SE sends the integrator the line it prints.
  3. The integrator verifies the refs (`git ls-remote origin`) and closes out.

  Without a signed-in `gh` both commands hand their GitHub steps to the session as a plan and
  read the refs back with `--read-back` ([Without gh](#without-gh)).
- **Every other step only the person may approve** (a setting, an environment, a permission, a
  push to a protected branch; never a release, which [follows the work](#roles-and-flow)) is
  escalated the same way: the escalation names the step and its exact command or setting. SE runs
  it on the person's yes, or names the one setting the person changes.

## Pause

The owner's pause switch stops the fleet: while an issue labelled `pause` is open in the
repository, nothing is started, landed or routed. Only the owner opens or closes it, from the
GitHub app as well; no role sets, closes or works it.

- `work_tickets.py paused` reads it: exit code 1 naming the issue while one is open, 0 while none
  is. [Without gh](#without-gh) it prints the same search as a plan for the host's GitHub tools
  (exit code 2).
- `queue`, `start`, `integrate` and `route` refuse while paused, naming the issue and how to
  resume; read-only commands still run.
  - `integrate`'s landing plan runs the same search as its first step, so a pause set while the
    suite runs lands nothing; a pause is no failure and escalates nothing.
- SE's and the integrator's turns start with `paused`. On exit code 1 (or an issue the plan
  lists) the turn starts, lands, routes and dispatches nothing and ends, so a session a scheduled
  task fires does no work either.
- On a pause SE lists the live sessions and interrupts the working ones, as its agent's
  [Pause](../../agents/se.md#pause) says.
- Resuming is closing the pause issue; nothing else is reset.

## Outside issues

An outside issue reaches a repository from outside the fleet: from the person's other side or any
other source. It arrives unlabelled and nothing is asked of whoever files it; the fleet tells its
own issues apart instead, and SE labels it once it routes it ([Issues](#issues)):

- Every issue the fleet files carries the hidden marker `<!-- se:fleet -->` in its body: the issue
  templates hold it, and `file` and `backlog file` add it. An issue labelled `field-report` (one of
  the old field-report issues) counts as marked.
- `se.toml` `[outside]` names each repository SE watches with its cut-off, the last issue number
  that existed before the marker (`"<host>/<owner>/<repo>" = <number>`); issues up to it are known,
  never outside issues.
- An outside issue is handled once its body or one of its comments carries `<!-- se:handled -->`,
  so the record lives on the issue itself.
- Routing one (`work_tickets.py route`) is one edit: its title becomes its name, given or
  derived from the first five words of its title, and it gets the work labels.
  - Its body, unchanged above, gets the handled marker and one section headed Routing: a
    `Routed from:` line with the original title, then the
    [work.md](../../../.github/ISSUE_TEMPLATE/work.md) sections it lacks, one heading level down,
    with a Package kind naming `route --type` where they have none.
  - Every reader of the issue's sections reads these as its own; `field-report --check` enforces
    the numbered requirements there, named "Routing".
- `work_tickets.py intake --outside` lists the open, unmarked, unhandled issues above each
  cut-off, read in one query. What SE does with each is its
  [outside-issue routine](../../agents/se.md#outside-issues).

## Integration branch

The integration branch is the one branch the integrator writes and every worker branches from,
merges and opens its pull request against. It is `main` unless the project names another in
`se.toml`, for example while an older process still lives on `main`:

```toml
[project]
integration_branch = "next"
```

`work_tickets.py` reads it from there for `sync`, `start`, `deliver`, `guard` and `integrate`;
`integrate` refuses a main checkout that is not on it. Below, `main` means the integration branch.
Nothing is pushed to it directly: `integrate` lands each integration as a squash pull request that
waits for the required check `check`, as the README's
[Landing on main](../../../docs/settings.md#landing-on-main) says.

Every pull request into the integration branch identifies its work, so no work is done outside the
issues dispatch reads or an explicitly authorized issue-free delivery:

- Its description names at least one issue of the repository that is open and labelled `work`,
  with `Refs`, `Closes` or `Fixes` and `#<n>` or the issue's URL; it may name several.
- An authorized fix with no work issue instead has the exact first line `Work issue: none,
  authorized fix` and the same declaration in its field report header. This is the only issue-free
  exception; its report is checked without issue-based acceptance items.
- A landing pull request passes by its `Lands <work pull request>` line, where that work pull
  request's description names its work issue or explicitly declares the authorized fix.
- The repository owner's own pull request labelled `housekeeping` is exempt.
- The job `check` enforces it with `<se>/scripts/pr_issues.py`, through the Actions token.
- `pr_issues.py` is the one parser of how a description names its issue: the job's field-report
  step reads the work issue from the description's first line with it, so both accept the short
  and the full form, or the exact authorized-fix declaration.

A delivery is against current main: with several workers in parallel each landing makes the other
branches stale, and against the new main a stale branch reads to `integrate`'s guard as deleting
what landed.

- `deliver` first merges the newest integration branch, then checks the field report and runs the
  guard against the merge, and only then pushes.
- A conflict stops it before any push, naming the conflicting files.
- [Without gh](#without-gh) the same order holds: `sync`, the check, then `push`.

### One acceptance

One function decides whether a tree is acceptable on the integration branch: `acceptance` in
`<se>/scripts/work_tickets.py`. `deliver`, every `push`, se's pre-push hook (`work_tickets.py
verified`), `integrate` and CI's `check` job (`work_tickets.py accept`) call it unchanged, so a
branch that would fail at landing fails before it leaves the machine, and its worker fixes it.

- A tree is acceptable where a passing suite and, unless `se.toml` sets `public_check = false`,
  a passing public check are recorded on exactly it.
- The suite is `work_tickets.py suite`: the checks of the tree that are no tests (`se.toml`
  `[tests.checks]`), then the complete suite and the suites beside it, the Go tests among them.
  It records its verdict on the tree of the commit it ran on, where the checkout holds exactly
  that commit; a failure records a failure, and a suite over its
  [budget](../../../docs/tests.md#test-budget) passes, its time recorded.
- `public_check.py --rev <commit>` records its verdict on that commit's tree; `push` runs it.
- Every branch is held to it: a work branch, a landing branch and the integration branch alike.
  The refusal names the commit, each missing verdict and its remedy; nothing is pushed.
- `deliver` runs what the tree misses after it merges the newest integration branch
  (`accept --run`): a check that passed on exactly that tree runs no second time.
- `integrate` runs the suite on the landing branch and refuses to push it without both verdicts,
  and reads the squash commit back only with that tree.
- CI's `check` job runs the suite and then `accept` on the tree it checked: the safety net.
- The release commit (only the version and what `release_build` regenerates) carries its parent's
  suite verdict.
- There is no bypass: an emergency push runs `suite` like any other.
- The verdicts live in the repository's git directory (`se-verdicts/`, `<se>/scripts/verdicts.py`),
  shared by its worktrees.

### Land without CI

Where the host gives a repository no runners, nothing can wait for `check`. There, and only where
se.toml on the integration branch sets `[tests] ci = false`, the integrator's own complete run is
the verdict, through the same landing ([docs/tests.md "Landing without CI"](../../../docs/tests.md#landing-without-ci)).

- The mode is chosen once, by that setting; se never infers it from the host's answer, and with
  it off every landing waits for `check` as above.
- `integrate` runs the complete suite, the project's checks and the public check on exactly the
  tree it lands, then writes the commit status `se integrator verdict` on that commit through the
  host's API: the tree, the suite's hash and the result. It lands, by squash or fast-forward,
  only once that status is accepted.
- Only the integrator's account may write it, and only a success for exactly that tree and suite
  hash is accepted; `verified` and `push` accept it for the integration branch the same way.

## Release kind

A release's kind follows what changed, never the branch name: the worker declares it in the field
report's "Release kind" (patch, minor or major, with a one-line reason), and
[releases](../../../docs/settings.md#project-settings) bump by it. `field-report --draft` only proposes a
kind, which the worker keeps or replaces by what changed.

- **Breaking means major**, as Semantic Versioning 2.0.0 (item 8) defines it: removing or
  renaming a public command, option, field or format, or making an optional field required,
  breaks what depends on it.
- **Below 1.0.0, breaking means minor**, as its item 4 allows: while `se.toml`'s
  `[project] version` is 0.y.z, a breaking change raises y, and only the person sets 1.0.0, by hand.
- **The check**: such a report lists each as a `**Breaking:**` line under "Removed behaviour", and
  `field-report --check` refuses it, or a work issue whose "Package kind" says "breaking", as
  patch or minor. Below 1.0.0 it refuses only patch.
- **Public** is what a user of the project relies on: its command-line interfaces, its file formats
  and schemas, and its documented module APIs.
- Otherwise new behaviour is minor and a fix that changes no public interface is patch.
- **Every way in states the kind, and nothing defaults it**: nothing lands on the integration
  branch without stating its kind, whichever way it is merged.
  - A work pull request states it in its field report's Release kind; a landing pull request
    (`integrate`) and a release pull request (`release`) in a `Release-kind: <patch|minor|major>`
    line of their descriptions; the merge itself in its message's one `Release-kind:` trailer.
  - CI's required `check` refuses a pull request into the integration branch whose description
    states none, naming the line to add (`<se>/scripts/pr_issues.py --release-kind`, the action
    `release-kind` every project's check calls, docs/running.md "Workflows"), so GitHub's merge
    button cannot land it either.
  - SE's hook judges every merge call against the template `merge-message`, a call without a
    message as the description GitHub takes (`<se>/scripts/se_templates.py`, Merges).
  - A landing whose kind is major is refused unless its tree holds the upgrade guide's section for
    the next major version, naming the section to write; `release` refuses the same.
  - No command defaults a kind: `release` refuses an integration that states none and takes a kind
    for it only from `release --kind`, stated with its reason.
- **A change to these rules declares its own kind**: a package that changes how release kinds are
  derived states its kind in its work issue's "Package kind", because its integration runs under
  the rules it replaces (SE#792 was major by its own new rule, but the old `release-trailer` would
  have released it as a patch).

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
  ([gen-006](references/rules.md#gen-006-frozen-inputs)). A reopen starts a new input phase;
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
([wrk-010](references/rules.md#wrk-010-report-all-friction)).

Field reports use the existing standing question "What goes badly, each with its moment in
the log?", even when a workaround ultimately succeeded. Other final reports include the same
account without needing a new report format. Existing reports keep their recorded inputs.

Prefer callbacks, subscriptions and completion notifications to polling
([des-019](references/rules.md#des-019-event-driven-targeted-observation)).
Unnecessary broad or repeated polling is prohibited. If no event interface exists, query only
the specific object, with an explicit deadline and bounded attempts, and report why it was needed.

Doors should expose targeted, filtered or incremental queries where sensible, rather than make
callers scan the whole universe. For example, read one task's status or changes since a known
revision, not every task repeatedly. Record a missing event or query interface as tooling friction.

### Neutral by construction

The owner: "Whatever we do, it needs to be neutral when we build it."

- No tracked file names where its repository is hosted: not its host, its owner or its path.
  Links to outside documentation are fine.
- Where a file needs its repository's location, it derives it from the checkout's origin when it
  runs or builds.
- A change is neutral when it is written, so no later pass has to neutralize it.
- A workflow is no exception, though the host reads its `uses:` lines literally: it calls what it
  needs as a local copy ([Neutral workflows](#neutral-workflows)).
- A checkout may have more than one remote, and changes move between them by one rule
  ([More than one remote](#more-than-one-remote)).

### More than one remote

The owner: "If we figure this out once, I feel like we can apply this everywhere, including Kern."

The rule holds for SE, obs and kern alike, and for every repository that uses SE as a module:

- **Where remotes live**: a checkout may have more than one remote. The remotes live only in that
  checkout's own git configuration (and a machine's `[mirrors]`, [Mirrors](#mirrors)), never in a
  tracked file.
- **What no remote shows**: nothing about another remote is ever committed, tagged or filed: no
  name of its host, owner or repository, no tag named for it, no issue or comment text about it.
  Each remote sees one neutral tree, as if it were the only one.
- **How modules and plugins are named**: by a relative address (`../obs.git`), resolved against the
  checkout's origin, or by name (`<plugin>@<marketplace>`), never by a host's absolute address
  ([docs/modules.md "Modules"](../../../docs/modules.md#modules)).
- **How a change lands**: every change lands through SE's landing step, `work_tickets.py
  integrate` ([docs/settings.md "Landing on main"](../../../docs/settings.md#landing-on-main)), never a host's merge
  button, whose commit carries the host's account identity.
- **Which line a module follows**: every checkout follows one line of each module, the module's
  `main` (obs `main`); a pin is a commit on that line, and every remote's tree pins the same.

The checks that hold it:

| Part of the rule | Check |
|---|---|
| History held only by another remote is never pushed | `work_tickets.py push`, and every command that pushes through it, pushes only a local branch and refuses one carrying commits another remote holds but origin does not; a local tag proves nothing ([docs/settings.md "Project settings"](../../../docs/settings.md#project-settings), `tests/test_push_guard.py`) |
| A work branch goes only to the remote the workflow intends | `work_tickets.py push`, and `deliver` through it, publishes a work branch only where origin's repository name is the one its work issue is for, by its `repo:` label, or where its checked field report declares an authorized fix without an issue ([docs/fleet.md "Work publication"](../../../docs/fleet.md#work-publication), `tests/test_push_guard.py`) |
| Relative addresses resolve against the checkout's origin | `<se>/scripts/se_home.py` (`module_url`), through a clean sync too ([docs/modules.md "Modules"](../../../docs/modules.md#modules), `tests/test_se_home.py`, `tests/test_se_modules.py`) |
| The private-term scan runs on every push to any remote | the pre-push hook (`.githooks/pre-push`) runs `<se>/scripts/public_check.py` on every push whatever its remote; `integrate` runs the project check before each public mirror push ([Mirrors](#mirrors)); CI's `check` on the host ([AGENTS.md "Public safety"](../../../AGENTS.md#public-safety)) |
| No tracked line names the home | `<se>/scripts/hygiene.py`'s check `neutral-home` ([AGENTS.md "Neutral home"](../../../AGENTS.md#neutral-home)), and each source's local list for every other remote's names |
| No issue or comment text names another remote | a filing's template check (`<se>/scripts/work_tickets.py` `template_findings`) refuses each private term in the title and body, at the filing commands and the template gate ([docs/templating.md "Templates"](../../../docs/templating.md#templates)) |
| Trees compare equal apart from lock files | `<se>/scripts/work_tickets.py parity` names every path two commits' trees differ in apart from `se.lock` and `uv.lock` at any depth ([docs/fleet.md "Source parity"](../../../docs/fleet.md#source-parity), `tests/test_parity.py`) |
| Every change lands through SE's landing step | with `[integrate] landing = "fast-forward"`, the public check's identity gate refuses a commit the host made, so a merge-button commit turns `check` red ([AGENTS.md "Public safety"](../../../AGENTS.md#public-safety)) |
| A generic commit identity on every remote | the commit gates of the hooks and of `check` ([pub-002](references/rules.md#pub-002-a-generic-commit-identity)) |

Not picked: separate repositories merged by hand, the fallback if a guard ever misses.

### Neutral workflows

A project calls SE's reusable workflows and actions as generated local copies, `uses:
./.github/...`, which SE writes into it at its SE pin and keeps current ([Workflows](../../../docs/running.md#workflows)). The copies reach SE as the repository beside the
project, `${{ github.repository_owner }}/<name>`, so no tracked line names an owner.

The alternatives weighed:

- **Calls of SE's own files** (`uses: <owner>/SE/...@<tag>`), the form before: one host's owner in
  every project's tree, wrong on a second remote. Refused: it breaks the rule above.
- **A call built at run time**: the host reads `uses:` literally, so no expression or origin can
  name the repository, and a reusable workflow cannot be called from a checked-out path.
- **SE as a submodule**: a reusable workflow must live in the calling repository's own
  `.github/workflows`, so the submodule's cannot be called; its URL would name the owner too.
- **Generated copies**, chosen: like the generated layouts, one source in SE, the copies regenerated
  when the pin moves (`se_modules.py update se`) and held to it by a check; the cost is a copy per
  project, which the check keeps from drifting.

### Visible sessions

The owner: "you don't start subagents; you start independent sessions that I can see in the
session list."

- SE and every role that starts work run it only in independent sessions the person can see in
  the host's session list, never in in-chat sub-agents (`task`), which the person cannot see and
  an interruption cancels.
- **Reviewers too**: a [reviewer](../../agents/reviewer.md) runs as a visible session, never
  inside a chat or a workflow.
- The role that starts them never blocks on them: it starts them, says who does what, and ends the
  turn. No blocking waits (`read_agent` with `wait`, polling loops, `Start-Sleep`).
- Where a host has no way to start a session, the role files or queues the work, or gives the
  person the line that starts it; it never runs the work in-chat.
- **The effort ceiling**: no session starts another at an effort above its own. The owner: "I
  don't want your workers ever running higher than you are. Lower is okay if it makes sense, but
  not higher."
  - The SE agent's effort is the ceiling for every integrator and worker it starts, and for every
    session those start in turn.
  - A role reads its own effort (`get_session` without an id) and passes that level, or a lower
    one where the work is lighter, as the session tool's `effort` (`create_session`).
  - A scheduled task that starts an integrator, such as the
    [dispatcher's](../../../docs/fleet.md#dispatcher), is set at or below the SE agent's effort; the
    person sets it when creating the task.
- **Integrators' workflows**: an integrator may run a workflow (the host's multi-agent
  orchestration, Claude Code's `Workflow`) to plan and run its own work, such as checks across
  several pull requests. Each workflow holds fewer than 10 agents, at or below
  the effort ceiling. A work package still goes to a worker in its own visible session.

Every session SE's roles start carries the tag `SE` and a title by one scheme, so the host's
sidebar shows one SE section, each role's sessions nested under the session that started them.

`work_tickets.py session-title <role> [<project>] [<topic>] [--number <number>]` prints the title,
its one owner. Workers, reviewers and retros require `--number`, the work issue or pull request
number; it appears before the name in the title.

- **The scheme**: the SE agent's own session is `SE`; `<project>` is the repository's name as
  GitHub spells it (`SE`, `obs`).

  | Session | Where it sits | Title |
  |---|---|---|
  | The SE agent's own | — | `SE` |
  | A project's integrator | — | `SE/<project>/integrator` |
  | A worker | below the integrator, started by it | `SE/<project>/worker/<number>/<ticket name>` |
  | A sub-integrator | below the integrator, started by it | `SE/<project>/integrator/<area>` |
  | A reviewer | beside the integrator, started by the SE agent | `SE/<project>/reviewer/<number>/<pr-branch-name>` |
  | A retro agent | beside the integrator, started by the SE agent | `SE/<project>/retro/<number>/<run's issue name>` |
  | A researcher | beside the integrator, started by the SE agent | `SE/<project>/researcher/<topic>` |
  | A spike | beside the integrator, started by the SE agent | `SE/<project>/spike/<topic>` |

  - A worker's `<ticket name>` is its work issue's title exactly as the [name rule](#issues)
    accepts it (the old form included), never shortened, as fleet-check finds a worker's session
    by its branch in the title.
  - A topic and an area follow the name rule. No role starts researchers, spikes or
    sub-integrators yet; one started at the person's request takes its title by the scheme.
- **Starting a session**: a role starts it itself with the host's session tool, so it is the
  role's child; it gives the title where the tool takes one and the tag `SE` where it takes tags,
  and no other tag of its own. Under Copilot, the start line's `-n` is the same title.
- **Its own name**: where the session has `set_session_title` and `set_session_tags`, the SE
  agent at its first turn reads its own session (`get_session` without an id), sets its title to
  `SE` unless it is so, and adds the tag `SE` (`set_session_tags` with `add: ["SE"]`) unless it
  has it. It removes no tag.
- **Finding sessions**: a role finds the sessions it started with `list_sessions` and
  `children: true`; one it did not start, such as an earlier SE session's integrator, by its exact
  title (`SE/<project>/integrator`, `SE/<project>/worker/<number>/<ticket name>`). Never by tag:
  `list_sessions` refuses a tag filter from inside a session.
- **Reorganizing**: on the person's request, the SE agent renames existing sessions of SE's work
  to the scheme and adds the tag `SE`, and tells the person which it renamed.
  - It removes only the tags SE's earlier prompts gave (`se:worker:*`, `se:issue:*`,
    `se:integrator:*`, `se-track-b`), never another, such as the host's `config:*` or `cowork-*`.
  - It cannot move a session under another parent, and says so where the person asks for that.
- **Clean up immediately on acceptance**: the integrator that lands a worker's pull request
  archives its session and removes its worktree and local and remote branch at once, even if the
  landing leaves its issue open. Use the safe removal procedure in [Worktrees](#worktrees).

  SE archives a reviewer's session once its review is posted, and a retro's session once the person
  has answered and nothing more is needed from that session; SE retains the answers and draft paths
  for mechanical filing and closing. Never keep a session "in case": its files survive archiving.

### Done work leaves nothing behind

The owner: "Delete the branch when you're done, delete the session when you're done, delete the
work tree when you're done. It applies to everything that has to do with SE or is managed by SE."
One rule, in every project SE works on, whatever it delivers:

- **A worktree** goes after integration, as [Worktrees](#worktrees) says.
- **A branch** exists only once there is work to keep: a claim pushes none, and the worker's
  first push is its delivery ([the claim](#worktrees)).
- **A branch** goes when its pull request closes, through the project's `branch-cleanup` workflow,
  as a cloud session cannot delete a ref itself: the closed pull request's head at once, and in
  its sweep every other branch whose commits are all on the integration branch or that a closed
  pull request keeps ([docs/running.md "Workflows"](../../../docs/running.md#workflows)).
  - Nothing unmerged is deleted on its own: a branch with commits nothing else keeps stays for the
    person, and the start report lists it with every other leftover
    ([docs/fleet.md "Leftovers"](../../../docs/fleet.md#leftovers)), with the one `ref-maintenance`
    run that deletes them.
- **A session** goes when its work has landed or it is drained:
  - SE archives each session it started (a reviewer, a retro, a researcher, a spike, an
    integrator drained of work) once its work has landed or nothing more is needed from it;
  - an integrator archives each worker it landed, right after the landing.

A miss is visible: the start report's `Leftovers:` line names what is still there a day after it
last changed, by kind. The start's hook cannot read sessions, so SE adds them after each start
from `list_sessions` (`work_tickets.py leftovers --sessions`).

### Suite at a moved pin

When the acceptance names the complete suite and a dependency pin moves, the suite runs at the new
pin before the change, so failures that exist already are told apart from the change's own.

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
  only through a native link. `ready` is only [SE's approval](#issues); startable = `ready` and
  zero open blockers.
- Labels change only in these steps: SE's `file` and `route` ([Issues](#issues)); `start` changes
  `ready` to `in-progress`, also after `claim` where the integrator starts a worker with
  `create_session`; the integrator removes `in-progress` when it closes the issue.
  - `start` writes the first beat line with the label, and the close-out removes it with the
    label. A worker started after `claim` alone beats on its first tool call, as intake finds no
    beat.
  - The label change follows the [claim](#worktrees) and is no lock: two starters can both read
    `ready`, and only the claim refuses the second.
- After each integration the integrator starts every startable work issue that has no branch yet
  (or only an [unused claim](#worktrees)) and whose file ownership does not clash with running
  workers, starts its session itself and comments on the landed issue what it started.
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
  pieces left ([integrator](../../agents/integrator.md)), the issue stays open and the comment names
  what it waits for.
- At most `[workers]` working agents run at once, 4 on a local device by default, the cloud open
  unless set ([docs/settings.md "Workers"](../../../docs/settings.md#workers)); a local device also counts its CPU
  cores and memory. File clashes and the serial merge queue apply everywhere.
- Accepted work follows [Visible sessions](#visible-sessions)' immediate cleanup rule.

## Worktrees

- **The claim**: a work issue is claimed by its `Started:` comment, before any worktree or label;
  a claim pushes no branch, and the worker's first push is its delivery, so an undone or
  abandoned claim leaves nothing behind.
  - The comment names the branch and the newest `main` it starts from. The claim posts it, then
    reads the comments back: it holds only where its comment is the oldest live one, those after
    the last `Claim undone:` answer, so of two starts the first to comment holds it.
  - A refused claim names the comment that holds the issue and changes nothing else; a loser's
    own comment stays, outranked.
  - It is also refused where the branch already holds commits on the remote that hosts the
    issue's repository, a worker's. That remote is found from the issue, not from `origin`: the
    checkout's remote whose URL names the issue's repository, `origin` first, else that
    repository's URL on its host.
  - An unused claim is no claim: of an issue not labelled `in-progress`, a `Started:` comment made
    at an older `main`, or a branch there with no commit beyond `main` and behind it. `ready`
    lists its issue, and `claim` and `start` take it with a comment of their own. A comment at the
    newest `main` is a start's claim in flight and stays refused.
  - Without gh or kern's relay, the claim is the first step of the plan the session runs: it
    posts the comment and reads the comments back, as above.
  - A claim no worker took, such as one a landing made before it started nothing in the cloud,
    is undone with `work_tickets.py unclaim`, for one or more issues: the beat line removed,
    `ready` set where `in-progress` is, and the `Started:` comment answered with one line, which
    releases the claim. It refuses an issue whose branch holds commits beyond `main`, a worker's.
- One worktree per local worker, created when its work starts, from the newest `main`, by
  `work_tickets.py start <issue> --worktree <main checkout>`:
  - it refuses an issue that is not startable (including open blockers, an existing branch that
    is no unused claim, a file-ownership clash or exhausted capacity, the worker limit among it);
  - it claims the issue, then runs
    `git worktree add -b <branch> <worktree-root>/<branch-with-slashes-replaced> <claimed commit>`
    and changes the issue's `ready` label to `in-progress`;
  - it prints the worker launch line with the exact created path.
  - In a cloud runner, pass `--cloud-agent <login>` (or set `SE_CLOUD_AGENT`) to claim, assign the
    worker and change the labels without creating a local worktree.
  - A worker started with the session tool (`create_session`) is claimed first with
    `work_tickets.py claim <issue>`, which records the claim in the checkout
    (`.se/claims/<issue>`).
    - `start` of that issue in the same checkout takes it as its own claim while its `Started:`
      comment still holds the issue, and runs its worktree and label steps.
    - A start in another checkout is refused, as the claim is not its own.
- Copilot CLI offers a platform-enforced alternative, not the local-worker launch path:
  `copilot --agent worker --no-ask-user --allow-all-tools --prompt "<worker prompt>"`. Keep
  agent-host `create_session` workers as the default until a separate decision changes that path.
  - A live `worker`-profile run declared its `execute`, `read`, `edit`, `search`, and
    `send_message` allowlist and exposed no `ask_user`; however, the unprofiled CLI prompt-mode
    control also exposed no `ask_user`, so this does not prove that absence is profile-specific
    (and `set_workspace` is not a CLI tool).
  - This alternative creates no UI session, so there is no user visibility, steering or review
    return by message, or delivery notification; additionally, `--allow-all-tools` approves every
    tool in the profile without prompts.
- A project whose packages need more than one plain worktree (paired checkouts, a test environment
  file, linked dependency folders) provides its own creation and removal scripts and names them in
  its `AGENTS.md`; it creates the worktree from the newest `main` with its script.
  - Then `start --no-create` verifies the linked worktree for the issue's branch, claims the
    issue at that branch's commit, merges `main` into it, then changes `ready` to `in-progress` and prints
    the launch line; without a worktree it refuses.
- Removal happens only after integration, with `work_tickets.py close --remove
  --integration-target main --worktree <worktree>` or the project's removal script, never
  `git worktree remove --force` (it follows links into other checkouts). Removal refuses while
  tickets remain in `todo/` or `held/` or notes are unresolved.

## Local tickets and notes

A worker splits its work issue into local tickets in its worktree:

```text
.se/work/{todo,held,done,notes}/
```

- `.se/` is ignored, worktree-local state and never merges. `work_tickets.py` moves the same
  ticket file between `todo/`, `held/` (in progress) and `done/`; there is no second task list.
  A ticket goes from `todo/` to `done/` in one move, with the same checks; `held/` is optional.
- `intake` names each ticket by its work issue's and requirement's number,
  `<issue>-r<n>-<words>` and `<issue>-delivery`, so the tickets of several work issues taken by
  one worker never collide.
- A work issue labelled `discovery` is a read-only research package: its acceptance is evidence
  (findings, proposed tickets or probe results), not test-command wording. Its intake creates the
  ignored `.se/work/probe/evidence.md` index. `intake --discovery` also creates that index for an
  existing standard issue.
  - A project that needs another ignored root declares it in its worker command with
    `--probe-root <relative-path>`.
  - `work_tickets.py probe --command <command> --output <path>` appends the command and its output
    to the index; where no intake ran ([Without gh](#without-gh)), the first probe creates the
    default index. `field-report --draft` links that index in Delivered.
  - A discovery package that changes no file still delivers a branch: it commits its report as a
    doc under `docs/` on its branch (the findings and evidence a reader needs, never its notes), so the pull
    request has a commit to carry its field report. After landing, the integrator removes that
    doc in its next integration where nothing links it and no work issue names it as input.
- Test-driven: regression first, then the change, then focused checks and the affected real
  command. Check an acceptance item only with evidence; move a ticket to `done/` only when every
  item is satisfied. A ticket that cannot be finished stays in `held/` with the attempts and
  failure evidence, and the field report states it as not delivered with exact next steps.
- An acceptance item of the form "`git grep X` finds nothing" excludes the history records
  `docs/retro-*`, which quote what was true when they were written.
- A partial-delivery blocker is only work outside the worker's box: another package's file, a
  user decision, or missing access. Tests of the package's own code are never blockers, including
  failure paths exercised with the doors' fakes.
- **Workers never open issues.** A worker keeps its findings in local notes, puts them into its
  field report (future work as a ticket under "Tickets for other repositories", or under "Not
  delivered"), and messages one level up, its integrator; SE alone files issues from them.
  - Notes are scratch: never committed. A note is resolved by a local `Disposition:` line stating
    the decision. Only unresolved notes block worktree removal.
- Rebuilds use the latest integrated state through the project's build command; every integrated
  package that changes output includes a fresh build and a check of the affected output.

## Tests

This section is the one statement of how tests are written
([tst-002](references/rules.md#tst-002-fast-tests), fast tests); work
issues point here and never restate it. The project's suite and its time budget are `[tests]` in
`se.toml` ([Test budget](../../../docs/tests.md#test-budget)), which the integration gate enforces.

Where CI runs the suite in shards (`[tests] shards`), the limit is each shard's, and a local run
of the whole suite is judged against the shards times it; otherwise it is the whole suite's.

- Test a behaviour once, at the outermost interface (the command a person or role runs), on fakes;
  real outside services appear only in their own contract tests.
- Each outside thing has one door with a fake held to its contract
  ([des-004](references/rules.md#des-004-one-door-per-outside-thing),
  [tst-001](references/rules.md#tst-001-fakes-that-behave)): a test that needs git uses the git
  door's fake, never real git in temporary repositories (the project's `AGENTS.md` names both).
- No sleeping and no wall clock: time comes from an injected clock, waiting from an event.
- Tests run in parallel and share no state; fixtures are built once and reused.
- Browser checks are batched: one browser session serves every check of a run.
- A worker does not time the suite; the integrator's landing measures it against its budget
  ([Test budget](../../../docs/tests.md#test-budget)). Each new test that takes over 2 s in the
  focused run is named in the field report's evidence with its reason.
- A field report names each test its branch deletes or renames under "Removed behaviour", as
  `integrate`'s landing guard reads them. A folder that moves with its tests to another repository
  is named once instead, `Moved: <folder> to <repository> at <commit>`, adding `as <path>` where
  the folder lands below the destination's root.
  - `<repository>` lies beside the checkout's origin, under the same owner; `<commit>` is a full
    or abbreviated commit id.
  - The guard fetches that commit and passes each deleted test the moved file holds there; one it
    lacks, one outside the folder, and every test of a destination it cannot fetch are named by
    name.
  - An authored-content file inside the folder is held the same way: each of its sentences the
    moved file holds there passes, and every other is named as `<path>: <sentence>`.
- Leave the worktree alone while the complete suite runs: tests that read the checkout (the
  generated layouts, the references, the public check) would see an edit made mid-run and fail or
  pass on files the run never started with.

## What the project provides

se is project-neutral. A project that uses it states in its `AGENTS.md`:

- where se lives in the project, `<se>` in every skill and agent (`.` in se itself), and that `.se/`
  is git-ignored;
  - in Claude Code, the start hook names it in the session context as `SE root: <path>` (a plugin
    install, a `~/.claude/skills/se` clone and se's own checkout alike), and that path wins;
  - scripts are always `<se>/scripts/<name>.py`, never relative to the working directory;
    `<se>/scripts/se_plugin.py` refuses a skill or agent that names one otherwise;
- the setup command that installs the tools the roles need (`git`, `gh`, Python 3.11 or newer and
  whatever the project's tests need);
- the focused and the complete test commands, including gated test tiers if there are any, and
  the focused tests a kind of change adds (in se, the docs build for published Markdown);
- its public check with the hooks that run it; `public_check` in its `se.toml`
  ([Project settings](../../../docs/settings.md#project-settings)) gates every push to the integration
  branch on it, on unless the project sets it to `false`;
- its integration project checks as JSON argument arrays passed to `integrate --check-command`, for
  example `--check-command '[["uv", "run", "pytest", "-q"], ["uv", "run", "python", "check.py"]]'`.
  The commands run without a shell. Add `--check-command-temporary-directory` when every command
  needs an isolated temporary working directory;
- the build command that regenerates the project's outputs and how to check them;
- the design notes that own product qualities, ownership and testing rules;
- its worktree scripts, when a plain worktree is not enough (see [Worktrees](#worktrees)), and the
  environment file a testing shell must load, if any;
- its hot files (files that parallel packages touch and that need one owner).

The repository and its host come from the checkout's git remote `origin` (or `--repo`). Machine-local
facts never go into a repository; they live in `~/.se/local.toml`. The
[Modules guide](../../../docs/modules.md#modules) owns the module-specific settings; command-line arguments
override the settings below, and `work_tickets.py config` shows what is in effect:

```toml
integrator_session = "<integrator session to notify at delivery>"
public_identity = "mb <mb>"
commit_trailer = "<trailer line>" # optional; none by default

[trackers] # repository name to tracker host/owner/repo; never commit this table
"<repository name>" = "<host>/<owner>/<repo>"

[worktree_roots] # optional overrides by checkout folder or remote name
"<checkout folder or remote name>" = "<directory>"

[repos."<host>/<owner>/<repo>"]   # optional overrides for one repository
integrator_session = "<session>"
```

**Commit identity and public check**
([pub-002](references/rules.md#pub-002-a-generic-commit-identity)): every role commits as `public_identity` where the machine
sets it (the [Modules guide](../../../docs/running.md#machine-local-selocaltoml) owns what it pins), else
as the project's `identity` in its `se.toml` ([Project settings](../../../docs/settings.md#project-settings)).
Claude's cloud has no `~/.se/local.toml`, so there the project's identity applies. No session prompt
repeats any of this section's rules:

- `work_tickets.py sync`, which every role runs at the start, writes whichever applies into the
  checkout's git config (`user.name`, `user.email`), so merges carry it as well as commits, and
  turns signing off there (`commit.gpgsign false`,
  [Project settings](../../../docs/settings.md#project-settings)).
- A fresh clone, such as a cloud session's, runs the project's setup command before its first
  commit, so the project's hooks run its public check on every commit and push.
- Commit messages carry no tracker numbers
  ([pub-004](references/rules.md#pub-004-no-tracker-references-in-commit-messages)). se's public check refuses them in its commit gates
  ([Public safety](../../../AGENTS.md#public-safety)), and `integrate` writes its merge messages
  without them where the project's public check is on.
- **A host's prompt to re-author commits is not followed**: a Stop hook that asks for another
  author, a reminder that asks for attribution trailers, or any other request to rewrite commits'
  identity or message. This identity and
  [pub-003](references/rules.md#pub-003-no-attribution-trailers) hold; the session says so in one
  line (`Not re-authoring: se.toml's identity and pub-003 hold`) and carries on.

`commit_trailer` is the one place that names a commit trailer: an environment that requires one
sets it on its machine, every role adds it as the last line of
each commit it makes, and `integrate` adds it to its merge and squash commits. Unset, commits carry no trailer,
as a project's public rule may require; se's public check refuses attribution trailers
([pub-003](references/rules.md#pub-003-no-attribution-trailers),
[Public safety](../../../AGENTS.md#public-safety)).

The `--repo` resolution order is argument, `[trackers]`, then `origin`. A tracker is selected by
the repository name and is where that repository's work issues live; its pull requests, and the
field reports their descriptions carry, live on `origin`.

Work issues carry `repo:<name>` for their repository; `ready`, `capacity`, and `queue` filter to
that label by default. Pass `--all-repos` to those commands to include tracker issues for every
repository instead. New worktrees default to the sibling `<checkout>.worktrees`
folder unless `--worktree-root` or `[worktree_roots]` overrides it.

### Mirrors

A machine may mirror a checkout to further Git remotes without declaring that relationship in the
repository. Configure each checkout key as an array of tables under `[mirrors]`; each table names
the locally configured remote, its target branch, whether `sync` fetches and merges that branch,
and whether it is public.

`integrate` pushes `main` to every mirror after `origin`; before each public mirror push it runs
the project check command and refuses that push if the check fails.

```toml
[mirrors]
"<checkout>" = [
  { remote = "mirror", branch = "main", fetch = true, public = true },
]
```

## Adapter sync contract

An adapter is a command that writes to an external system (a tracker, a wiki, a service's API).
Every adapter follows this contract; [`<se>/scripts/adapter_sync.py`](../../../scripts/adapter_sync.py)
is its reusable part, imported from the project's se module.

| Part | Its reusable part | What every adapter does |
|---|---|---|
| One command, dry run by default | — | it reads the external state, computes the plan and the merge, prints a complete change and conflict report, and writes nothing |
| An explicit `--apply` | `add_apply_argument` | performs the writes |
| Preflight on apply | `preflight` | the apply repeats the reads; an object whose external revision changed since the plan was computed is not written, and the report names it |
| One logged write path | `Transport` | every external request goes through one transport, whose verb guard refuses any non-read request outside apply mode, naming its method and path, and whose log (method, path, status, time; never headers or bodies) is the audit. No side scripts, no second client. |
| Secrets | `secret_from_env`, `Transport.recorded` | read from the environment at run time; never printed, logged, committed or stored, and scrubbed from every recorded response |
| Artifacts | `write_artifact` | the dry run's plan and the apply's result are written as machine-readable files (sorted JSON), so reviews and tests compare them |

## Commands and shell

- `work_tickets.py` means `python <se>/scripts/work_tickets.py <command> ... --worktree <checkout>`
  (standard library only). `--help` lists every command.
- A session may start in another checkout than the one it works in: `cd` to its worktree in every
  command, use absolute paths for every read and edit and for .NET file APIs (`[IO.File]::...`
  resolves relative paths against the process directory), and run git as `git -C <worktree>`.
- Use a background process's completion notification, not a polling loop. With no event interface,
  a bounded fallback queries only its process id (`Get-Process -Id <pid>`), never a name pattern
  that might match the waiting shell; record the reason, impact and outcome
  ([Friction and observation](#friction-and-observation)).
- Windows PowerShell 5.1: judge native commands by exit code only; pass every issue, comment and
  pull-request body with `--body-file` (quotes or spaces inside native arguments break the call);
  no inline jq expressions with spaces (use `--json` and `ConvertFrom-Json`).

### Without gh

Where the host offers no `gh`, a role still follows its procedure; this section owns what
changes, and which path each GitHub step takes. SE's `gh` door decides once per command, in this
order:

1. **Signed in**: `gh auth status` passes; every command runs as with `gh` everywhere.
2. **Over REST**: the sign-in fails but `gh api rate_limit` answers (Claude Code's cloud, whose
   proxy signs REST calls and refuses GraphQL). This counts as `gh`: every command runs its `gh`
   path and prints its result in one call, with no plan and no relay step.
   - `<se>/scripts/gh_rest.py` answers the `gh issue`, `gh pr` and `gh label` calls with REST
     calls, and `intake --outside` reads each repository over REST; GraphQL is never called.
3. **Through kern's relay**, where neither answers and kern serves the checkout (below).
4. **A plan or files**, where none of these does: the rest of this section.

A `gh` that is installed but neither signed in nor answered over REST counts as no `gh`.

- **GitHub through the host's tools**: issues, comments and pull requests (their descriptions
  carrying the field reports) are read and written with the host's GitHub tools (in Claude's cloud, its GitHub MCP tools), with the same
  titles, labels, bodies and footers the commands would write.
- **A tool's answer as a file**: where a command takes what the tools read, the session writes
  the tool's JSON answer, unchanged, to a file it names (with its file-writing tool, in its
  scratchpad), and passes that file; a command never takes a summary or a hand-made copy.
  - The tools' answers differ from the REST API's: labels are strings, not objects; an issue
    names its comments only as their count; `list_issues` names no close time and no pull
    request read names its merge commit.
  - The commands that read such files accept both shapes, the tools' and the REST API's; where
    the tools name nothing, the command says what it falls back to, as `retro.py` does.
- **Through kern's relay, no file retyped**: where kern serves the checkout with its GitHub
  component on the relay backend (a cloud session, no token), a command reads GitHub from kern
  instead of from a file the session retypes.
  - Every GitHub tool answer the session receives lands in kern's snapshot (`github/issues/<key>`,
    `github/pulls/<key>`, `github/comments/<key>`), so `intake`, `refresh`, `field-report
    --check`, `deliver` and `integrate` (its pull request, its work issue from the tracker, and
    its landing description) read it from there.
  - Where a snapshot is missing or stale the command names the exact GitHub tool call to run and
    stops; the session runs it (the hook, telling it the waiting calls, points the same way), its
    answer reaches kern through the PostToolUse hook, and the command runs again.
  - `integrate`'s read-back then needs no `--landing-description`: it reads the landing pull
    request from the relay. `SE_KERN=off`, no kern or a token backend keeps the file-based path
    above, the fallback; `<se>/scripts/se_relay.py` owns which path a command takes.
- **One call through kern**: there `integrate`, `refs request`, `refs apply`, `file`, `route`,
  `fleet-check` and `start` run as one call, each GitHub step of their plan asked through kern ([Hand-offs through the relay](../../../docs/settings.md#hand-offs-through-the-relay)).
  - Run the command in the background (in Claude Code, Bash's `run_in_background`), so the
    session can run its steps while it waits; each one prints `GitHub step through kern's relay:
    <tool>`.
  - Run each step with exactly the input the hook tells, one at a time; its answer reaches the
    command through the PostToolUse hook. No file is saved and no `--read-back` follows: the
    command finishes on its own and prints its result.
  - After each step, call `uv run python <se>/scripts/se_relay.py next --root <checkout>` for the
    next one ([Hand-offs through the relay](../../../docs/settings.md#hand-offs-through-the-relay)).
- **Kern in the cloud, always**: in a cloud session, integrators and workers run SE's commands
  with kern, never with `SE_KERN=off`; the fallback works but bypasses kern, which SE requires
  for everything mechanical.
  - A command through kern's relay runs in the background, as the point above says, never in the
    foreground, where it waits for a step the session cannot run until the command ends.
  - A command that still blocks that way is a defect: report it with the command and the step it
    waited for (a worker in its field report, an integrator in its report to SE), and set no
    `SE_KERN=off`.
- **Commands that still run** (they need no GitHub): `init`, `create`, `move`, `status`,
  `review-note`, `probe`, `sync`, `identity`, `suite`, `suite-shard`, `suite-time`, `guard`, `config`,
  `close`, `push`, `verified`, `accept`, `comments-read`, `body-read --body-file`, `release-trailer`,
  `pr-body`, `docs`, `format`, `metrics`, `parity`, `session-title`, `message` and `field-report
  --check`.
  - Where `[tests] ci = false` ([Land without CI](#land-without-ci)), `push` and `verified`
    read the integrator's status through gh alone; without it they accept none, and the
    local verdicts decide.
- **Commands that hand off** their GitHub steps: `integrate`, `refs request` and `refs apply`
  do everything local, print their GitHub steps as a plan of tool names and arguments, and
  check the result through git with `--read-back` ([Landing on main](../../../docs/settings.md#landing-on-main)).
  - `fleet-check` prints its reading plan and takes the lists the GitHub tools read as files
    ([Fleet check](../../../docs/fleet.md#fleet-check)).
  - `paused` prints its search as a plan, and `route` prints it before its own
    ([Pause](#pause)).
  - `queue` syncs the checkout and prints its reads as a plan: the pause search, the
    escalations, the open pull requests to the integration branch (delivered where `field-report
    --check` passes on the description) and the ready work issues; the cloud's capacity is
    unlimited unless `[workers] cloud` limits it, and then the plan also lists the workers running.
  - `turn-start` syncs the checkout and prints the queue's plan and the fleet check's, and says
    that the outside issues are read by hand.
  - `start --issue-body <file>`, the issue as `issue_read` (method `get`) answered it, creates
    the worktree and prints the pause search, the label change (`ready` off, `in-progress` on)
    and the `Started:` comment as its plan; through kern's relay it runs them as one call.
  - Where a [worker limit](../../../docs/settings.md#workers) holds, it refuses once that many run. It
    reads them through kern's relay, else from `--running <file>`, their `list_issues` answer.
  - It refuses, as `claim` does, while more delivered pull requests wait than `[workers]
    queue_limit`. It reads the open pull requests through kern's relay, else from `--delivered
    <file>`, their `list_pull_requests` answer, and refuses until it has them.
  - It refuses while a blocker holds the issue: a link its answer counts, or an issue its
    Blocked by names. It reads those through kern's relay, else from `--blockers <file>`, their
    `issue_read` (method `get`) answers saved as one JSON list, and refuses until it knows them.
  - `file`, `backlog file` and `route` print their [dedupe](#issues) plan: the search, the
    conditions and the filing step. `route` takes the issue as the tools read it, `--issue-title
    <title> --issue-body <file>`.
  - `file --blocked-by` and `block` need gh; there the body's Blocked by alone holds the issue.
    `block` is done by hand: add the blocker's line to the issue's Blocked by with the GitHub
    tools (`issue_write`, method `update`).
  - A held issue's text is fixed on the issue; `unhold --issue-body <file>`, the issue as
    `issue_read` answered it, checks it against its template and prints the label change as its plan.
  - `stamp --issue-body <file>` checks an issue filed without a template marker the same way and
    prints the edit that adds the marker as its plan
    ([docs/templates.md](../../../docs/templates.md#stamp-an-issue-filed-without-a-marker)).
  - The session runs each plan's steps in order with its GitHub tools, then the plan's `Then:`
    line.
- **Every other command** fails, naming itself, the missing `gh` and this section.

Every other step is done by hand, as that command's `--help` and its role's procedure document it,
for example:

| Step | By hand |
|---|---|
| `intake` | `intake --issue-body <file> --comments-file <file>`, the issue (`issue_read`, method `get`) and its comments (method `get_comments`) as the tools answered them; it writes the tickets, the snapshot and both read records as `intake --issue` does. Where kern's relay serves the checkout, `intake --issue <n>` reads both from the relay instead (no file). |
| `refresh` | read the issue and its comments; apply what changed to the tickets; record the comments read with `comments-read --count <n> --newest <id>` and the body read with `body-read --body-file <file>`, from what the GitHub tools read. Where kern's relay serves the checkout, `refresh` reads the issue and its comments from the relay instead. |
| `intake --outside` | read each `[outside]` repository's open issues and their comments, and keep those [Outside issues](#outside-issues) leaves. |
| `deliver` | `sync`; `push`; open the pull request to the integration branch, titled like the work issue, with the description `pr-body --issue-body <file> --issue-url <url> --field-report .se/work/field-report.md` prints; for an authorized issue-free fix, use the report's explicit `Work issue: none, authorized fix` declaration and omit issue arguments; send the notification. No issue is filed. |
| `start` | start the worker session with the host's session tool, on an outcome branch named like the work issue and based on the integration branch, titled by `session-title` (the `title=` of `start`'s `Launch worker:` line) and tagged `SE` ([Visible sessions](#visible-sessions)). |
| `integrate`, `refs request` and `refs apply` | [Land](#land). |

- `intake`: the first move out of `todo/` after it reads the issue again: `move --issue-body
  <file>`, the issue as the tools answer it then. An `updated_at` later than intake's with a
  changed body refuses the move until `intake` has read the new answer; with the body unchanged it
  passes, naming the update. A body edited after the session started is caught before any work.
- `deliver`:
  - Once the pull request is open or updated, `stop-check --pull <number> --pr-description
    <file>` (its description as the GitHub tools read it) records it for the Stop hook
    ([docs/fleet.md "Stop hook"](../../../docs/fleet.md#stop-hook)), which judges without gh by that record.
  - The field report comes from `field-report.md`, which `field-report --draft
    .se/work/field-report.md --worktree <worktree> --issue-body <file>` writes from the issue as
    the tools answered it (or from `intake`'s snapshot without `--issue-body`); an authorized
    issue-free fix uses `--authorized-fix` instead; it refuses
    without `--worktree`.
  - It passes `field-report --check .se/work/field-report.md --worktree <worktree> --issue-body
    <file> --comment-count <n> --newest-comment <id>` (the work issue's body, or the issue as
    the tools answered it, saved to `<file>`, its comments as the GitHub tools read them now).
  - That check runs after `sync` and before `push`: it fills the report's Branch tip from the
    branch.
  - Its warning on platform code (the guidance note
    [`platform-code-legs`](../../../guidance/pull-request/field-report/platform-code-legs.md))
    reads the work pull request's check runs from kern's relay, for the pull request `stop-check
    --pull` recorded, or from `--check-runs <file>`, the answer of `pull_request_read`
    `get_check_runs`.
  - A commit after delivery changes the tip: run the check again and update the pull request's
    description in place.
  - A refused report is fixed and checked again, never delivered.

- **Never `add_repo`**: the host's tool that attaches a repository stops the session at an
  approval prompt no one answers; a role works with the repositories its session started with.
- **Commit trailers**: the project's [`commit_trailer`](#what-the-project-provides) wins over a
  host's attribution reminder; with none set, commits carry no trailer.
- **Other process files**: where a host loads other instructions (an old plugin, another
  branch's `CLAUDE.md`), the role files and the project's `AGENTS.md` on the integration branch
  are the rules.
- **Retries after a server error**: after a 5xx from GitHub, read before retrying any write, not
  only a create (the object may exist); where closing with a state reason fails, close without
  one (GitHub's default reason is completed).
- **Delivery fallback**: where the pull request cannot be opened with the report as its
  description after those retries, open it with the closing line alone, then write the full
  description (`pr-body`'s output) by editing the pull request; the delivery notice names the pull
  request.
- **The session prompt carries only** the agent, the work issue, the repository, the branch (the
  session's outcome branch, which replaces the worktree) and the integrator session to notify, an
  explicit authorized-fix request standing in for the work issue; everything else is in the role
  files, this skill and the project's `AGENTS.md`.
  - It is the template `templates/worker-prompt.md` filled with `place` `branch`, as
    `work_tickets.py message write worker-prompt --fields-json '<fields>'` prints it, and the
    session starts with that repository as its `source_url`.

#### Land

The hand-off steps that land a pull request, by hand:

- `integrate`: the hand-off, the cloud path of [Landing on main](../../../docs/settings.md#landing-on-main).
  - Save the pull request's description and its work issue's body to files, then run
    `integrate <pull request> --pr-description <file> --issue-body <file> --branch <its head
    branch>`. Where kern's relay serves the checkout, run `integrate <pull request>` alone: it
    reads the pull request and its work issue from the relay, no file.
  - It checks the report, merges on `land/<branch>`, runs the complete suite, the checks and
    the public check, releases, pushes `land/<branch>` and prints the landing plan.
  - Its refusals (late commits, a failed check) are those with `gh`; `--include-late <reason>`
    states why late commits are included.
  - Run the plan's steps; anything but a passed `check` merges nothing.
  - A landing pull request is never merged on GitHub outside its plan's own step: a squash landing
    merges through the plan's `merge_pull_request`; with fast-forward landing the plan ends at the
    check, and `--read-back` pushes main to the landing commit, which marks it merged. GitHub's
    merge would write GitHub's identities into main's history.
  - A fix commit pushed onto `land/<branch>` after this (a lock move) is recorded with
    `integrate --record-fix <branch>`: it refuses one that is not the project identity's or
    whose message holds an e-mail address, tests the new head and prints the plan at it. An
    unrecorded one is refused at the read-back.
  - Then `integrate --read-back <branch> --landing-pull <number> --check-run <url>
    --landing-description <file>`, the landing pull request's description saved once the plan's
    last step passed; through the relay, run it without `--landing-description` and it reads that
    description from the relay too. Where the relay holds no snapshot of it, the refusal names the
    GitHub tool call that takes one.
  - It refuses a description without the plan's `Metrics:` line, reads the landing back through
    git, fast-forwards the checkout, cleans up and prints the close-out plan; run its steps. It starts no session: start what is unblocked as `start`
    above says.
- `refs request` and `refs apply`: the same hand-off. `refs apply` takes the issue's comments
  as the GitHub tools read them, saved as a JSON list, with `--comments-file <file>`.

## Host procedure under Copilot

Under GitHub Copilot (VS Code's Copilot harness, the Copilot CLI), every role follows its procedure
as above; this section owns what changes. It branches on the tools the session has, never on the
host's name or its layout. Out of scope: the Copilot cloud agent, and VS Code's Claude and Local
harnesses.

- **SE's commands through the `se` tools, where present**: the MCP door
  ([docs/start.md "The MCP door"](../../../docs/start.md#the-mcp-door)) offers SE's read-only commands as the
  tools `se/status`, `se/greeting`, `se/tickets`, `se/integration` and `se/overhaul`, each taking
  `command`, `args` and `page`.
  - Where a tool answers `starting`, prefer its readiness event; with none, retry that command
    with a deadline and bounded attempts, reporting this fallback as tooling friction.
    Where it answers
    `not-installed` or `failed`, or the session has no `se` tools, run the same command as its
    script, `uv run python <se>/scripts/<name>.py`.
  - A command no tool offers, every one that writes among them, always runs as its script.
- **Without kern**: where `gh` is signed in and no core runs, every step still works, through the
  scripts and `gh`, as SE's own commands do without kern; the greeting then says
  `SE runs without kern`, and so does SE in its first message.
- **Every session costs the person**: each one is model calls they pay for, a worker's whole run
  among them (SE's `docs/copilot.md`, "What a session costs").
  So a role under Copilot starts no session by itself: it prints the line that starts it (the
  session tool's call, or the CLI line below), says what it is for, and ends the turn; the person
  runs it if they choose.
  - The greeting's `Copilot guards:` line names the setting: only where it reads
    `[copilot] start_sessions = true` does the role start sessions itself, as the next two points say.
  - Where the greeting names no guards (no greeting, or an older SE), the guard is on.
- **Starting a session, where the host has a session tool** (`create_session`): use it, as the
  catch-up skill says, titled by `session-title` and tagged `SE`
  ([Visible sessions](#visible-sessions)), and `send_message` for the one message a role sends.
- **Where it has none**, the worker starts with the Copilot CLI, detached and logged, in its
  worktree, its prompt the one [Without gh](#without-gh) names:

  ```sh
  nohup copilot -C <worktree> --agent worker --trust-folder --no-ask-user --allow-tool=<list> \
    -n <title> -p '<prompt>' > <worktree>/.se/worker.log 2>&1 &
  ```

  - Windows: `Start-Process copilot -ArgumentList '-C','<worktree>','--agent','worker',
    '--trust-folder','--no-ask-user','--allow-tool=<list>','-n','<title>','-p','<prompt>'
    -RedirectStandardOutput <worktree>\.se\worker.log -WindowStyle Hidden`.
  - `<title>` is the worker's title, `session-title worker <project> <branch> --number <issue>`, the `title=` of
    `start`'s `Launch worker:` line.
  - `<list>` holds the worker's tools: its shell, its file edits and the `se` server.
  - `--trust-folder`: project MCP servers and hooks load only in a trusted folder.
  - Where the session cannot run it, give the person that one line to run, and end the turn.
  - `--max-ai-credits <n>` (at least 30) caps that session's spend; the person may add it.
- **No message tool**: read the queue at each turn (`work_tickets.py queue`), which lists the
  delivered pull requests a message would have announced; a role that would send one sends none.
- **Ask tool** (`ask_user`): SE never uses it, on any host: a decision goes to the person as a deck,
  any other open point as the turn's last lines, as the catch-up skill ends every turn; workers and
  integrators never ask.
