---
id: HUB1.1
title: Start or join the hub
group: HUB1
serves: [Q2, Q17.b]
in: [SP1, MSG1.1]
where: [se/internal/hub/start.go]
---
# HUB1.1 Start or join the hub

## What the package does

`se` starts the machine's hub, or joins the hub that runs. The hub is a detached `se hub` daemon with an embedded
NATS server. The first call claims `hub.starting`, spawns the daemon and waits for the standing file `hub.json`.
Later calls read the standing file and connect. Each workspace is a NATS account with its own token. A program
without the workspace token is refused with cause, expectation and remedy (Q5).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | A daemon `se hub` owns the server. The first caller claims `hub.starting` (O_EXCL, stale after 5 s), spawns the daemon detached and waits up to 2 s for a standing file whose hub answers. | SP1 answer 1 and HUB1 D1: a hub that dies with a short hook loses the others. | The first caller hosts the hub. |
| H2 | Runtime folder: `SE_HUB_DIR` if set (tests), else `$XDG_RUNTIME_DIR/se`, else `%LOCALAPPDATA%\se` on Windows, else `os.UserCacheDir()/se/run`. Files mode 0600, folder 0700. The standing file is written to a temporary name and renamed. | SP1 answer 2. | A Unix socket (HUB1 D2): a random loopback port with the address in the standing file gives the same result on both systems, and SP1 measured it. |
| H3 | The server listens on 127.0.0.1 with a random port. | Nothing listens beyond the machine; no port collides (HUB1 D2, SP1 answer 2). | A fixed port. |
| H4 | One account per workspace. `CustomClientAuthentication` maps a token to its account at connect time. The daemon answers `hub.register` in an admin account: a workspace in, its token out. | SP1 finding "accounts at run time": a static list cannot take a new workspace without a reload. | A static account list with reloads. |
| H5 | The hub keeps the token book `workspaces.json` (workspace to token, 0600) in the runtime folder. It reads the book at start. `Start` asks the hub for the workspace's token; the hub makes a token of 32 random bytes the first time. | SP1 finding "registrations after a restart". One place outside every repository, so no project gets a new file (Q17.b). | The token in the project's local state (HUB1 D3): a second copy that can drift from the hub's book, and one more file in the project. |
| H6 | Children inherit the token as `SE_WORKSPACE_TOKEN` (HUB1 D3). `Join` reads it. With no token, or a token the hub does not know, `Join` gives a `*msg.Refusal`. | HUB1 G2 and the card's test. | The probe's name `SE_HUB_TOKEN`: the design input names the variable. |
| H7 | No JetStream. | SP1 answer 3. | JetStream now. |
| H8 | The start waits with `ReadyForConnections(1 ms)` in a loop with a 200 µs pause. | SP1 finding "start wait": 1.2 ms against 26.5 ms. | `ReadyForConnections(10 s)` as quackitect. |
| H9 | A client whose hub is gone calls `Start` or `Join` again. Both re-read the standing file and start a new hub when none answers. | SP1 finding "clients after a restart". | NATS reconnect: the new hub has a new port. |
| H10 | The daemon stops after 30 minutes without clients and removes its standing file. | HUB1 D1. | No idle stop: a daemon per login would stay forever. |
| H11 | The start logic depends on a small `Machine` port: standing file, claim, spawn, dial. The real machine is the door (`real.go`, `daemon.go`, detach files). A fake machine runs a hub in memory. | Memory first: the decisions of the start run in memory; only the door suite starts a real server. | Tests that start a NATS server in the work tests. |
| H12 | `se hub` is caught in `cmd/se` before `app.Run`. It is not in the tool registry. | The daemon is not a tool of a person or an agent. `se hub status` and `stop` (HUB1 example) belong to the registry (RG1). | A registry entry now: RG1 owns the registry. |
| H13 | The `Conn` of this package has `Publish`, `Subscribe`, `Request`, `Flush` and `Close` on raw bytes. | HUB1.2 builds the port on messages over it. | The port of HUB1 D4 now: it belongs to HUB1.2. |

## Ports and message types

- `Machine` (new, inside the hub door): `Standing`, `Claim`, `Release`, `Spawn`, `Dial`.
- `sio.Clock` for the waits (the fake moves its time).
- `msg.Refusal` of MSG1.1 for each refusal. No message type goes on the wire in this package.

## Tests

One contract suite runs against the fake machine always and against the real machine with `SE_REAL=1` (the pattern
of `internal/io/clock`).

- T1 `first start spawns the hub`: with no standing file, `Start` claims, spawns once and connects.
- T2 `a second se joins` (the card): a second `Start` spawns nothing and joins the same hub. Both exchange a
  message.
- T3 `a program without the token is refused` (the card): `Join` with no `SE_WORKSPACE_TOKEN` gives a refusal with
  cause, expectation and remedy. A token the hub does not know is refused too.
- T4 `a child with the token joins`: `Join` with the token of `Start` exchanges a message with the starter.
- T5 `workspaces do not see each other`.
- T6 `the hub outlives its starter`: the starter closes; a later `Join` still finds the hub.
- T7 `a dead hub is replaced`: the hub is killed; the next `Start` spawns a new hub; the old token still joins.

Tests in memory only:

- T8 `TestClaimHeldWaits`: a fresh claim of another caller makes `Start` wait, not spawn. A stale claim is taken.
- T9 `TestStartGivesUp`: a daemon that writes no standing file gives a refusal after 2 s of the fake clock.
- T10 `TestDir`: the runtime folder per environment and system.
- T11 `TestBook`: the book makes a token once, gives the same token again, and refuses a bad ask.

Door suite only (`SE_REAL=1`):

