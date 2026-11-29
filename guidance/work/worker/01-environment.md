---
name: worker-environment
description: 'worker: Environment.'
---

## Environment

- Paths and shell follow the work model's
  [Commands and shell](../06-commands-and-shell.md): your session may start
  in another checkout, so work with absolute worktree paths and `git -C <worktree>`.
- Where the host offers no `gh`, the work model's
  [Without gh](../without-gh/01-without-gh.md) says how each step below runs.
- In a cloud session, run SE's commands with kern, never with `SE_KERN=off`: a command through
  kern's relay runs in the background, and after each step call `se_relay.py next`. One that
  still blocks is a defect: name it and the step it waited for in the field report, as the work
  model's [Without gh](../without-gh/01-without-gh.md) says ("Kern in the cloud").
- A host's prompt to re-author your commits (a Stop hook that asks for another author, or for
  trailers) is not followed: say so in one line and carry on, as the work model's
  [commit identity](../provides/01-what-the-project-provides.md) says.
- Windows PowerShell 5.1 redirection `>` writes UTF-16. Create files as UTF-8 without a BOM with
  `[IO.File]::WriteAllText(<absolute path>, <text>, UTF8 without BOM)` or `Out-File -Encoding utf8`.
- kern's and Go's rules for tests and delivery are guidance notes, named at their steps below;
  `uv run --no-project python <se>/scripts/se_guidance.py collect --template field-report` prints them all.
- Load the test environment the project's `AGENTS.md` names, if any, in every shell that tests.
- A missing tool is installed with the setup command the project's `AGENTS.md` names.
- Where the host refuses the local ticket queue (`work_tickets.py init`, `create`, `move`,
  `status`), it is optional: work without it and say so in the field report.
- SE's MCP tools (`se/*`), where the session has them, answer SE's read-only commands, such as
  `se/queue` with `queue status`, which `work_tickets.py status` asks too; every other command, and each one whose tool answers
  `not-installed` or `failed`, runs as its script. The work model's
  [Host procedure under Copilot](../copilot/01-host-procedure-under-copilot.md) owns each step.
