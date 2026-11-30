---
name: work-issues
description: 'The work model: Issues.'
---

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
  ([wrk-007](../rules/wrk/wrk-007.md)).

- **Sizes**: tiny, small or medium. A topic bigger than medium becomes several issues, worked in
  order.
- **Kinds**: a work issue ([Roles and flow](01-roles-and-flow.md)), work from outside
  ([Outside issues](other-repositories/01-outside-issues.md)) and a backlog issue (below). A field report is no issue: it
  is the description of the work's pull request.
- **Decisions are never issues**: they go to the person as a deck, as the
  [escalation ladder](03-escalation-ladder.md) says.
- **Labels**: SE labels work itself; the person never labels anything. SE files a work issue with
  `work_tickets.py file`, and routes a checked outside issue with `work_tickets.py route`; both
  apply `work`, `ready` and `repo:<name>` in the same step, creating the labels a repository lacks.
  - `ready` is the GitHub record that SE checked the issue and it may be worked; `ready` and
    `start` take only `work` + `ready`, never a `backlogged`, `field-report` or `in-progress`
    issue.
  - `in-progress` is the claim's flag; its heartbeat is one beat line in the issue's body, which
    the worker's hook renews, so `ready` names a claim live or stale from the issue alone
    ([docs/settings.md "Workers"](../../docs/settings.md#workers)).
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
  - [Without gh](without-gh/01-without-gh.md) the same steps, the search and its conditions, are its plan.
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
    ([Unblock others first](scheduling/04-unblock-others-first.md)).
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
