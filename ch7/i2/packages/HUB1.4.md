---
id: HUB1.4
title: Activation
group: HUB1
serves: [DEC-U41]
in: [HUB1.2, HUB1.3, LOG1.1, IT1.1, IT1.3, CL1, MF1.1]
where: [se/internal/host/, se/internal/hub/activate.go, se/cmd/se/main.go]
---
# HUB1.4 Activation

The card is DEC-U41 in `ch5/i2/records.md`. `ch6/i2/packages.yaml` has no HUB1.4 card yet (see Open 5).

## For the person:

You bless these points. Each is what you will see on your machine.

1. **One more background process per project.** Beside the machine's one `se hub`, each project that uses SE gets
   one `se host` process. It starts on the first call that needs Log, Items, the clock, Help or version control.
   It has no window and no terminal. It runs in the project's top folder.
2. **It stops by itself.** The host stops after 10 minutes with no request. The hub then stops 30 minutes later,
   as today. Nothing stays after that. A computer restart leaves nothing running.
3. **The first call waits.** The first call after the host stopped waits for the host to start: about 50 ms
   typically. When Items must build its index from nothing, the first call can wait some seconds on a large
   project (SP10 estimates 3 s for 50,000 items). The wait limit for that first call is 15 s, then the call is
   refused with cause and remedy.
4. **What survives a stop.** The host saves the last value of each value it writes (for example the findings of
   Items) to the state folder, outside the repository, in `<state>/se/<project>/host/values.json`. At the next start
   it loads them, so a reader sees the last findings again, not an empty default. Log files and the Items index are
   already saved as files. Lost at a stop: answers to calls that were not yet sent, and values that short `se` calls
   wrote (they die with their call, as today).
5. **With the hub off (`SE_HUB_OFF=1`, the benchmark only)** no host process starts. The `se` call starts the same
   elements inside itself on first use, and saves the same values when it ends.
6. **Programs are not hosted yet.** `programs/run` (a test run started for the checks) stays outside the host. A
   program run from a background process would have no terminal and the wrong environment (Open 2).

## What the package does

It makes the libraries of the night (Log, Items, the clock, Help, version control) answer on the hub without a
person or a long-lived session. The hub stays a plain router with no logic. A call or a read that finds no
responder starts one host process for the workspace and tries again. The host knows every hosted element at once,
from the manifests and the wiring. It answers for all of them, and it starts an element only at that element's first
request. It saves its values and stops when idle. With the hub off, the same host code runs inside the `se` call.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | A manifest gets one optional field: `host: on-first-use`. New manifests for `log`, `items`, `clock` and `vc` hold only `element` and `host`; `help.yaml` gets the field. The host's table of start functions (Go, in `se/internal/host`) must match the manifests; a test checks both ways. | DEC-U41: "the manifests make every element known at once". The wiring already gives each element's names; the manifest only says that the host runs it. | A new list in the hub (logic in the hub, DEC-U41). A list only in Go code (not visible to Help and the registry). |
| A2 | The host is the command `se host`, caught in `cmd/se` before `app.Run`, as `se hub` is (HUB1.1 H12). It is not a tool in the registry. | The host is not a tool of a person or an agent. One binary. | A second binary: one more thing to install. |
| A3 | One host per workspace. The caller that activates takes the claim `host-<workspace>.starting` in the hub's runtime folder (O_EXCL, stale after 5 s), as the hub's start does. A new host first asks `se.<workspace>.host.ping`; when another host answers, it exits at once. | Two hosts would be two responders for one name and split the requests (HUB1.2 R4). The claim stops most races; the ping stops the rest. | A lock file held for the host's life: a crash on Windows can leave it locked. |
| A4 | At start the host opens one port per hosted element and subscribes to all their requests and all reads of their values. A request to an element that has not started makes the host start it, then answers. The host gives the element a port that keeps its `Answer` handlers in the host's table, so there is one subscription per name. | "Responders known early, started on first use" (DEC-U41). After the host runs, no caller sees "no responders" for a hosted name. | Start all elements at host start: Items' cold build would delay every first call, also a Log append. |
| A5 | The caller side is a hook in the bus: `Options.Activate`. `Call` and `Read` call it once when the hub says "no responders" for a name whose lead is hosted, then try once again. `main` sets the hook: spawn `se host` detached (HUB1.1's `detached`), wait up to 2 s for the ping, then send. The retried call waits up to 15 s. | The bus of HUB1.2 has the only place that sees "no responders". The hook keeps the spawn out of the routing code and out of tests (a fake hook). | Activate in each element's caller code: every caller repeats it. Activate in the hub daemon: logic in the hub. |
| A6 | A read of a non-hosted value with no writer stays as today: the default, not provided, and no activation. | Values of short `se` calls (for example `session/events`) have no host to start. | Activate on every read: a spawn for a value that no host writes. |
| A7 | The host stops after 10 minutes with no request and no read. Clock writes do not count. Before it stops, it writes `values.json`. | The hub counts the host as a client; the host must stop first, else the hub never stops (HUB1.1 H10). 10 minutes covers a pause in a session. | The hub's 30 minutes: hub and host would stay together for 60 minutes. |
| A8 | `values.json` holds, per value name, the last messages written with their stamps, and a format version. It is written whole (temp file, rename) through `statedir` (IT1.1 I8). At an element's start the host writes the saved values on the element's port first; then the element starts and may overwrite them. A broken or old file is ignored and logged. | DEC-U41: "saves its values to the state folder on idle exit". Restored values keep their old stamp, so a reader sees their age. | JetStream key-value (HUB1.1 H7). A save after each write: more disk writes for no gain while the host runs. |
| A9 | A signal (Ctrl-C, logout) stops the host as an idle stop does: it saves, then exits. A crash loses the values since the last start. | A stop by the system is normal; a crash is not. | A save per write (A8). |
| A10 | With `SE_HUB_OFF=1`, `main` gives the bus an `Activate` hook that starts the host code on the process's static router, in a goroutine of the `se` call. `app.Run` stops it at the end, and the stop saves `values.json`. | DEC-U41: "the same activation inside the se call". One host code for both runs of the benchmark (HUB1.3 finding). | No host with the hub off: Log and Items would not answer in the benchmark's hub-off run. |
| A11 | The host joins with the workspace token and `SE_WORKSPACE` that the caller gives (HUB1.2 `ChildEnv`). Its working folder is the project's top folder. Its asks go as actor `agent`, session `se`, as IT1.1 I10. | Items and vc need the repository; the token proves the workspace. | A host per machine: one process would mix repositories. |
| A12 | The hosted set is `log` (`log/append`, `log/read`, `notes/local`), `items` (`items/get`, `items/put`; writes `findings/items`), `clock` (writes `clock/minute`), `help` (`help/ask`) and `vc` (`vc/read`, `vc/write`, with a port adapter around `vc.Serve`). `programs` is not hosted (For the person, 6). | Those are the elements the night built with a responder or a writer. Items needs `vc/read` at its start (IT1.1 finding). | Host every instance of the wiring: most have no code yet. |
| A13 | The host records each element start with `log/append` (kind `operation`, text `host: started <element> in <ms> ms`), and its own start and stop. | The person can see in the log why a first call was slow. | No log: a slow first call has no explanation. |

## Ports and message types

- Uses `sio.HubPort` and the bus of HUB1.2 (`Options.Activate` is new), the static router of HUB1.3, the `Machine`
  claim and `detached` spawn of HUB1.1, `statedir` (IT1.1), the manifests (MF1.1), `sio.Clock` for the idle stop.
- Answers the names of A12 through the elements' own `Serve` functions; answers `se.<workspace>.host.ping` (a hub
  subject outside `contracts.json`, like `hub.register`).
