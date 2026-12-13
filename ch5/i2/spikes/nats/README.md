# Spike SP1: embedded NATS hub, one per machine

Step 5.2 spike for the Hub (DEC17). Design input: `prelim/design-input/SP1.md`. Card: `ch6/i2/packages.yaml`, SP1.

**Result: the claim held on this machine.** All seven predictions held, with two limits. The hub must be a
daemon, not the first caller (prediction 5). The size limit holds only for a stripped binary (prediction 6).
No refutation case occurred.

## What was measured, and where

- The probe ports quackitect's bus (`src/index/bus.go`: `StartBus`, `Dial`) and its standing file and start claim
  (`door.go`: `claims`; `main.go`: `standingOf`). It adds one account per workspace. Code: `probe/main.go`, a Go
  module of its own, outside `se/`. The code can be thrown away.
- Versions: `nats-server/v2` v2.11.9 and `nats.go` v1.45.0, the same as quackitect main. Go 1.24.
- Machine: a managed Linux cloud container, 4 vCPU Xeon at 2.1 GHz. **This is not the reference machine.** The
  reference machine and Windows 11 numbers are open.
- Run: `go build -o probe . && ./probe bench`. Three full runs; raw output in `bench.txt`. The numbers below give
  the range of the medians over the three runs.
- Topology for the round trips: the hub is a detached daemon process. A requester and a responder are two more
  processes. Each message goes through loopback TCP twice.

## Predictions

| # | Prediction | Measured here | Verdict |
|---|---|---|---|
| 1 | First `se` ready to publish in under 50 ms | Hub inside the process: 1.2 to 1.6 ms median. Daemon: spawn, standing file, connect, first flush: 13.6 to 15.4 ms median, 20.6 ms max | held |
| 1 | Second process finds the hub and connects in under 10 ms | Read the standing file, connect, flush: 0.97 to 1.13 ms median, 1.8 ms p99. With the process start of the probe: 5.2 to 6.1 ms median | held |
| 2 | 2 KB round trip under 1 ms median, under 5 ms p99 | 0.21 to 0.26 ms median, 0.40 to 0.51 ms p99, over 10,000 requests per run. Max 5.1 ms (one sample) | held |
| 3 | Two workspaces do not see each other | Workspace B subscribed to `>` and got 0 of 100 messages of A. An unknown token gets `Authorization Violation`. The token selects the account, so a client cannot ask for another account | held |
| 4 | A child with the token joins; one without it gets a refusal with cause and remedy | With the token: joined. Without it: `refused: no workspace token in SE_HUB_TOKEN. Remedy: start this program from se, or from a shell of the workspace.` | held |
| 5 | The others keep working when the starter ends; no acknowledged message is lost | First caller as hub: the other processes lose the hub when it ends (fails). Daemon: the launcher exits and the hub still answers. Hub killed with SIGKILL: the request in flight fails with `nats: connection closed`, seen in 1.5 to 1.8 ms. A new daemon is ready 16.7 to 18.8 ms after the kill | held for the daemon |
| 6 | The server adds under 15 MB to `se` | Stripped (`-ldflags="-s -w"`): +12.8 MB on Linux (4.7 to 17.5 MB), +13.3 MB on Windows (4.9 to 18.2 MB). Not stripped: +18.5 MB on Linux (6.9 to 25.4 MB) | held, stripped only |
| 7 | A reader refuses a newer major version and says so; the rest keep working | Version 1.3 answered. Version 2.0 got the error header `refused: WorkItem 2.0 is newer than this build reads (1.x). Remedy: update this clone's se.` The reader answered the next request | held |

Further numbers:

- **Q18:** 3 worker processes in one queue group, 2,000 requests of 2 KB, 16 in flight: 83 to 105 ms in total.
- **Large values:** a 64 KB round trip takes 0.41 to 0.44 ms median, 0.98 to 1.07 ms p99.
- **No acknowledged message is lost, but messages are at most once.** Core NATS does not keep a message. An answered
  request is acknowledged. A request in flight when the hub dies fails at once with an error, so the caller knows.
  A plain publish in flight can be lost without an error.

## Answers for HUB1

