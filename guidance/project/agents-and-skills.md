---
name: se-agents-and-skills
description: 'How SE''s agents, skills and guidance notes are written once and built for both hosts. Read it before you change an agent, a skill or a guidance note of SE.'
---

# Agents and skills


- Each agent and skill is written once, in `src/agents/<name>.md` and `src/skills/<name>/`, for
  both hosts: its body serves Claude Code and Copilot (prose for one host says so, such as "Under
  Copilot").
  - Each agent becomes one file, `agents/<name>.md`, which both hosts read: Copilot reads Claude
    Code's agent format, and a second copy would list every agent twice in VS Code.
  - An agent has no `tools` list (Claude Code would read it as an allow-list and take tools from
    the agent); a key prefixed `claude.` loses its prefix, and one prefixed `copilot.` is refused.
- `uv run --no-project python <se>/scripts/se_plugin.py build` generates everything else from it:
  - the Claude Code plugin (`agents/`, `skills/`, `.claude-plugin/`), which Copilot's manifest
    names too;
  - Copilot's manifest with its own hooks (`.github/plugin/`, `.github/hooks/`,
    `.github/mcp.json`); both hosts load the one `agents/` and the one `skills/`.
  - Never edit those by hand; `tests/test_se_plugin.py` checks they match.
- Each guidance note, `guidance/**/<file>.md`, is also a skill: the build writes it into
  `skills/<name>/SKILL.md`, `<name>` its front matter's
  ([docs/guidance.md "Notes in folders"](../../docs/guidance.md#notes-in-folders)).
  `se_plugin.py check` also runs `<se>/scripts/se_guidance.py check`, so an orphan note fails there.
- The outside skills a role relies on are one list, `se.toml` `[roles.<role>] skills`, never an
  agent's own front matter.
  - Each entry is `<plugin>@<marketplace>:<skill>`; a skill Claude Code ships loads by itself and
    is not listed.
  - The build preloads it into that agent's `skills` field.
  - The start greeting names an entry the session lacks
    ([docs/start.md "Start and refresh"](../../docs/start.md#start-and-refresh)).
- Every pytest run builds them first (`tests/conftest.py`, naming each file it wrote), so no suite
  tests a stale layout and nobody runs the build by hand before it; commit what it wrote.
- Installing SE on a clean machine is [Getting it running](../../docs/install.md#getting-it-running);
  on a host, its [Install](../../docs/install.md#install).
