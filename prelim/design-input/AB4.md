---
id: AB4
title: Verdicts at the agent's doors and the restated state
status: preliminary
element: Agent binding
serves: [F51.a, F10.a, F4.c, DEC-7d, DEC-7b]
in: [AB1, AB2, PS3]
review: person
---
# AB4 Verdicts at the agent's doors and the restated state

## Bottom line

The agent's actions reach SE through two doors. They are the pre-tool hook (every session, also those the platform
starts) and the ACP permission request (sessions SE starts). Both turn the action into one `action` message and apply
the guard's one `verdict`. After a compaction, the session gets its state again, so the agent does not lose where the
work stands. Findings reach the agent at its next turn.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | One mapping from each door's event to `action` (tool name, input, working folder, session, actor) and from `verdict` back to the door's answer. The hook answers with exit code and message, ACP with `allow_once` or `reject_once` | DEC-7d; one guard, two doors (5.5) | Each door applies its own rules |
| D2 | Where both doors fire for one action (an SE-started session with hooks), the hook answers first. The permission request reuses its verdict by the action's id within 2 s* | Spike 1: the PermissionRequest hook ran about 25 ms before the client got the request; no double refusal or double log | Ask the guard twice |
| D3 | After PreCompact and at the next SessionStart of the same chat, SE injects a short restated state. It holds the open step, what is done, the next step, the chat's overrides, open errors | DEC-7b (restated at compaction); F4.c | Rely on the harness's summary |
| D4 | Findings published while the agent works are batched and given to the agent at its next PostToolUse or UserPromptSubmit. They come the most severe first, at most 5* per turn with a count of the rest | F10.a (within a minute); keeps turns short | Interrupt the agent per finding |

## Open points

1. **Size of the restated state.** Problem: it costs tokens every compaction. Risk: low. Confidence: medium.
   Proposal: under 200* tokens; the rest in `se status`.
2. **Copilot's hooks under ACP.** The docs do not say whether they fire (spike 1). Backlogged with Copilot.

## What this package covers

Declared: the door mappings, the restated-state text, the findings batcher. Reused: the hook client (AB1), the ACP
adapter (AB2), the guard (PS3), the state (WQ1), findings (CK1).

## Settled inputs

F51.a, F10.a, F4.c, DEC-7d, DEC-7b, spike 1 (hooks fire under ACP; ordering of PermissionRequest), today's hook
routing in `se/internal/app/app.go` and the harness adapter's events.

## Story

A worker started over ACP runs `rm -rf docs`. The PreToolUse hook sends the action. The guard refuses. The hook
answers with the refusal; the permission request arrives 25 ms later and gets the same refusal without a second log
line. Later the session compacts; the next turn begins with "open: 3.3; done: 3.1, 3.2; 1 open error".

## Example

```
[SE] state after compaction: open step 3.3 qualities (inputs changed: docs/requirements.md)
done: 3.1, 3.2 · next: 3.3 · this chat: rule.links.level=warning · open: 1 error (links.missing)
```

## Goals and non-goals

- G1: a blocked tool call is refused at the hook and at the permission request, logged once.
- G2: after a compaction the next turn starts with the restated state.
- G3: findings reach the agent at its next turn, the most severe first, capped with a count.
- Non-goals: the guard's rules (PS3); the hook client and plugin (AB1).

## How

`se/internal/agent/doors/` (mappings, dedup by action id, batcher, restate).

## Test plan

G1: recorded hook event and a replayed ACP permission request for the same action with the fake hub. G2: recorded
PreCompact then SessionStart. G3: 8 findings during one turn; 5 shown, "and 3 more".

## Builds on

- **quack5 src/modules/hooks (guard, posts, answers).** Verdicts at the doors and the restated state after a refusal.

## Sources

F4.c, F10.a, F51.a, DEC-7b, DEC-7d, spike 1, `se/internal/app/app.go`, `se/internal/io/harness/`.
