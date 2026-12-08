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

*Correction by the person (8 Dec):* this was not a fixed decision. SE needs one system language for all its own code; it must be quick and easy to install. Go meets both, so it stays. Agents choose the language of their ad hoc scripts freely, and SE does not test those scripts. Code that SE keeps and tests is never a script: it is part of the system, in the system language.

**Discovery.** A CLI alone is hard for the agent to find. The component registry generates the CLI, a skill per tool group (both harnesses load skill names and descriptions at session start), and an MCP server from the same binary (`se mcp`). MCP is one way in, not the only way.

**Design rule.** Keep each dependency on an outside tool small and behind one interface, so a tool chain can change without breaking SE.

## Changes made
- 4.3: option K5.21 Harness OS sandbox (miss check row in `ch4/options-gap-search.md`; functions f20, f21). Trace: 0 gaps, 131 options.
- 5.3: graft G5 into W: K5.21 in the line, Guardrails +1, W 35. E6 Checks holds K5.21. DEC6 names it.
- 5.6: Q16 and Q3 on the sandbox first, the hook where no sandbox exists. Q1 budget: end-to-end ratio at gates, plus overhead per use measured without an agent on each change (hook 0.2 s per call, checkpoint commit 1 s, Vale 1 s, trace check 2 s).

## Verdict, by the person (7 Dec)
Pass. Points 1 and 2 are closed. Points 3 to 18 stay open as notes for later chapters. The talk items are on the backlog (card e951).
