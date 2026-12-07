**Gate 5 (Architecture): answers to the first-pass review** (7 Dec 2026)

Review: `gate5-first-pass.md`. Board: card e949, table e950.

## Decisions by the person

**Point 1, write guard.** Use the harness sandboxes where they exist. The hook path guard stays where no sandbox exists.
- Copilot CLI local sandbox: the working folder and the Git metadata are writable; `git push` works through a credential proxy; Windows needs a recent Windows 11 build. Its docs page says public preview.
- Claude Code sandbox: working folder, temp folder and added folders writable; Linux, macOS, WSL2. On native Windows, commands run without the sandbox, so there the hook stays the guard.
- Tool caches outside the repository (Go build cache, npm and pip caches, Vale styles) need an allowed path or a place in the repository.
- The sandbox is configuration that the installer writes, so it can come in later without a change to the elements.
- Wanted later: block access to protected areas in the sandbox, and allow it only through SE's own tools. To check: Claude Code `excludedCommands` and deny paths; the same in Copilot.

**Point 2, speed budget.** A benchmark, on two levels:
- Overhead benchmark without an agent: time per hook call, per checkpoint commit, per Vale run, per trace check, against a limit per element. Reproducible, no tokens, runs on each change.
- End-to-end benchmark with an agent: one reference task with and without SE, a few repeats. Expensive, so it runs only at gates and releases.

**Tools.** Go for fixed tools, Python for ad hoc scripts. In some company networks Go comes through uv; SE must allow this route. Fewer outside tools (point 11): each one adds an install, a version and a Windows check.

**Discovery.** A CLI alone is hard for the agent to find. The component registry generates the CLI, a skill per tool group (both harnesses load skill names and descriptions at session start), and an MCP server from the same binary (`se mcp`). MCP is one way in, not the only way.

**Design rule.** Keep each dependency on an outside tool small and behind one interface, so a tool chain can change without breaking SE.

## Still to do
- Put the points 1 and 2 decisions into the data: a K5 sandbox option, the graft into W, Q16 and the write part of Q3 moved onto it; a Q1 overhead budget per element. Then the person gives the verdict.
- Next talk: what could change this architecture, and how much breaks when SE goes back to something like the old system.
