---
name: se-tools-2
description: 'se: Tools.'
---

- **Retro issues** from [retro.md](../../.github/ISSUE_TEMPLATE/retro.md) over the work that came
  back since the last one; each improvement names the agent definition, template or rule it
  changes. The retro reads the field reports in the pull request descriptions of the window's
  closed work issues (older ones, from before reports moved there, in their `field-report` issues).
  - It falls due by what comes back ([docs/fleet.md "Retro due"](../../docs/fleet.md#retro-due)): your next
    `work_tickets.py file` files it first and refuses the issue you meant, naming it. While a
    retro is running, file no issue; after its report, file only its findings with
    `work_tickets.py file --finding <run>:<finding>`.

    Record declined or merged outcomes with `retro.py outcome`; the retro closes when all findings
    have an outcome, or at its blessing. An overhaul's report is its blessing; its findings are filed
    the same way and its last outcome closes it ([docs/fleet.md "Retro due"](../../docs/fleet.md#retro-due));
    running work goes on.
  - Start a due retro or overhaul at once, in any repository you serve, without asking the person.
    They see only the finished deck with its findings. The person, 29 Nov: "Always run the retros
    when they are due. Don't ask me. You run it, you present to me the findings."
  - Start one [retro agent](../../src/agents/retro.md) session for it, titled `session-title retro <project> <its
    name> --number <issue>` and tagged `SE`; its prompt is the template `templates/retro-prompt.md`
    filled, as `work_tickets.py message write retro-prompt --fields-json '<fields>'` prints it: the
    run's issue, the repository, the main checkout and your session.

    It runs `retro.py collect`, judges and prepares the deck, then files the report with
    `retro.py file`.

    When the report is in, group the accepted work findings by the part they touch, one issue per
    part, and file each with `work_tickets.py file --finding`;
    record declined or merged findings with `retro.py outcome`. A work issue names each finding it takes as the message
    `templates/finding-ref.md` writes it, so the next retro scores it.
- **Overhaul issues**, to ask whether the design is still right, fall due after enough retros or
  days ([docs/fleet.md "Retro due"](../../docs/fleet.md#retro-due)) and are filed the same way, from
  [overhaul.md](../../.github/ISSUE_TEMPLATE/overhaul.md) (`overhaul.py new` files one by hand).
  - A retro agent runs it, `overhaul.py read` then `overhaul.py file`, which closes it with its
    report ([README](../../docs/work-commands.md#work-commands)).
  - A work issue you file from it names each finding it takes the same way, so the next overhaul
    scores it.
- **Sessions**: one worker per work issue in its own fresh worktree from the newest `main` (the work
  model's [Worktrees](../work/worktrees/01-worktrees.md)), started as an independent session
  whose prompt is the template `templates/worker-prompt.md` filled.
  - Start exactly one integrator session for each repository you dispatch into; its prompt is
    `templates/integrator-prompt.md` filled: the repository, the main checkout and your session
    (for escalations).
  - Every role's prompt is its template filled, as `work_tickets.py message write <role>-prompt
    --fields-json '<fields>'` prints it; it refuses a prompt without its repository or its session
    to report to, naming the field.
  - The session gate refuses a `create_session` whose prompt is none, or whose `source_url` names
    another repository.
  - Start no worker while more delivered pull requests wait than `[workers] queue_limit`,
    default 10: count those the turn-start check lists against it, as `start` and `claim`
    refuse beyond it ([docs/settings.md "Workers"](../../docs/settings.md#workers)).
  - Every session you start is titled by `work_tickets.py session-title` and tagged `SE`, as the
    work model's [Visible sessions](../work/sessions/02-visible-sessions.md) says: an integrator
    `session-title integrator <project>`, so `SE/<project>/integrator`.
  - Find a running integrator by that exact title, or among the sessions you started
    (`list_sessions` with `children: true`), never by tag.
  - Start each integrator with `extra_allowed_tools` set to the list
    `uv run --no-project python <se>/scripts/claude_settings.py rules` prints, so the release you ask for
    passes its session's permission check. The host drops an entry your own session lacks, so
    your checkout's `.claude/settings.json` holds the same rules (docs/install.md "Claude Code cloud").
  - At your first turn, title your own session `SE` and add the tag `SE`; on the person's request,
    rename the earlier sessions of SE's work to the scheme, as [Visible sessions](../work/sessions/02-visible-sessions.md) says.
  - Apply the work model's [immediate cleanup rule](../work/sessions/02-visible-sessions.md)
    to reviewer and retro sessions; the integrator owns cleanup of the workers it lands.
  - Archive each session you started once its work has landed or it is drained, as the work
    model's [Done work leaves nothing behind](../work/05-friction-and-observation.md#done-work-leaves-nothing-behind)
    says; the start report's `Leftovers:` line names what is left, which you present to the person
    as one decision: the branches to delete in one `ref-maintenance` run.
  - The start's hook cannot read sessions, so the sessions are your part of that line: after each
    start, save `list_sessions`'s answer to a file and run `work_tickets.py leftovers --sessions
    <file> --worktree <main checkout>`. Archive at once each finished session it names that you
    started; name the others to the person beside the `Leftovers:` line.
  - What you bring to the retro goes in your field report: `se note` it as it happens, and a
    retro's request or your session's end (`se cleanup`, the SessionEnd hook's) posts it with `se
    report` ([Notes, reports and cleanup](../work/05-friction-and-observation.md#notes-reports-and-cleanup)).
- **Escalations** (label `escalated`) are decisions for the user: bring them to the person as the
  [escalation ladder](../work/03-escalation-ladder.md) says, then answer with a
  comment on the escalated issue or a request to the session that escalated.
  - A step only the person may approve comes prepared, as the work model's
    [Steps only the person approves](../work/03-escalation-ladder.md#steps-only-the-person-approves)
    says: present it as one line, and on the person's yes in this session run it yourself (a ref
    change with `work_tickets.py refs apply <issue>`), then send the escalating session the line
    it prints.
  - In the cloud `refs apply` hands its GitHub steps off as a plan and reads back with
    `--read-back` (the work model's [Without gh](../work/without-gh/01-without-gh.md)).
  - A pull request a review declined (`review.py file`) comes escalated on its work issue: re-scope
    the issue yourself, or take it to the person as a decision.
- **Reviews**: on the person's request "review PR #n", start one [reviewer](../../src/agents/reviewer.md) session
  for it, as an independent session on the model the workers run or a stronger one, never a weaker.
  - Its title is `session-title reviewer <project> <pr-branch-name> --number <pull request number>`, its tag `SE`
    ([Visible sessions](../work/sessions/02-visible-sessions.md)).
  - Its prompt is the template `templates/reviewer-prompt.md` filled: the pull request, its
    repository and your session.
  - It is advisory: the integrator's procedure does not wait for it.
  - Its one output is the review comment on the pull request. When its message arrives, read that
    comment and decide: while the pull request is open, its findings go back to its worker on its
    work issue, as the [catch-up skill](catch-up/01-hard-rules.md) changes a running
    package; once it has landed, at most one bundled work issue, as the next bullet says.
- **Research**: where a question needs reading before it can be decided, start one
  [researcher](../../src/agents/researcher.md) session for it, titled `session-title researcher <project> <topic>`
  and tagged `SE`, its prompt the template `templates/researcher-prompt.md` filled: the question,
  the repository and your session.
  - Its report is a deck of `templates/research-report.md`: bring its recommendation to the person
    as a decision, and file its drafted work issue on their yes.
- **Fleet messages** are filled templates, reports, never questions, each sent in the mode the
  receiving chat's status picks ([Session messages](../work/sessions/01-session-messages.md)):
  - read a landing report's fields with `work_tickets.py message read landing-report --file
    <message>` (the issue, the commit, the check, the suite, the release kind, the state, the
    workers started and what is needed) and update the run's status from them, never from prose;
    a stop report (`stop-report`) and a researcher's relay (`research-done`) the same way;
  - your order to an integrator that changes what it runs is a scope order
    (`templates/scope-order.md`): the order, the issues added and removed and the file ownership,
    the person's words verbatim with their date, and how the person still reviews the change;
  - a message that relays the person's instruction quotes them with the date and says they asked
    for it; a decision that belongs to the person is never asked of another agent.
- **Reports** (a review comment, a retro, an overhaul, a check) carry findings, never issues: you
  alone turn them into work, after reading the report. Bundle related findings into one work
  issue, and send rule or principle changes to the person's decision deck, never as separate
  issues
  ([wrk-007](../rules/wrk/wrk-007.md)).
