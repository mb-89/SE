---
id: SP1
title: Embedded NATS hub, one per machine
status: preliminary
element: Hub (fixed block)
serves: [Q2, Q18, Q14, DEC27]
in: []
review: SE agent
---
# SP1 Embedded NATS hub, one per machine

Step 5.2 spike. The hub is a fixed block (DEC17): one embedded NATS server per machine, inside the `se` program.
It has one account per workspace and a plain random workspace token that child processes inherit. Every element talks over
it. Before HUB1 builds on it, this spike measures what the design assumes.

## Claim

A Go program can embed the NATS server, start it on the first `se` call of a machine and let later `se` processes
join it. It can keep workspaces apart by account, and carry a request and its answer well inside the Q2 budgets on the
reference machine.

## Prediction

1. Start-up: the first `se` call starts the embedded server and is ready to publish in under 50 ms*. A second
   `se` process finds the running server (a lock file or a fixed local port) and connects in under 10 ms*.
2. Round trip: a request and its answer between two processes take under 1 ms* (median) and under 5 ms* (99th
   percentile). This is for a 2 KB message on the loopback interface.
3. Workspaces: two accounts on one server do not see each other's subjects; a client with workspace A's token
   cannot subscribe in workspace B.
4. Token inheritance: a child process started with the token in its environment joins the parent's workspace.
   One started without it gets a refusal it can report with cause and remedy (Q5).
5. Lifetime: when the process that started the server ends, the others keep working. A new server takes over, or
   the server lives in a small daemon. The others lose no message that was acknowledged.
6. Size: the embedded server adds under 15 MB* to the `se` binary.
7. Mixed builds: two clones run different SE builds, one of them editable (CR-19), on the one hub. Each message
   carries its type and version; a reader refuses a newer major version and says so, and the rest keep working.

## What refutes it

- No way for later processes to find and join the running server without a fixed port that can collide.
- The server dies with the process that started it and messages in flight are lost.
- Round trips above 5 ms median, which would eat the Q2 budget for a hook call.

## Questions it must answer for HUB1

- Daemon or first-caller: does the first `se` keep running as the hub (daemon), or does the server move?
- Where the lock or address lives (user's runtime folder on Linux, `%LOCALAPPDATA%` on Windows).
- JetStream: needed now (queues, key-value), or later? Only measure its start-up cost.
- Windows: the same numbers on Windows 11, or the gap named.

## Budget

One child session, about two hours. Code is thrown away; the note goes to `ch5/i2/spikes/nats/`.

## Builds on

- **quack5 src/index (bus.go), spec/design_output/model.md "the inner protocol".** The spike becomes a reuse check. quack5 already runs embedded NATS on loopback TCP, finds it through a standing file with port and token, stamps typed messages and chunks large values. Measure that code, do not write a new probe. **Open point:** quack5 runs one bus per project tree; our pick is one hub per machine with an account per project.

## Sources

- Hub card e1144 (Methods page), DEC17, DEC27, DEC28.
- Q2 (timings on the reference machine), Q14 (one clock), Q18 (3 workers, 2,000 items).
- NATS server embedding: `github.com/nats-io/nats-server/v2/server` (`server.NewServer`, `ReadyForConnections`),
  accounts and decentralised auth in the NATS documentation.
