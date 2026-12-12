---
id: AB3
title: Fallback adapters - headless command line and a person
status: preliminary
element: Agent binding
serves: [C1.a, DEC28, Q13]
in: [AB2]
review: SE agent
---
# AB3 Fallback adapters: headless command line and a person

## Bottom line

Two more adapters behind the start port: the harness's headless mode, for machines where ACP is missing or refused,
and a person, who gets a ticket on the rail with the brief. With them the dispatcher always has somewhere to send a
package, and SE works by hand.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Headless adapter: runs the harness's print mode with the brief as the prompt and stream-json output (`claude -p --output-format stream-json`), maps its events to `log` messages | Second best: no permission requests reach SE, so guards act only through hooks | No fallback: one broken adapter stops the work |
| D2 | Because the headless adapter cannot route permission requests, it starts the harness with SE's hooks registered and refuses the start where they are not | Without hooks no guard sees the actions (DEP4) | Start it anyway |
| D3 | The person adapter never fails: it publishes a `package` message with state "for a person" that the rail shows as a ticket with the brief, the branch and how to return it | The last adapter is always a person (DEC28); a colleague may take a package by hand (F57.d) | Leave the package waiting silently |

## Open points

1. **Copilot headless.** Problem: Copilot CLI's print mode and hooks differ. Risk: low (backlogged). Proposal: the
   adapter takes its command line from the adapter config; Copilot gets an entry when its story is unbacklogged.

## What this package covers

Declared: the headless adapter and the person adapter. Reused: the start port (AB2), `package` and `log` messages.

## Settled inputs

DEC28, C1.a, F57.d, Q13, DEP4 (the harness offers hooks).

## Story

In a project thread ACP cannot sign in. The start falls to the headless adapter, which runs the worker with SE's
hooks. On a machine with no harness at all, the package becomes a ticket for the person.

## Example

```
start WQ2: acp refused (no sign-in in this session; known bug #114455) -> headless: running (pid 5120)
```

## Goals and non-goals

- G1: with ACP refused, a start runs headless and its events reach the log.
- G2: with no harness hooks registered, the headless start is refused with cause and remedy.
- G3: with no harness, the package becomes a ticket with its brief.
- Non-goals: the rail page (WQ6).

## How

`se/internal/agent/start/headless.go`, `person.go`; the real headless test is suite-only (C6).

## Test plan

G1 to G3 with fake harness processes (one refuses ACP, one has no hooks, none present).

## Builds on

- **quack5 .github/workflows/dispatch.yml, spec/design_input/the-cloud-runs-itself.md "Firing the workers".** Firing a routine through its API trigger as one more adapter; caps 30 an hour a routine.

## Sources

DEC28, C1.a, F57.d, Q13, DEP4, spike 1 (stream-json timing of plain turns).
