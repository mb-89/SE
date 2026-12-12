---
id: AB2
title: The start port and its ACP adapter
status: preliminary
element: Agent binding
serves: [C1.a, C1.e, IF1.d, DEC-3c, DEC-3e, DEC-10a, DEC19, DEC23, DEC28]
in: [HUB1, MSG1, LOG1]
review: person
---
# AB2 The start port and its ACP adapter

## Bottom line

The dispatcher and the SE agent start sessions by sending "start a session for package X" to a start port. Its
first adapter drives the agent over ACP: it starts the harness, sets the mode to default, sends the brief, answers
permission requests through the guards, and streams usage and notes into the log. Spike 1 showed this works in a
cloud box outside project threads.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The start port: `Start(Brief) (SessionID, error)`, `Cancel(SessionID)`; a `Brief` names the package, the working folder, the step, the agent file and the MCP servers; adapters are tried best first and a refused start falls to the next | Ports and adapters (DEC28); the dispatcher stays deterministic and runs without an agent (DEC18) | The dispatcher talks ACP itself |
| D2 | The ACP adapter is SE's own Go client over stdio JSON-RPC (about 250 lines in spike 1), no SDK | Spike 1: plain JSON-RPC was enough; one dependency less | An ACP SDK |
| D3 | After `session/new` the adapter always calls `session/set_mode` with `default` | Spike 1: otherwise the session inherits the box's `auto` mode and permission requests bypass SE | Trust the inherited mode |
| D4 | Permission requests become `action` messages; the guard's `verdict` decides `allow_once` or `reject_once`; `allow_always` is never chosen | Every action passes the guards (DEC-7d); "always" would skip them | Answer from the adapter alone |
| D5 | `usage_update`, `tool_call` and agent message chunks become `log` messages; this is the only observation source for SE-started sessions | DEC-3e, DEC23 | An OpenTelemetry receiver (the fallback in DEC23) |
| D6 | Harness command per adapter config: Claude Code through `claude-agent-acp`; Copilot CLI through `copilot --acp --stdio` registered but untested | IF1 names Claude Code; Copilot is backlogged, the door stays open | Hard-code one harness |

## Open points

1. **Project threads.** Problem: nested sign-in fails in project threads (open bug, #114455). Risk: medium.
   Confidence: high. Proposal: the adapter detects the missing sign-in, refuses the start with cause and remedy,
   and the next adapter (AB3) takes over.
2. **Local runs on the person's subscription.** Problem: the terms ask Agent SDK products to use API keys; a local
   SE driving the person's subscription is uncertain ground (R19, spike 1). Risk: high. Confidence: low. Proposal:
   ask the person before the first local use; until then, local starts use the headless adapter (AB3).
3. **Overhead.** Spike 1: about 1 s per turn in the box. Proposal: measure locally in BM1 and keep the DEC-3c watch.

## What this package covers

Declared: the start port, `Brief`, the ACP adapter, a fake adapter. Reused: `session`, `action`, `verdict`, `log`,
`package` messages (MSG1); the hub (HUB1); the Log (LOG1).

## Settled inputs

DEC-3c, DEC-3e, DEC-10a, DEC19 (tripwire and fallback), DEC23, DEC28, C1.a and C1.e, spike 1
(`ch5/i2/spikes/acp.md`, commit 65d6b25).

## Story

The dispatcher sees package WQ2 ready and sends a start. The ACP adapter launches the harness in the package's
worktree, sets mode default, sends the brief, and the worker begins. When the worker runs `rm -rf build`, the
permission request becomes an action; the guard allows once. The worker's token use is written to the log.

## Example

```yaml
# brief sent to the start port
package: WQ2
folder: /work/se-pkg-WQ2
step: "8.build"
agent_file: AGENTS.md
mcp: [se]
adapters: [acp, headless, person]
```

## Goals and non-goals

- G1: a start gives a running session in default mode that receives the brief.
- G2: a permission request is answered by the guard's verdict, never `allow_always`.
- G3: usage and tool calls of the session reach the log.
- G4: a refused start (no sign-in) falls to the next adapter with a finding that says why.
- G5: the fake adapter passes the same contract suite.
- Non-goals: the headless and person adapters (AB3); dispatch rules (WQ3).

## How

`se/internal/agent/start/` (port, adapter chain, fake), `se/internal/agent/acp/` (client, mode, permission and
stream mapping). The real adapter's test is suite-only (C6: it needs a real harness).

## Test plan

- G1 to G3: a recorded ACP exchange replayed through a fake harness process (no model); one suite-only test against
  the real adapter in a cloud box.
- G4: a fake harness that refuses auth; the chain moves on and reports.
- G5: one contract table run against the ACP adapter (replayed) and the fake.

## Builds on

- **quack5 src/modules/hooks/spawn.go, start.go.** How a session is spawned and started today; the ACP adapter sits beside it.

## Sources

`ch5/i2/spikes/acp.md` (spike 1, run 2), DEC-3c, DEC-3e, DEC19, DEC23, DEC28, C1, IF1.d, project memory (ACP spike
findings).
