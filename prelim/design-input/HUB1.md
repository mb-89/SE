---
id: HUB1
title: The hub in the se daemon
status: preliminary
element: Hub (fixed block)
serves: [Q2, Q14, Q18, Q17, DEC27]
in: [SP1, MSG1]
review: person
---
# HUB1 The hub in the se daemon

## Bottom line

`se` starts the machine's embedded NATS hub on first use, or joins it; each project is a workspace (an account)
with a plain random token that child processes inherit. Elements publish and subscribe the message types of MSG1,
and a fake hub in memory lets every element be tested alone.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | A small daemon (`se hub`) owns the server; the first `se` call starts it detached, later calls connect; it stops after 30* minutes without clients | Hooks are short processes; a hub that dies with its starter loses messages (SP1 prediction 5) | The first caller hosts the hub: it ends when the hook ends |
| D2 | The hub listens on a Unix socket on Linux and on 127.0.0.1 with a port in a per-user file on Windows; nothing listens beyond the machine until the person opens a leaf node | "Listening only on this machine until the person opens it" (hub card) | A fixed TCP port: collides between users and SE versions |
| D3 | The workspace token is 32 random bytes, kept in the project's local state outside the repository, passed to children as `SE_WORKSPACE_TOKEN` | It guards against misuse (a stray script), not malice; no person handles a login (hub card) | Per-program users with passwords: logins nobody wants |
| D4 | The `Hub` port has three calls: `Publish(msg)`, `Subscribe(name, fn)` (by standard name, DEC-U16), `Request(msg, timeout) (answer)`; the real adapter is NATS, the fake is an in-memory bus with the same contract suite | Ports and adapters (DEC28); fakes for tests (CR-15) | Elements call the NATS client directly: every element would depend on NATS |
| D5 | Every message is also given to the Log element by the hub adapter itself | "Every message is logged in one place" (hub card); no element can forget | Each element logs what it sends |

## Open points

1. **JetStream now or later.** Problem: queues and key-value would serve the dispatcher and settings cache, but
   cost start-up time. Risk: low. Confidence in proposal: medium. Proposal: off in this package; turned on by the
   first package that needs it, with SP1's start-up number in its design input.
2. **Hub on a machine without a free socket path** (locked-down Windows). Risk: low. Proposal: fall back to an
   in-process hub for that process only, with a warning finding; the session still works alone.

## What this package covers

Declared: the `Hub` port (`se/internal/hub`), the workspace token, the subjects of MSG1 D5 on the wire.
Reused: message types (MSG1); the Log element subscribes (LOG1).

## Settled inputs

- One hub per machine, one account per workspace, token inherited by children (hub card e1144, the person).
- Embedded NATS and Go kept by convergence (Gate 4).
- Q2 budgets on the reference machine; Q18: 3 workers and 2,000 items.

## Story

The person starts a session. The hook client calls `se hook`, which finds no hub, starts `se hub` and connects in a
few milliseconds. The person's agent starts a worker through the start port; the worker's `se` inherits the token,
joins the same workspace and publishes its findings, which reach the SE agent's session.

## Example

```
$ se hub status
hub: running since 09:02 (pid 4711), socket /run/user/1000/se/hub.sock
workspaces: 2   se (3 clients), call-notes (1 client)
messages: 1,204 in the last hour; round trip median 0.4 ms
```

## Goals and non-goals

- G1: two processes of one workspace exchange a request and its answer; a round trip stays within SP1's measured
  budget.
- G2: a process without the token cannot join an existing workspace and says why (Q5).
- G3: a second `se` process joins the running hub; the hub outlives the process that started it.
- G4: the fake hub passes the same contract suite as the real one.
- Non-goals: leaf nodes to other machines; JetStream; any element's messages.

## How

`se/internal/hub/` (port, NATS adapter, fake, contract suite), `se/cmd/se` gets `se hub [status|stop]`. The token
lives under the project's local state folder (outside the repository, beside today's `.se/` local files).

## Test plan

- G1, G3: two child processes in a test start and join; the starter exits; the other still exchanges messages.
- G2: a child without `SE_WORKSPACE_TOKEN` gets a refusal with cause, expectation and remedy.
- G4: one table of contract cases run against both adapters.

## Builds on

- **quack5 src/index (bus, leases, beat), src/watcher.** The embedded server, the standing file, leases with a beat, the file watch. **Open point:** Lift from per-tree to per-machine with an account per workspace, if SP1 confirms.

## Sources

Hub card e1144, DEC17, DEC27, DEC28, SP1, Q2, Q14, Q17, Q18, CR-15.
