---
id: AB1
title: The harness plugin and the hook client
status: preliminary
element: Agent binding
serves: [IF1.a, IF1.b, IF1.g, DEC-3a, DEC-3b, DEC-3d]
in: [HUB1, MSG1]
review: person
---
# AB1 The harness plugin and the hook client

## Bottom line

SE registers itself in the harness through one generated plugin: its hooks, its MCP entry beside the harness's own
tools, and its agent file. Each hook event goes through a thin client to the hub, and the verdict comes back as the
hook's answer. Today's `pre.sh` and `se hook` path keep working while they move behind the hub.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The plugin is generated at install from the registry (RG1) and the hook list; nothing in it is hand-written | DEC-3a; an APM-style generator keeps one source (APM is the tripwire in the 3a record) | Hand-kept settings files per harness |
| D2 | The hook client is `se hook <event>`, a short process that sends a `session` or `action` message and waits for the `verdict` with a 2 s* timeout; on timeout or no hub it allows and prints a critical finding (as `pre.sh` does today) | DEC-3b; a stalled SE must never stall the agent (C25 today) | A long-running hook server: harnesses start hooks as processes |
| D3 | The MCP entry starts `se mcp` (stdio) beside the native tools; the agent file tells the agent to use SE's tools for the parts they cover (F8.b) | DEC-3d (MCP beside native tools); HANDOVER gap 2 (no MCP entry yet) | Replace the harness's shell tool with SE's |
| D4 | Hook events taken: SessionStart, UserPromptSubmit, PreToolUse, PermissionRequest, PostToolUse, PreCompact, Stop, SessionEnd (spike 1 showed them firing, also under ACP) | IF1.b; the guards and the restated state need them (AB4) | Fewer events |

## Open points

1. **Overhead per hook call.** Problem: a hook adds latency to every tool call. Risk: medium. Confidence: medium.
   Proposal: budget 50 ms* per call on the reference machine (start of `se` plus one hub round trip); BM1 measures it.
2. **Registration for the cloud.** Problem: in a cloud box the plugin must be in the project or user settings the
   box reads. Proposal: write it to the project's harness settings, which the repository carries; the person
   confirms once.

## What this package covers

Declared: the generated plugin (hooks, MCP entry, agent file), `se hook` on the hub. Reused: the hub (HUB1),
`session`, `action`, `verdict` (MSG1), the registry (RG1), today's `internal/io/harness` adapter (event parsing).

## Settled inputs

IF1 (a, b, g), DEC-3a, DEC-3b, DEC-3d, spike 1 (hooks fire under ACP), today's `install/release/hooks/pre.sh`,
`install/release/agents/se.md`, `app.go` hook routing, `io/harness` (Claude Code adapter and recorded events in
`se/tests/events/`).

## Story

The person installs SE. RUNME writes the plugin. In the next session, SessionStart reaches the hub, SE answers, its
status bar shows (SP6; until it holds, a start report), and the agent sees SE's tools beside its own. A `git push` by the agent goes through PreToolUse to
the guard and back in under 50 ms.

## Example

```json
{"hooks": {"PreToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "se hook PreToolUse"}]}]},
 "mcpServers": {"se": {"command": "se", "args": ["mcp"]}}}
```

## Goals and non-goals

- G1: a recorded session's events pass through the client to the fake hub and the answers match the recorded ones.
- G2: the generated plugin installs in Claude Code with the MCP entry and the agent file.
- G3: with no hub, the hook allows the call and prints a critical finding with the remedy.
- Non-goals: the verdicts themselves (PS3, AB4); the start port (AB2).

## How

`se/internal/agent/plugin/` (generator), `se hook` sends through the hub port; `io/harness` keeps parsing events.

## Test plan

G1: replay `se/tests/events/` through the client with the fake hub. G2: suite-only install into a real harness
settings folder. G3: hook with no hub reachable.

## Builds on

- **quack5 src/modules/hooks (hooks, githooks, copilot.go, brief), .claude and .githooks folders.** The hook client per harness, the brief at session start, git hooks.
- **seold hook.** Detach of a long hook.

## Sources

IF1, DEC-3a, DEC-3b, DEC-3d, spike 1, HANDOVER "The SE binary today" and gap list, `se/internal/install/release/`.
