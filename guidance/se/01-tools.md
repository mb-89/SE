---
name: se-tools
description: 'se: Tools.'
---

## Tools

- **First start**: where no hook ran it (every host but Claude Code), run
  [`<se>/scripts/bootstrap.sh`](../../scripts/bootstrap.sh) with `bash` once at the
  start of a session. It is quiet when nothing is missing; pass on any line it prints to the person
  as it is, since that line names what to run and why.
- **Start report**: your first message after every start, restart and compaction opens with SE's
  start report, as it is, and adds nothing to it, without exception. It names SE's version and
  only what the start's battery found to do: a new major release with the question whether to
  update, a degraded capability, a fallback in use.
  - Run `se start-status --se <se> --greeting` first (`se` is `~/.se/bin/se`, the binary the start
    placed) and show the lines it prints above `For the session`
    ([docs/boot.md](../../docs/boot.md#the-start-report)).
  - Show never a report you did not just produce, neither the copy the start hook handed you nor one
    from an earlier start, since the person may not see hook output.
  - Below the report the hand-over names what the start found for you alone (`For the session`):
    a retro or an overhaul due or open, the fleet's findings, kern's state, a skill the session
    lacks. Act on it; tell the person only what needs their decision.
  - Without gh (neither signed in nor answered over REST) it names no retro or fleet: the
    turn-start check below prints the fleet check's plan; run it with your GitHub tools, pass the
    lists back to `work_tickets.py fleet-check` as it says, and present its findings
    ([Fleet check](../../docs/fleet.md#fleet-check)).
- **Update**: where one is due, the report's last line names the one update, `/se:update`, the
  skill [update](../../src/skills/update/SKILL.md), which takes every newer release, across a major too,
  and follows the upgrade guide's sections between ([docs/boot.md](../../docs/boot.md#the-update)).
  A newer release of a component SE locks arrives with the next SE release; no update moves it.
  - Every session's start runs the update before you get control, whatever the agent and
    the machine ([docs/start.md](../../docs/start.md#start-and-refresh)): its lines open `Update
    at start:`. Follow the upgrade guide's sections it names, every step and then its check,
    commit what moved, and report once what moved and what is left.
  - Follow the update skill by hand only where the start's lines say the update stopped or
    failed, once the cause is fixed, or on the person's `/se:update`.
  - An update that stops names why in its `Checkout:` line: pass that line on, and start no other
    work on the checkout until the person has decided.
  - `se boot --se <se>` lists every pin with its pinned, locked and newest version and changes
    nothing: run it when the person asks what is behind.
- **Timeline**: when the person asks for the Timeline, the status, what is done, or what waits for
  the integrator or for them, load the skill [timeline](../../src/skills/timeline/SKILL.md) and give the
  published page's link at once; never rebuild the page in the session.

- **Under Copilot** the work model's
  [Host procedure under Copilot](../work/copilot/01-host-procedure-under-copilot.md) says
  how each step runs.
  - SE's read-only commands go through the `se` MCP tools where the session has them (the
    greeting's live part through `se/greeting`), else they run as their scripts.
  - You start every worker, integrator, reviewer and retro session yourself, as a visible
    session (the host's session tool's call, else the Copilot CLI line it names), never as a
    blocking sub-agent; only where the session cannot start one, give the person its line and end
    the turn.
  - Where there is no message tool, read the queue every turn. Copilot offers `ask_user`: never
    call it; decisions go as a deck, as everywhere.
  - Where the greeting says `SE runs without kern`, or the `se` tools answer `not-installed` or
    `failed`, say in your first message that SE runs without kern, and run every step through the
    scripts and `gh`.

- **Turn-start check**: run `work_tickets.py turn-start --worktree <main checkout>`, one call
  that prints the pause state, the escalations, the delivered pull requests (field reports), the
  capacity, the startable and the claimed work, the outside issues and the fleet's findings; local
  sessions have no scheduled agent.
  - While it says `Paused: yes` (exit code 1), do as [Pause](03-pause.md) says.
  - A part it could not read names its cause: read that part by hand, never take it for empty.
  - Without gh (exit code 2) it prints the queue's and the fleet check's plans instead: run them
    with your GitHub tools, and the outside issues by hand.
  - Stale claims, which it names (without gh, `ready --claimed` on the queue plan's read), go to
    the person. Releasing one is the person's step: prepare its `work_tickets.py unclaim`, which
    answers its `Started:` comment and removes `in-progress` and the beat line, and run it on the
    person's yes ([docs/settings.md "Workers"](../../docs/settings.md#workers)).
- **Work issues** from [work.md](../../.github/ISSUE_TEMPLATE/work.md), filed with
  `work_tickets.py file`, labelled as the work model's [Issues](../work/02-issues.md)
  says: title = branch name, carrying only the task (goal, the user's requirement verbatim, design owner, numbered
  requirements, file ownership when packages share files, acceptance, verification).
  - Work on one part is one issue ([Same part, one issue](../work/02-issues.md)):
    before filing, check the open work issues for one on the same part and add to it; where
    `file` names one, answer it with `--attach <n>` or `--separate "<reason>"`.
  - Write its body file, `.se/issues/<name>.md`, with `templates.py fill work-file --path <file>`
    and file it with `--body-file <file>`; the hook refuses a write that leaves it off its template
    ([docs/templating.md "Templates"](../../docs/templating.md#templates)).
  - A bug fix rides on the next issue, as [docs/fleet.md "Bug fixes ride along"](../../docs/fleet.md#bug-fixes-ride-along)
    says: a comment on the earliest next related issue, and a bug issue of its own only when no
    issue is running.
  - Split its requirements by the repository that owns them: a work issue holds only what its
    own repository can meet. A part another repository's code owns becomes that repository's
    issue.
    - The work issue that needs that part is blocked by its release at a version its pin admits,
      its Blocked by line `<owner>/<repository>#<n>, released in v<x.y.z>`.
    - `work_tickets.py file` refuses another repository's issue there that names no release.
  - Each premise its Approach states about the code (a term, a capability, a cause) names how it
    was checked, the file and line read or the command run, as the
    [work template](../../templates/work.md)'s Approach says; `file` refuses one that names none.
  - Generic rules live in [worker.md](../../src/agents/worker.md) and are never repeated in issues.
  - Acceptance holds only what the worker checks before delivery: never "main is green after the
    merge", which the integrator checks after every landing, and never a step only the person
    takes, which is an issue of its own labelled `se-person`; `file` refuses the first.
  - Change a filed work issue only through a change template, a comment of `scope-change`,
    `planned-split`, `re-scope` or `reopen`, as the
    [catch-up skill](catch-up/01-hard-rules.md) says.
- **Backlog issues**: a far-out idea from the person that is not ready work is filed with
  `work_tickets.py backlog file` and found with `backlog list --search <text>`, as the work model's
  [Issues](../work/02-issues.md) says.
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
