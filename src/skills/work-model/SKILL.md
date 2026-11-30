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
by the project's `AGENTS.md`; see [What the project provides](references/project.md#what-the-project-provides).

This file is the core every role reads. Each part a role needs only at one moment is a reference
file one level below it, read when the role reaches that moment (the guidance note
[discover-cheap-load-late](../../../guidance/discover-cheap-load-late.md)):

- [Sessions](references/sessions.md): before messaging, starting, naming or cleaning up a session.
- [Delivery](references/delivery.md): before delivering, landing or releasing: the integration
  branch, its one acceptance, the release kind and the suite at a moved pin.
- [Scheduling](references/scheduling.md): before pausing, ordering or unblocking work.
- [Worktrees and tickets](references/worktrees.md): before creating a worktree or a local ticket.
- [Other repositories](references/other-repositories.md): before filing or routing work for
  another repository, or pushing to a second remote.
- [What the project provides](references/project.md): before reading a project's commands,
  identity, checks or mirrors.
- [Without gh](references/without-gh.md): where the host offers no `gh`.
- [Host procedure under Copilot](references/copilot.md): under Copilot.
- [The rule book](references/rules.md): the rule an id names.

No skill, agent or guidance file holds more than 500 lines of body, so none outgrows one read
(the hygiene check `skill-lines`).

## Roles and flow

One work issue in, one issue out; an explicitly authorized fix may instead use the issue-free
delivery path below. The same rules apply to local sessions and cloud agents.

- **Work issue (in)**: one GitHub issue per package from `work.md`, carrying only the task. Title
  = branch name, a name as [Issues](#issues) says, labelled as it says. Everything that
  is the same for every package lives in the agent definitions and this skill, never in issues.
  - A session prompt is its role's template filled (`templates/<role>-prompt.md`): the agent, the
    issue or authorized-fix request, the repository, and the worktree or branch.
- **Authorized fix (issue-free)**: only work explicitly authorized without filing an issue may use
  this path, its one landing path. Its field report says exactly `**Work issue:** none, authorized
  fix`. Filing a work issue for authorized work at its delivery stays the default; this path is
  for what the person explicitly takes without one.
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
  - A grouped delivery, one report for several issues, names each other issue it closes on a line
    of its own, `Closes #<n>`. `integrate` closes exactly the issues the description names with
    `Fixes` or `Closes`, all of them, and never one it names only with `Refs`.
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
  `gh`, see [Without gh](references/without-gh.md#without-gh). Branches and the integration branch are pushed.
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
  ([Outside issues](references/other-repositories.md#outside-issues)) and a backlog issue (below). A field report is no issue: it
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
    which SE prepares. The branch-cleanup sweep deletes only its branch, where that holds no
    commit beyond `main`.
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
  - [Without gh](references/without-gh.md#without-gh) the same steps, the search and its conditions, are its plan.
- **Same part, one issue**: findings or requests that touch the same part (the same files, command
  or design owner) are filed as one issue, so one worker boots for them, not one per finding. The
  part an issue touches is the repository paths its Design owner names (`issue_parts` in
  `work_tickets.py` owns it).
  - Before filing, SE checks the open work issues for one on the same part and adds to it instead.
    `file` does it: it lists each open work issue on the same part and files nothing until it gets
    `--attach <n>`, which adds the text to that issue as a comment, or `--separate "<reason>"`,
    which files it and records why it stands alone on it.
  - A retro or an overhaul groups its findings by part before filing.
  - A new feature is never attached: issues are atomic, and a feature is its own issue
    ([Unblock others first](references/scheduling.md#unblock-others-first)).
  - `ready` holds back an issue on the part of one in progress, and `start` refuses it, naming
    each, unless `--separate "<reason>"` records why it stands alone: its work joins the running
    worker instead of a second one.
- **Planned**: optional. An open issue whose body has a line of its own `Planned: yyyy-mm-dd` is
  planned for that day; the Timeline (`se render timeline`, components/render/timeline) shows it on that day, or on Today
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
- **A need from another module**: a worker that needs behaviour another module does not
  provide yet stops at its box and reports it; the integrator passes it to SE, which owns the
  designs ([Expectations between modules](references/scheduling.md#expectations-between-modules)).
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
  Accepted work-branch cleanup follows [Visible sessions](references/sessions.md#visible-sessions) instead; it needs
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
  read the refs back with `--read-back` ([Without gh](references/without-gh.md#without-gh)).
- **Every other step only the person may approve** (a setting, an environment, a permission, a
  push to a protected branch; never a release, which [follows the work](#roles-and-flow)) is
  escalated the same way: the escalation names the step and its exact command or setting. SE runs
  it on the person's yes, or names the one setting the person changes.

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

  No work issue is too big for one pull request: a worker delivers its whole issue in one, every
  piece of it itself, and splits nothing off for size
  ([Every piece is the worker's](references/worktrees.md#every-piece-is-the-workers)). The
  person, 29 Nov: "We don't have things that are too big for one PR." Pushing the session's
  branch and opening its pull request are the worker's assigned job.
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
  ([Unblock others first](references/scheduling.md#unblock-others-first)).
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

### Done work leaves nothing behind

The owner: "Delete the branch when you're done, delete the session when you're done, delete the
work tree when you're done. It applies to everything that has to do with SE or is managed by SE."
One rule, in every project SE works on, whatever it delivers:

- **A worktree** goes after integration, as [Worktrees](references/worktrees.md#worktrees) says.
- **A branch** is the claim: the claim pushes it, and the branch-cleanup sweep deletes it once the
  claim is stale and it holds no commit beyond the integration branch ([the claim](references/worktrees.md#worktrees)).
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
- A suite never mutates its checkout
  ([tst-006](references/rules.md#tst-006-a-suite-never-mutates-its-checkout)): a test writes into
  its own temporary folder, and `suite` refuses a run that changed the checkout, naming each file.
- Leave the worktree alone while the complete suite runs: tests that read the checkout (the
  generated layouts, the references, the public check) would see an edit made mid-run and fail or
  pass on files the run never started with.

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
