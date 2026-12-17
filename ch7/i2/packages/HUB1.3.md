---
id: HUB1.3
title: Hub off for the benchmark
group: HUB1
serves: [F55.e, Q18]
in: [HUB1.2]
where: [se/internal/hub/static.go]
---
# HUB1.3 Hub off for the benchmark

## What the package does

It gives a switch that turns the hub off (DEC17, CR-17). With the hub off, `se` starts no hub daemon and connects to
none. The bus of HUB1.2 then runs on a static router: a `Conn` inside the process that gives each message to the
subscribers of its subject in the same process. The port, the wiring checks, the defaults, the stamps and the
refusals stay the code of HUB1.2. Only the transport changes. The benchmark (BM1.3) sets the switch for its second
run of the same tasks.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The switch is the environment variable `SE_HUB_OFF=1`. Any other value, or no value, keeps the hub on. | The benchmark harness sets an environment for each run (F55.b: same tasks, same harness). The switch is an experiment that goes away after the benchmark unless it pays off (prelim plan, CR-17). An environment variable costs no setting, no manifest entry and no help text. | A setting in `se.toml`: the settings element does not exist yet, and a person must not switch the hub off by accident in a project. `SE_HUB` (the SP1 probe's name): the probe used it for the hub's address, so the same name with another meaning confuses. |
| S2 | The static router is a `Conn` (HUB1.1 H13). `OpenStatic` builds the bus of HUB1.2 on it with `NewBus`. | One bus, two transports: hub on and hub off then run the same port code, so the same suite tests both. The plan says "reuses the in-memory fake". | A second port implementation with direct Go calls: a second copy of the wiring checks and the stamps, which can drift. |
| S3 | One router per process. `main` makes it and gives it to every bus in `Options.Static` (first built as `InProcess()`, see Output). All buses of one process share it, so a value written through one lazy hub is read through another (`sio.IO.At` builds a lazy hub per folder). The workspace is in the subject, so workspaces stay apart. | DEC17: "the subjects resolve at start to direct calls inside the process". | A router per bus: two buses in one `se` call would not see each other. |
| S4 | Delivery is synchronous, as in the fake machine. `Request` runs the responder in a goroutine and gives up after the timeout, as NATS does. | A hung responder must not hang `se` for ever. | No timeout (the fake machine ignores it): fine for tests, wrong for a real run. |
| S5 | `Close` of a connection removes its subscriptions. A value whose writer closed reads as its default again. | HUB1.2 R2: a value lives in its writer. With a hub, a closed connection loses its subscriptions too. | Keep them, as the fake machine does: a closed writer would still answer reads. |
| S6 | A bus on the static router gives its programs `SE_HUB_OFF=1` and `SE_WORKSPACE`, and no token. A started program then runs with the hub off too, in a router of its own. | The benchmark run must not start a hub through a child. | Give a child no hub variables: it would start the daemon. |
| S7 | The element suites run both ways without a copy: `fakehub.New` takes the static router when `SE_HUB_OFF=1`. `TestElementSuitesHubOff` in `fakehub` runs `go test` of the element packages once more with `SE_HUB_OFF=1`. It is skipped with `-short`. | The card's test: "hub on and hub off pass the same contract suite". The element suites stay as they are. | A copy of each suite; a `TestMain` in every element package that runs the tests twice (`testing.M.Run` once per process is the supported use). |

## Ports and message types

- Gives `Static` (`NewStatic`, `Conn`), `OpenStatic`, `Off`, `OffEnv`, `Options.Static`.
- Uses `Conn` (HUB1.1), `Bus`, `NewBus`, `Contracts`, `Options` (HUB1.2), `sio.Clock`.
- No message type of its own.

## Tests

- S-B1 to S-B10 `TestBusStatic`: the bus suite of HUB1.2 (B1 to B10), run on the static router. `busSuite` gets a
  third machine kind; no case is copied.
- S11 `TestOff`: `SE_HUB_OFF=1` is off; no value, `0` and `yes` are on.
- S12 `TestStaticOneProcess`: two buses on one router read each other's values; two routers do not.
- S13 `TestStaticCloseDropsValues`: after the writer's bus closes, a reader gets the default, not provided.
- S14 `TestStaticRequestTimeout`: a responder that hangs gives the caller a refusal after the wait.
- S15 `TestStaticChildEnv`: the bus gives `SE_HUB_OFF=1` and the workspace, and no token.
- S16 `TestOpenSEOff`: with `SE_HUB_OFF=1`, `OpenSE` spawns no hub on the machine and gives a static bus.
- S17 `TestFakeHubOff` (fakehub): with `SE_HUB_OFF=1`, the fake hub routes on a static router; F1 to F9 pass.
- S18 `TestElementSuitesHubOff` (fakehub): the suites of log, items, vc, programs, registry, cli and mcp pass with
  `SE_HUB_OFF=1`.
- S19 `TestHubOffStartsNoHub` (`cmd/se`, added during the build): with `SE_HUB_OFF=1`, `se`'s modules open a port,
  the hub's runtime folder stays empty, and a second lazy hub of `At` reads the first one's value.

## Red

The tests ran first against stubs: `Off` gave false, `OpenStatic` gave "not built", `OpenSE` ignored the switch,
and the fake hub's `Routing` gave "hub".

- S-B1 to S-B10 `TestBusStatic/...`: `route_test.go: Open: not built`, from each case's first `OpenStatic`. One line
  for ten cases, as in HUB1.2. The mutation checks below show that the cases fail for their own reasons.
- S11 `TestOff`: `SE_HUB_OFF="1": off false, want true`.
- S12 to S15: `static_test.go: OpenStatic: not built`.
- S16 `TestOpenSEOff`: `hub off: 1 spawns, workspace "brake-rig-28e790a3"`, then `hub off: child env
  map[SE_WORKSPACE:… SE_WORKSPACE_TOKEN:…]`.
- S17 `TestFakeHubOff`: `the fake hub with SE_HUB_OFF=1 routes on "hub", want static`.
- S18 `TestElementSuitesHubOff` passed in red. The element suites passed because the fake hub ignored the switch.
  It can only fail when the static router breaks a suite: see mutation M2.
- S19 was written after green. With `At` given a new router per folder (mutation), it fails with `a second lazy hub
  of the process: {… Provided:false …}; want the value`.

`TestNoGlobalState` (`cmd/se`) failed once during the build: the first build kept the process's router in a
package variable (`InProcess`). Now `main` makes the router and gives it to every bus in `Options.Static`.

Mutation checks after green, one at a time:

- M1 `Close` keeps the connection's subscriptions: S13 fails (`after the writer closed: {… Provided:true …}`).
- M2 `Request` finds no responder: `TestBusStatic` B2, B4, B6, B7, B8 fail, and S18 fails (the element suites of
  cli, items, log, mcp and programs fail with the hub off).
- M3 `Request` ignores the timeout: S14 fails (`the call hangs with its responder`).

## Design output

**Built.**

- `se/internal/hub/static.go`: `OffEnv`, `Off`, the router `Static` (`NewStatic`, `Conn`) and `OpenStatic`.
- `se/internal/hub/route.go`: `Options.Static`; a bus on the static router gives its programs `SE_HUB_OFF=1` and
  `SE_WORKSPACE` (S6); `OpenSE` honours the switch and needs no machine when the hub is off.
- `se/internal/hub/fakehub/fakehub.go`: with `SE_HUB_OFF=1`, the fake hub runs its bus on a static router;
  `Routing` says which.
- `se/cmd/se/main.go`: one router per process, given to every lazy hub; with the hub off, `se` does not touch the
  hub's runtime folder.
- Tests: `static_test.go` (S-B1 to S16), `fakehub/off_test.go` (S17, S18), `cmd/se/main_test.go` (S19). The bus
  suite of HUB1.2 gets a third machine kind in `contract_test.go` and `openBus`; no case is copied.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `SE_HUB_OFF=1 go test ./...`
passes: every suite of the module runs with the hub off. `SE_REAL=1 go test -race ./internal/hub/...` passes.
`GOOS=windows go build ./...` passes.

**The switch (the card's question).** An environment variable, `SE_HUB_OFF=1` (S1). The benchmark harness sets it
for the hub-off run (BM1.3). No setting: the settings element does not exist, and the switch is an experiment
that goes away after the benchmark unless it pays off (CR-17).

**Differences from the design input.**

- S3 first had a package variable for the process's router. The repository forbids global state
  (`TestNoGlobalState`), so `main` makes the router and passes it in `Options.Static`.
- S7: the element suites on the fake hub are cli, items, log, mcp and programs, and after the last merge also
  `checks/designinput` (DI1), which S18 found with no change. vc and registry have no suite on
  the fake hub; their suites do not use the hub, so they run the same both ways. S18 finds the packages with
  `go list` (every package whose tests import `fakehub`), so a later element suite joins without a change here.
- HUB1.1's start-and-join suite (T1 to T7) does not apply with the hub off: there is no hub to start or join.
  "The same contract suite" is therefore HUB1.2's bus suite and the element suites.

**Findings for later packages.**

- **Long-lived responders (the cross-package question of LOG1.1, IT1.1 and IT1.3 Open).** Static routing makes the
  question smaller, not gone. With the hub off, a responder must live in the process of its caller: the `se` call
  itself must start every responder it calls (Log, Items) on its bus before the first call. That is easy, because
  all instances share one router and one process. The question "which process hosts the responders" then has one
  answer: the caller's own. But each short `se hook` call is its own process with its own router. A value or a
  responder of one call is gone at the next, and a worker that `se` starts cannot reach its parent. With the hub
  on, a long-lived host (the daemon, or the agent's long-lived `se` process) is still needed. Proposal for the
  person: one function in `app` (for example `app.Serve(bus)`) starts every responder element of the wiring on a
  bus. With the hub off, each `se` call runs it; with the hub on, the daemon or one long-lived `se` process runs it.
  Then the hub-off run of the benchmark and the hub-on run use the same host code.
- **No cross-process messages with the hub off.** DEC17 says the hook client then "reaches the daemon directly".
  No package builds that path. A benchmark task that needs a worker to talk to the session will behave differently
  with the hub off. BM1.3 should record which tasks use more than one process.
- **Delivery is synchronous** on the static router (as on the fake machine): a watcher runs inside the writer's
  `Write`. A watcher that writes back on the same name in its callback would recurse. NATS delivers on another
  goroutine. No element does this today.
- **`TestElementSuitesHubOff` runs `go test`** inside `go test ./...`. It adds about 3 s and needs the `go` command
  and the module cache. It is skipped with `-short` and in the hub-off run itself.

## Open

1. **The switch is an environment variable (S1).** Provisional decision. Question for the person: is an
   environment variable right for the benchmark, or must a person also see the switch in `se.toml` (DEC17
   "can be switched off")?
2. **Who hosts the long-lived responders.** See the first finding. Question: does one `app.Serve` start every
   responder, run per call with the hub off and by the daemon with the hub on?
3. **The hook client to the daemon directly (DEC17).** Not built: with the hub off, nothing crosses a process.
   Question: does the benchmark's hub-off run need that path, or is a single process per task enough to compare?