- Message types: those of the hosted elements; `msg.Refusal` for each refusal. No new message type.
- Not called, so not built: `programs/run`, `host/issues`, `items/query`, `items/changed` (no responder or writer
  exists yet).

## Tests

All in memory on the fake machine, the fake clock and `statedir.Fake`, unless marked door.

- H1 `TestManifestsMatchHost`: each manifest with `host: on-first-use` has a start function, and each start function
  has such a manifest. A wrong value of `host` is refused by the manifest loader.
- H2 `TestFirstCallActivates`: a call to `log/append` with no responder calls `Activate` once, then is answered.
- H3 `TestHostKnowsAllAtOnce`: after the host starts, a call to each hosted name finds a responder; no element has
  started yet.
- H4 `TestStartOnFirstUse`: the first `items/get` starts Items (and `vc` through its `vc/read`); Log stays not
  started until its first call. Each start is logged (A13).
- H5 `TestOneHostPerWorkspace`: two activating callers spawn one host; a second host that finds a ping exits.
  Two workspaces get two hosts.
- H6 `TestNonHostedReadDoesNotActivate`: a read of `session/events` gives the default and no spawn.
- H7 `TestIdleStopSaves`: after 10 fake minutes with no ask, the host writes `values.json` and stops. A clock write
  does not reset the idle time; an ask does.
- H8 `TestRestartLoadsValues`: a new host restores `findings/items` with its old stamp before Items writes again.
  A broken `values.json` is ignored and logged.
- H9 `TestActivationTimeout`: a host that never answers the ping gives the caller a Q5 refusal after 2 s.
- H10 `TestHubOffActivatesInProcess`: with `SE_HUB_OFF=1`, a call to `log/append` starts the host code in the
  process, spawns nothing and leaves the hub's runtime folder empty; `app.Run`'s end saves `values.json`.
- H11 `TestSignalStopSaves`: a stop signal saves as an idle stop does.
- H12 (door, `SE_REAL=1`) `TestRealHostActivation`: the real `se` binary, a real hub; the first `log/append`
  spawns `se host`, a second call finds it, and the host stops after a short idle time set by the test.

The element suites on the fake hub stay as they are: they start their element themselves and need no host.

## Open

1. **The idle times (A7).** 10 minutes for the host, 30 for the hub. Provisional. Question: is 10 minutes right for
   a pause in a session?
2. **Programs in the host (A12).** Not hosted. A program needs a terminal and the caller's environment. Question:
   does `programs/run` stay in the caller, or does PR1's runner move to the host with its own output files?
3. **Help in the host.** Help reads `registry/manifests` and `settings/effective`. With no writer of them running,
   Help gets the defaults (the embedded manifests). That is right today; it changes when RG1 and ST1 write them.
4. **"After the guard chain" (DEC-U41).** PS3 (guard verdicts) is not built. This package does not host `guard/check`.
   When PS3.1 is built, the guard element joins the host with one manifest line and one start function.
5. **No card in `ch6/i2/packages.yaml`.** This file takes DEC-U41 as the card. `where`, `in` and `test` above are my
   proposal. The integrator adds the card; I do not change chapter 6 files.
