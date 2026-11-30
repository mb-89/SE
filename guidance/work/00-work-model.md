---
name: work-model
description: 'The shared rules of how we work, for every role (SE, worker, integrator): one work issue in, a pull request out whose description is the field report; the box; escalation; freshness, dependencies and scheduling; worktrees; local tickets and notes; what a project provides. Load it whenever you act as SE, worker or integrator, write or read work or retro issues or field reports, or use <se>/scripts/work_tickets.py.'
---

# Work model

This skill owns the rules that are the same for every role. Each role's own rules live in its
agent definition: [SE](../../src/agents/se.md),
[worker](../../src/agents/worker.md), [integrator](../../src/agents/integrator.md). The
SE's procedure is the [catch-up](../se/catch-up/00-catch-up.md) skill.

Issue formats are the templates in [`.github/ISSUE_TEMPLATE/`](../../.github/ISSUE_TEMPLATE/).
Everything specific to one project (its commands, design notes, quality rules, hot files) is owned
by the project's `AGENTS.md`; see [What the project provides](provides/01-what-the-project-provides.md).

This file is the core every role reads. Each part a role needs only at one moment is a reference
file one level below it, read when the role reaches that moment (the guidance note
[discover-cheap-load-late](../discover-cheap-load-late.md)):

- [Sessions](sessions/00-work-sessions.md): before messaging, starting, naming or cleaning up a session.
- [Delivery](delivery/00-work-delivery.md): before delivering, landing or releasing: the integration
  branch, its one acceptance, the release kind and the suite at a moved pin.
- [Scheduling](scheduling/00-work-scheduling.md): before pausing, ordering or unblocking work.
- [Worktrees and tickets](worktrees/00-work-worktrees.md): before creating a worktree or a local ticket.
- [Other repositories](other-repositories/00-work-other-repositories.md): before filing or routing work for
  another repository, or pushing to a second remote.
- [What the project provides](provides/00-work-provides.md): before reading a project's commands,
  identity, checks or mirrors.
- [Without gh](without-gh/00-work-without-gh.md): where the host offers no `gh`.
- [Host procedure under Copilot](copilot/00-work-copilot.md): under Copilot.
- [The rule book](../rules/rule-ids.md): the rule an id names.

No skill, agent or guidance file holds more than 500 lines of body, so none outgrows one read
(the hygiene check `skill-lines`).

Its parts are guidance notes beside this one, printed in this order by
`uv run --no-project python <se>/scripts/se_guidance.py collect --tags work`:

- [Roles and flow](01-roles-and-flow.md)
- [Issues](02-issues.md)
- [Escalation ladder](03-escalation-ladder.md)
- [Rules for all roles](04-rules-for-all-roles.md)
- [Friction and observation](05-friction-and-observation.md)
- [Tests](06-tests.md)
- [Commands and shell](07-commands-and-shell.md)
