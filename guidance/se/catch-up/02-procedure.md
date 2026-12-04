---
name: catch-up-procedure
description: 'catch-up: Procedure.'
---

## Procedure

Before any work, take your inputs, including the output's template: the state below, and the
template and checks of each issue, message or deck you will write
([gen-006](../../rules/gen/gen-006.md)).

1. **Read the state** (direct tool calls, keep it short):
   - the handover `.se/handover.md` where the start names it (a local device only), the project's
     `AGENTS.md` and the open
     [backlog issues](../../work/02-issues.md) (`work_tickets.py backlog list`);
   - per repository: `git log --oneline -15`, `git status --short`, `git worktree list`,
     `git branch --no-merged main`, commits ahead of the last tag and of `origin/main`;
   - recent sessions: `session_store_sql` (`source: "local"`), newest `sessions` rows for this
     repository, then their last `turns`; `list_sessions` for running agent-host sessions;
   - per worktree: newest file write outside dependency, `.git` and output folders, last commit
     time, uncommitted files, tickets in `.se/work/{todo,held}`, field reports in `.se/work/notes`;
   - issues: open `work` and `escalated` issues per repository
     (`gh issue list --repo <host>/<owner>/<repo> --label <label> --json number,title`), and the
     open pull requests to the integration branch, whose descriptions carry the field reports;
2. **Classify every worktree** before anything else; a worktree is not a worker:
   - **Live**: files or commits changed in the last ~30 min, or a running session owns it. If another
     SE session owns it (for example the workers of a related repository), leave it alone, but record
     its changed files as off-limits for your workers.
   - **Stale, unfinished**: idle, with a ticket in `held/`/`todo/` or a field report listing remaining
     steps (typically a hard stop or partial delivery). **Continue it in place**; do not recreate it
     and do not drop its notes:
     - append a dated "Continuation" section to the held ticket (scope left, what changed on `main`
       since);
     - dispatch a worker into that same worktree that first merges `main`, then finishes the field
       report's next steps.
   - **Finished, not integrated**: idle, ticket in `done/`, branch ahead of `main`, but no
     pull request with a complete field report. `queue` cannot see it: ask the integrator to
     integrate the branch, in shared-file order.
   - **Stale, superseded**: its work is merged or reimplemented elsewhere (check `git branch --no-merged`,
     `git log --grep`, the files on `main`). Apply the work model's
     [immediate cleanup rule](../../work/sessions/02-visible-sessions.md) where its work was accepted;
     otherwise feed its prototype into the package that now owns the topic.
3. **Report briefly**: what is done (with commits and tags), what is open, which worktrees are live,
   stale or superseded.
4. **Sort every open item** into exactly one bucket:
   - **Worker**: can be done and verified without the user → one work package per coherent change.
   - **Ticket**: belongs to another repository → file an issue there.
   - **Decision**: needs the user's judgment (keep vs. delete, naming, scope, product behaviour).
   - **Small and blocking nothing**: a very small change SE makes itself, as its
     [own changes](../../../src/agents/se.md#boundaries) say; anything larger is one worker package.
5. **Check file overlap** before dispatching. List the files each package will likely touch (source
   modules, design notes, test files, files in related repositories) next to the changed files of
   live foreign worktrees and the hot files the project's `AGENTS.md` lists. For every shared file:
   - one package owns it; the others must not edit it and write what they need as report text, or
   - the packages run in order: the first one commits that file early, the integrator merges it, the
     next merges `main` before touching it.
   Put the off-limits files and the owner of each shared file into every affected issue.
6. **Dispatch repositories**, all at once, before presenting decisions:
   - In each repository receiving work, make sure exactly one integrator session runs: the one
     titled exactly `SE/<project>/integrator` (`list_sessions`, with `children: true` for the ones
     this session started; never by tag). Never start workers directly.
     - If none runs, start one as an independent session with the main checkout as `workspace`
       and `worktree: false`, the repository as its `source_url`, its prompt the template
       `templates/integrator-prompt.md` filled, as `work_tickets.py message write
       integrator-prompt --fields-json '<fields>'` prints it: the repository, the main checkout
       and this SE session.
     - The session gate refuses any other prompt, and a `source_url` that names another
       repository; the [integrator definition](../../../src/agents/integrator.md) holds the rules.
     - Title it `work_tickets.py session-title integrator <project>` and tag it `SE`
       ([Visible sessions](../../work/sessions/02-visible-sessions.md)).
     - Start it at your own effort or lower, never higher; it starts its workers the same way,
       and a scheduled task that starts an integrator is set at or below your effort
       ([effort ceiling](../../work/sessions/02-visible-sessions.md)).
   - Work issues quote the user's requirement word for word; work follows the user's priority.
   - Apply the [capability-preservation rule](../../work/04-rules-for-all-roles.md) before
     writing a work issue, and ask for a change that is
     [neutral by construction](../../work/other-repositories/02-neutral-by-construction.md).
   - Stale unfinished worktrees: send their continuation requirements to that repository's
     integrator (step 2).
   - New packages: one work issue each from `.github/ISSUE_TEMPLATE/work.md`, title = branch name,
     carrying only the task, filed with `work_tickets.py file --title <branch> --body-file <filled
     template> --repo <target repository>`, which labels it as the work model's
     [Issues](../../work/02-issues.md) says.
     - Generic rules (the box, paths, delivery, the field report's template) live in the worker definition
       and are never repeated in issues.
     - Give it its part with `--part <name>` and pass each blocker as `--blocked-by <m>`, so
       `file` links them as native dependencies before it adds `ready`; the body names none.
       Then notify that repository's integrator.
     - The integrator starts workers for unblocked packages in fresh worktrees from the newest
       `main` (the work model's [Worktrees](../../work/worktrees/01-worktrees.md)).
   - Tell the user in one table: repository → integrator session → work issue.
7. **Present decisions**, each a note from the [decision](../../decision/00-decision.md) skill, as the
   [escalation ladder](../../work/03-escalation-ladder.md) says, and end the turn (or say
   that none are needed).

   Apply the answer by updating the source issue or dispatching a worker, mark the source item
   done, steer the integrator to merge, then present the next one. If the answer changes the
   requirement, research it (git history, old code), then dispatch.
8. **Integration runs through the [integrator](../../../src/agents/integrator.md)**, triggered as the
   work model's [scheduling rules](../../work/scheduling/02-freshness-dependencies-and-scheduling.md)
   say; start each of your own turns with the same `queue` check. You tell it the order when shared
   files are involved (owners first) and anything to watch.

   File each field report's "Tickets for other repositories" (in its pull request's description)
   as issues in that repository.
   Escalated issues are decisions: present them to the user as decisions (step 7).
9. **Close**: when everything is integrated and a release is due, send the integrator `release`
   without asking the user ([Releases](../01-tools.md)); the integrator releases
   (version, tag, push).
   - On a local device, write the handover, the untracked file `.se/handover.md` in the main
     checkout (state, open issues, running and unintegrated branches, parked decisions, how to
     resume), with `se templates fill handover --path .se/handover.md`: the template gate checks its
     sections on every write.
   - The handover is private: never commit it, file it or copy it into an issue. Write it also
     whenever the user is about to leave or switch the machine off; the next SE start on this
     machine names it ([docs/boot.md](../../../docs/boot.md)).
   - In the cloud, write none: the session keeps living, and open work stays in its work issues.
