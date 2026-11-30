---
name: work-roles-and-flow
description: 'The work model: Roles and flow.'
---

## Roles and flow

One work issue in, one issue out; an explicitly authorized fix may instead use the issue-free
delivery path below. The same rules apply to local sessions and cloud agents.

- **Work issue (in)**: one GitHub issue per package from `work.md`, carrying only the task. Title
  = branch name, a name as [Issues](02-issues.md) says, labelled as it says. Everything that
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
    change in flight ([Check before rereading](02-issues.md)), or through the explicit authorization for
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
  - It never closes a run, a retro or an overhaul issue (`issue_kinds.kind_of`), even one it
    lands the doc of: the run's own steps close it, `retro.py file` putting its report in and its
    last `outcome` closing it.
  - The report's one template is the pull request template,
    [`.github/pull_request_template.md`](../../.github/pull_request_template.md). The report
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
    [Friction and observation](05-friction-and-observation.md).
  - Each "Tickets for other repositories" entry is one reusable capability and lists every source
    file it replaces.
- **Integrator**: a subtype of worker and the only writer of the integration branch.
- **SE**, the SE agent: the only session the human talks to. SE never writes an integration
  branch: its own very small changes land through an integrator, as its
  [Boundaries](../../src/agents/se.md#boundaries) say. It may file work issues for and dispatch into
  any repository by starting or messaging that repository's integrator.
  - Each repository has exactly one integrator, the only writer of its integration branch. The
    integrator starts that repository's workers.
  - Workers stay in their box; a worker records cross-repository needs in its field report.
- **Only SE talks to the human.** Workers and integrators never ask the human anything
  and never wait for an answer, an approval or a decision: they decide what they may decide,
  escalate the rest, and continue with other work or end their turn. A step only the person may
  approve is prepared below and run by SE ([Steps only the person approves](03-escalation-ladder.md#steps-only-the-person-approves)).
- **Escalation**: what a role may not decide climbs the [escalation ladder](03-escalation-ladder.md).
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
  `gh`, see [Without gh](without-gh/01-without-gh.md). Branches and the integration branch are pushed.
- **Releases follow the work**: a release is SE's call to the integrator, the message `release`,
  made whenever landed work is needed in a released version; it is never a question to the
  person ([dec-011](../rules/dec/dec-011.md)).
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
    ([wrk-007](../rules/wrk/wrk-007.md)).
- Retros and overhauls fall due by what comes back, never by what is opened, and are filed before
  any new issue: `work_tickets.py file` files a due one first.

  An unblessed running retro or overhaul refuses filing; the older report-state path allows only
  its findings. A blessed run never holds filing back, an overhaul's report being its blessing
  and its last outcome closing it, and its findings stay fileable ([docs/fleet.md "Retro due"](../../docs/fleet.md#retro-due));
  running work goes on.

  Each runs in a session of SE's [retro agent](../../src/agents/retro.md), which
  [dec-012](../rules/dec/dec-012.md) counts as SE
  (["Retro due"](../../docs/fleet.md#retro-due)).
