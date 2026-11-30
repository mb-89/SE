---
name: work-commands-and-shell
description: 'The work model: Commands and shell.'
---

## Commands and shell

- `work_tickets.py` means `python <se>/scripts/work_tickets.py <command> ... --worktree <checkout>`
  (standard library only). `--help` lists every command.
- A session may start in another checkout than the one it works in: `cd` to its worktree in every
  command, use absolute paths for every read and edit and for .NET file APIs (`[IO.File]::...`
  resolves relative paths against the process directory), and run git as `git -C <worktree>`.
- Use a background process's completion notification, not a polling loop. With no event interface,
  a bounded fallback queries only its process id (`Get-Process -Id <pid>`), never a name pattern
  that might match the waiting shell; record the reason, impact and outcome
  ([Friction and observation](04-rules-for-all-roles.md#friction-and-observation)).
- Windows PowerShell 5.1: judge native commands by exit code only; pass every issue, comment and
  pull-request body with `--body-file` (quotes or spaces inside native arguments break the call);
  no inline jq expressions with spaces (use `--json` and `ConvertFrom-Json`).