Each answer is a provisional pick. HUB1 can change it with a reason.

1. **Daemon or first caller: daemon.** A small `se hub` process owns the server. The first `se` call claims
   `hub.starting`, starts the daemon detached, and waits for the standing file. Later calls only connect. Reason:
   with the first caller as hub, every other process loses the hub when the first call ends (prediction 5).
   Hooks are short processes. Cost: 13.6 to 15.4 ms for the first call of a machine. Port the detach code from
   quackitect `detach_unix.go` (Setsid) and `detach_windows.go`. Sure: high. This agrees with HUB1 D1.
2. **Where the address lives: a standing file `hub.json` and a claim file `hub.starting`, mode 0600.** The folder
   is `$XDG_RUNTIME_DIR/se` on Linux and `%LOCALAPPDATA%\se` on Windows. When `XDG_RUNTIME_DIR` is not set, use the
   user cache folder (`os.UserCacheDir()/se/run`). It was not set in this container, so the fallback is needed. The
   server takes a random loopback port; the standing file gives the URL, the pid and the admin token. A fixed port
   is not needed, so no port can collide. Write the file to a temporary name and rename it, so a reader never sees
   half a file. Sure: medium to high.
3. **JetStream: later.** It adds about 1.1 ms to the start (2.5 to 2.9 ms against 1.2 to 1.6 ms median) and a store
   folder on disk. quackitect runs without it: the owner of a value keeps it, and a missed message is read again.
   The JetStream code is in the binary in both cases; the server has no build option to remove it. Sure: high.
4. **Windows: open.** Only the size is measured (cross-compiled, stripped: +13.3 MB). The start, join and round-trip
   numbers on Windows 11 are not measured. The probe does not build for Windows: it uses Setsid and
   `syscall.Kill`. HUB1 must measure on Windows with quackitect's `detach_windows.go`. The reference machine numbers
   are open too.

## Findings for later packages

- **Start wait (HUB1.1).** quackitect calls `ReadyForConnections(10 s)`. This call sleeps 25 ms between its looks,
  so the start costs 26.5 to 26.8 ms median. Ask with a short wait in a loop instead (the probe uses 1 ms and a 200 µs
  pause). This gives 1.2 to 1.6 ms.
- **Accounts at run time (HUB1.1).** A static account list cannot take a new workspace without a reload. The probe
  sets `CustomClientAuthentication`: its `Check` maps the token to an account with `LookupOrRegisterAccount`, and
  calls `RegisterUser`. A new workspace registers its token with a request on `hub.register` in an admin account.
  The admin token is in the standing file (mode 0600).
- **Registrations after a restart (HUB1.1).** A new hub does not know the old workspace tokens: the old token got
  `Authorization Violation`. Provisional pick: the hub writes its token list to the runtime folder (mode 0600) and
  reads it at start.
- **Clients after a restart (HUB1.1).** The new hub has a new port. quackitect dials with `NoReconnect`. A client
  that sees its connection close must read the standing file again, and start the hub if none answers.
- **Threat model.** The workspace token keeps workspaces apart against mistakes. It does not stop a process of the
  same user: that process can read the standing file and the admin token. This fits DEC17, but say so in HUB1.
- **quackitect does less than the design input says (MSG1.1, HUB1.2).** Its bus code (`bus.go`) sends plain JSON
  with no headers, no stamp and no chunks, and allows 64 MB per message. Stamps and chunks are only in its spec
  (`spec/design_output/model.md`, "The inner protocol"). So HUB1.2 writes them new; there is no code to port.
- **Type and version (MSG1.1).** NATS headers work on the embedded hub, and a reader can refuse a message from the
  headers without decoding the body. Provisional pick: keep `type` and `v` in the JSON body (MSG1 D2), so the body
  stands alone. HUB1.2 may copy them into headers for a fast refusal.
- **Hub's own connection.** The daemon connects to its own server with `nats.InProcessServer`, with no TCP.
- **Release builds (6.x installer).** Build with `-ldflags="-s -w"` to keep the size under 15 MB.
- **Not measured:** the idle stop of the daemon (HUB1 D1, 30 minutes), Q14 (one clock), and many workspaces on one
  hub.