- T12 `TestRealDaemonLeadsItsOwnSession` (Unix): the spawned daemon leads a session of its own (port of quackitect's
  detach contract test).
- T13 `TestRealIdleStop`: a daemon with a short idle time stops and removes its standing file.
- T14 `TestRealFilesArePrivate` (Unix): the standing file and the book have mode 0600.
- T15 `TestRealHubOutlivesItsStarter`: a starter process starts the hub and ends; a program then joins.
- T16 `TestRealClaimIsExclusive`: a second claim is refused; a claim older than 5 s is taken.

## Red

All functions were stubs that returned `not implemented` (`Start`, `Join`, `Dir`, the book, the real machine and
`Serve`). The fake machine was built first, because it is the test double. Each test failed for its own reason:

- T1 to T7 on the fake (`TestFake/...`) and on the real machine (`SE_REAL=1`, `TestReal/...`):
  `contract_test.go:31: Start: not implemented` (the same line, from each case's first `Start`).
- T8 `TestClaimHeldWaits`: `Start: not implemented` and `want a refusal, got not implemented`.
- T9 `TestStartGivesUp`: `want a refusal that names the 2 s wait, got not implemented`.
- T10 `TestDir`: `set by SE_HUB_DIR: "", want "/tmp/h"` (one line per case).
- T11 `TestBook`: `first ask: , changed false`.
- T12, T14 `TestRealDaemonLeadsItsOwnSession`, `TestRealFilesArePrivate`: `Start: not implemented`.
- T13 `TestRealIdleStop`: `Start: not implemented`.
- T15 `TestRealHubOutlivesItsStarter` (added in red, see Output): `the starter: exit status 1`, inner `not implemented`.
- T16 `TestRealClaimIsExclusive` (added in red): `first claim: false, not implemented`.

A mutation check after green: with the hub's token check off (an unknown token joins a common account), the card's
test fails on both machines with `unknown token: joined`.

## Design output

**Built.** `se/internal/hub/`:

- `start.go`: `Start`, `Join`, `Dir`, the `Machine` and `Conn` ports, `Standing`, the refusals. `Start` makes sure a
  hub answers (claim, spawn, wait), asks `hub.register` for the workspace's token, and connects with it.
- `book.go`: the token book and the answer to `hub.register` (a `msg.Reply`).
- `fake.go`: `Fake`, a machine with a hub in memory. It keeps accounts apart and keeps its book across a killed hub.
  Other packages can use it (HUB1.2).
- `real.go`: `Real` (standing file, claim, spawn, dial over NATS) and `ForSE`, the machine of the se binary.
- `daemon.go`: `Serve`, the daemon: embedded NATS server on 127.0.0.1 with a random port, per-token accounts,
  `hub.register` in the admin account, the book, the standing file, the idle stop.
- `detach_unix.go`, `detach_windows.go`: the detach of quackitect, ported.
- Tests: `contract_test.go` (the suite T1 to T7 on both machines), `start_test.go` (T8 to T11, in memory),
  `real_test.go` and `real_os_test.go` (the door suite, `SE_REAL=1`).

`se/cmd/se/main.go` runs the daemon for `se hub` (H12). `se/go.mod` takes `nats-server/v2` v2.11.9 and `nats.go`
v1.45.0, the versions of SP1 and quackitect.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `SE_REAL=1 go test ./internal/hub/` passes, also with
`-race` five times. `GOOS=windows go vet` and `go build` pass for the hub and `cmd/se`.

**Differences from the design input.**

- H5 keeps the token in the hub's book, not in the project's local state (HUB1 D3).
- The token check is on the real NATS server. The fake copies it. Q2's times are not tested here: they are timed
  tests of the overhaul tier. A run of `se hub` with the stripped binary gives +12.8 MB, as SP1 measured.
- Two door tests came in during red: T15 (a separate starter process ends, then a program joins) and T16 (the claim
  file is exclusive and a stale one is taken).
- C44 use 9 forbids build tags in tests outside the OS door. The tests of the hub use two helpers instead
  (`leadsSession`, `modesHold`), which the build-tagged detach files give.
- Nothing calls `Start` yet. HUB1.2 wires the hub into the elements and `app.Run`.

**Findings for later packages.**

- HUB1.2: build the message port on `Conn`. A client must call `Start` or `Join` again when its connection closes
  (H9); `Conn` has no closed signal yet. The fake hub delivers at once and takes no wildcard subject.
- HUB1.2: `Join` gives a `*msg.Refusal`. Print it with the Q5 form of the command line.
- RG1: `se hub status` and `se hub stop` (HUB1 example) need a registry entry. `se hub` itself is caught in
  `cmd/se`.
- Threat model (SP1): the token keeps workspaces apart against mistakes. Any process of the same user can read the
  standing file and its admin token.
- Q17.b: the hub writes only in its runtime folder, outside every repository. Its removal is the removal of that
  folder.

## Open

1. **Windows is not run.** The Windows detach (`detach_windows.go`) is ported and builds, but no test ran on
   Windows. quackitect's Windows contract test (a tree kill leaves the daemon standing) is not ported: it needs a
   build tag, which C44 use 9 forbids outside the OS door. Question: may the hub's door suite have a Windows-only
   test file, or must the OS door give a detached start?
2. **Detach outside the OS door.** CR-12 M1 says every module starts processes through the OS door. The OS door
   (C44) has no detached start, so the hub keeps quackitect's detach code. Question: add a detached start to C44?
3. **Token in the hub's book, not in the project (H5).** Question: is the hub's book in the runtime folder the
   right home? On Linux `$XDG_RUNTIME_DIR` is cleared at logout. The workspace then gets a new token, which is
   harmless because its programs end too.
4. **Idle stop of 30 minutes (H10)** is the design input's number with its star. It is not measured.
