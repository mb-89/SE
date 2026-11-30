---
name: copilot-host-procedure-under-copilot
description: 'copilot: Host procedure under Copilot.'
---

## Host procedure under Copilot

Under GitHub Copilot (VS Code's Copilot harness, the Copilot CLI), every role follows its procedure
as above; this section owns what changes. It branches on the tools the session has, never on the
host's name or its layout. Out of scope: the Copilot cloud agent, and VS Code's Claude and Local
harnesses.

- **SE's commands through the `se` tools, where present**: the MCP door
  ([docs/start.md "The MCP door"](../../../docs/start.md#the-mcp-door)) offers SE's read-only commands as the
  tools `se/status`, `se/greeting`, `se/queue`, `se/integration` and `se/overhaul`, each taking
  `command`, `args` and `page`.
  - Where a tool answers `starting`, prefer its readiness event; with none, retry that command
    with a deadline and bounded attempts, reporting this fallback as tooling friction.
    Where it answers
    `not-installed` or `failed`, or the session has no `se` tools, run the same command as its
    script, `uv run --no-project python <se>/scripts/<name>.py`.
  - A command no tool offers, every one that writes among them, always runs as its script.
- **Without kern**: where `gh` is signed in and no core runs, every step still works, through the
  scripts and `gh`, as SE's own commands do without kern; the greeting then says
  `SE runs without kern`, and so does SE in its first message.
- **Every session costs the person**: each one is model calls they pay for, a worker's whole run
  among them (SE's `docs/copilot.md`, "What a session costs").
  - A role under Copilot still starts each worker, integrator, reviewer and retro session itself,
    as on every host: the person wants sessions, never a blocking sub-agent.
  - Where the session cannot start one, it gives the person the line that starts it and ends the
    turn.
- **Starting a session, where the host has a session tool** (`create_session`): use it, as the
  catch-up skill says, titled by `session-title` and tagged `SE`
  ([Visible sessions](../sessions/02-visible-sessions.md)), and `send_message` for the one message a
  role sends, in the mode the receiver's status picks
  ([Session messages](../sessions/01-session-messages.md)).
- **Where it has none**, the worker starts with the Copilot CLI, detached and logged, in its
  worktree, its prompt the one [Without gh](../without-gh/01-without-gh.md) names:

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
