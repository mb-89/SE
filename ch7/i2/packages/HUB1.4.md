---
id: HUB1.4
title: Module supervisor
group: HUB1
serves: [DEC-U46, DEC-U41]
in: [HUB1.3]
where: [se/internal/hub/supervise.go, se/internal/hub/daemon.go, se/internal/hub/job_windows.go, se/internal/module/, se/internal/io/osdoor/, se/cmd/se/main.go]
---
# HUB1.4 Module supervisor

Bottom line: the hub starts, reaches and stops module processes, one per module version per machine. A second hub
or a second module copy cannot start. It moves no element yet. The old card ("elements inside
the hub process") is too big for one issue (DEC-U43) and was written for WebAssembly (DEC-U44, now replaced by
DEC-U46). "Proposed split" at the end gives six packages; this file is the first.

## For the person:

1. A module is the `se` binary itself, started as `se module <name>`. Its version is the hash of that binary. Two
   projects on two SE builds run two versions side by side; projects on one build share one process.
2. The hub is in the path of every request to a module. It adds about 0.1 ms per ask (bench2 part 8) and gives the
   place for pure-function inputs and outputs later. Rejected: workspaces that import module services directly.
3. The hub answers a first request at once: after 200 ms of start it says "`<module>` is starting, ask again in
   N s". A module with no request for 5 minutes stops.
4. A module that dies while it answers gives that caller a refusal at once, not a 5 s timeout. After three faults in
   one minute, the hub answers "broken" for one minute.
5. Module code is pure (DEC-U46, "Pure code over a state set"). The hub keys a process by module and version
   only, never by workspace or data. Each workspace's state set is bound per request in HUB1.5.
6. Risk: the OS lock and the Windows job object are built but not run on Windows here.

## What the package does

- The hub daemon takes an OS lock before it opens its port, so only one hub runs per machine.
- At register, a workspace names the `se` binary of its build. The hub keys module versions by that binary's hash.
- For each module name of a workspace's build, the hub answers in that workspace's account and forwards the request
  to the module version's process. It starts the process on the first request.
- The module process locks its version, joins the hub, says hello with a protocol version, and serves its names as a
  NATS micro service. It exits when its connection closes.
- The hub stops idle modules, limits restarts, and on Windows puts each module in a job object.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The hub daemon takes a non-blocking OS lock on `hub.lock` in the runtime folder before it opens its port. If the lock is held, it exits with code 4 and the text "another hub runs". The O_EXCL start claim stays, only to let callers wait for one start. | DEC-U46, R27. Today a start slower than the 5 s `claimStale` can make a second hub. The OS frees the lock on any exit, so it is never stale. | A longer stale time: it only moves the race. |
| S2 | `osdoor` gets `TryLock(path) (unlock func(), held bool, err error)`: `flock` with `LOCK_NB` on Unix, `LockFileEx` with `LOCKFILE_FAIL_IMMEDIATELY` on Windows, beside the waiting `Lock`. The hub and the module use it. | Port of bench2 part 9 (10 starts at once, 1 copy in 30 of 30 rounds). Reuse the existing `Lock`. | A lock in the hub only: two hubs that race could still start two copies. |
| S3 | A module is the `se` binary with the subcommand `se module <name>`. The module version is the SHA-256 of the binary file. The hub computes it once per path, size and modification time. | No binary is added (bench: one element process is 5.9 MB). The hash also separates editable builds that share one commit. | The VCS revision of the build info: editable builds share it. One binary per module: more install steps (DEC-U11). |
| S4 | `hub.register` carries `exe`, the path of the workspace's `se` binary. The token book keeps it. A new register with another `exe` moves the workspace to the new version for later requests. | R4 and DEC-U11: each workspace runs its own build. | One version per machine. |
| S5 | The hub learns a version's module names by running `<exe> module -names` once per version and per hub life. The output is JSON: module, names, protocol. | The hub's own embedded wiring can differ from the workspace's build. One short run per version is cheap. | The hub's embedded contracts: wrong for another build (R4). |
| S6 | One account per module version, `MOD_<module>_<12 hex of version>`. Only the hub and the module connect to it, each with a token that the hub makes at start and gives the child in `SE_MODULE_TOKEN`. A module account imports and exports nothing. | The module can reach no workspace account. The hub is the only path (bench2 part 8). | Workspace imports with `share: true` (bench2 parts 1 to 5): a module could read any workspace of its version. |
| S7 | The hub keeps one in-process connection per registered workspace account. It subscribes to the request subject of each module name of that workspace's build. It forwards each request to `mod.<workspace>.<name>` in the module account and passes the answer back. | The workspace in the subject is set by the hub, not by the caller. The fake `Conn` needs no headers. | Headers: the in-memory fakes do not carry them. |
| S8 | The module serves `mod.*.<name>` for each of its names as endpoints of one NATS micro service `se-<module>`. The service version is the module version. | DEC-U46 and the outside survey: micro gives ping, info and stats for free. | Plain subscriptions: no info or stats. |
| S9 | Start handshake: the child first takes `<module>@<version>.lock` (S2), else it exits with code 4. Then it connects, adds its micro service, and publishes `hub.hello` with `protocol`, `module`, `version`, `names` and `pid`. A child with another protocol gets a stop and a refusal "module protocol P, hub protocol Q", with the remedy "run RUNME setup again". | The go-plugin pattern from the survey. A version mix after an install shows with cause and remedy. | No check: a silent mismatch. |
| S10 | Before a start, the hub pings the micro service. If it answers, the hub starts nothing. A child that exits with code 4 is not a fault; the hub pings again. | The lock is the guarantee; the ping saves a process start (hub Pugh, "No second copy"). | |
| S11 | A first request to a version that does not run starts it and waits up to 200 ms of clock time for the hello. After that it gets the Q5 refusal "`<module>` is starting, ask again in N s". N is the version's last start time rounded up, else 1. Requests that come during the start wait or get the same refusal. | DEC-U41, R11: the hub answers at once. Measured start: 4 to 5 ms on Linux. | Wait for the end of the start: a slow Windows start would block a hook. |
| S12 | The hub tracks the requests it forwarded and that are not answered. When a module's connection closes, each of them gets the Q5 refusal "`<module>` stopped while it answered; ask again". | Bench finding 3: with NATS core, the caller waits its full 5 s timeout. The hub in the path removes that wait. | Leave it to the caller's timeout. |
| S13 | An exit the hub did not ask for is a fault. Three faults within one minute make the version "broken" for one minute. Each request then gets a refusal with the last exit text and a remedy. | OTP restart limits from the survey. It stops a crash loop. | Restart at once for ever. |
| S14 | A version with no request for 5 minutes gets a stop: the hub asks it to drain, and it exits. Module connections do not count as clients for the hub's own 30 minute idle stop; only workspace connections do. | DEC-U46: idle stop. Today `NumClients() > 1` would let a module keep the hub alive for ever. | Modules that never stop: memory for unused modules. |
| S15 | A module exits when its NATS connection closes (bench2: 0.5 ms after the hub ends). On Windows the hub also puts each child in a job object with `KILL_ON_JOB_CLOSE`. | DEC-U46. The job object covers a module that hangs before it connects. | `Pdeathsig` on Linux: it is tied to the thread that started the child, which Go does not fix. |
| S16 | The supervisor runs against a port `Procs` (start a child, kill it, wait for its exit code). The fake runs the module's main in a goroutine with a fake lock and fake exit codes. The real one is `os/exec` and lives in the door suite. | Tests run in memory, with no network (brief). | Real processes in the normal suite. |
| S17 | No element moves in this package. A test module `echo` (answers its ask, can crash or hang on request) exists only in tests. The real door test builds it into a test binary. | DEC-U43: one package per issue. Log moves in HUB1.9. | Log here: the package would not fit one issue. |
| S18 | The supervisor keys a process by module and version only. Nothing about a workspace or its data enters the key. The workspace travels with each request (S7); its state set joins it in HUB1.5. | DEC-U46: one process serves any number of state sets; a second process for other data must never start. | A process per workspace (option I): 34 against 13 processes for 3 workspaces. |

## Ports and message types

- Uses: `Conn`, `Machine`, `Serve` and the token book of HUB1.1; the strict decode of HUB1.2; `sio.Clock`; the
  `osdoor` lock. With the hub off (HUB1.3), a module name goes to the static router as today.
- New: `Machine` gains nothing; the supervisor takes `Procs`. `osdoor.TryLock`. The module side in
  `se/internal/module`: `Serve(conn, module, names, handle)`.
- Hub-internal messages: `hub.register` with `exe`; `hub.hello`. Neither is in `contracts.cue`; both are hub
  internals like today's `hub.register`.
- Message types to the caller: `msg.Refusal` for "starting", "stopped while it answered", "broken", "another hub
  runs" and a protocol mismatch. No change of `contracts.cue`.

## Tests

In memory, fake clock, fake `Procs`, no network:

- T1 `TestOneHubLock`: a second daemon on the same folder exits with "another hub runs", also when the start claim
  is older than 5 s.
- T2 `TestFirstRequestStartsModule`: the first ask of `echo/say` starts one process and is answered.
- T3 `TestStartingAnswersAtOnce`: a start held back gives "echo is starting, ask again in 1 s" after 200 ms of fake
  time.
- T4 `TestOneProcessPerVersion`: two workspaces on one `exe`, ten first asks at once, give one start, also when the two workspaces hold different data. A workspace on
  another `exe` gives a second process.
- T5 `TestSecondCopyExits`: a child whose lock is held exits with code 4. The hub counts no fault; the copy that runs
  answers.
- T6 `TestProtocolMismatch`: a child with protocol 2 is stopped; the ask gets cause and remedy.
- T7 `TestCrashAnswersInFlight`: the module dies during an ask; that ask gets "stopped while it answered" at once;
  the next ask starts it again.
- T8 `TestRestartLimit`: three faults within one minute give "broken"; after one more minute of fake time the next
  ask starts it.
- T9 `TestModuleIdleStop`: no ask for 5 minutes drains the module; the next ask starts it again.
- T10 `TestModulesKeepNoHubAlive`: with only module connections, the hub stops after its idle time.
- T11 `TestModuleReachesNoWorkspace`: from the module account, a publish to a workspace subject reaches nothing; a
  workspace client cannot publish to `mod.>`.
- T12 `TestNamesFromBuild`: two `exe` with different `-names` output route each workspace's names to its own
  version.
- T13 `TestRouterHasNoElements` (kept): the `hub` package imports no element package.

Door suite, `SE_REAL=1`, Linux here:

- D1 `TestRealOneCopy`: ten `module echo` starts at once leave one process; nine exit with code 4. After a kill, a
  new copy takes the lock at once.
- D2 `TestRealHubLock`: two `se hub` started at once leave one standing file and one process.
- D3 `TestRealModuleEndsWithHub`: a killed hub leaves no module process.
- D4 `TestRealMicroInfo`: `$SRV.INFO.se-echo` in the module account names the version and the endpoints.

## Time per request

The person finds about 0.3 ms per request a lot. The bench2 numbers (p50, 2 KB, Linux cloud container) split it so:

| Part | Cost | Source |
|---|---|---|
| Caller to the hub and back: one loopback TCP round trip, two goroutine wakeups, JSON | about 140 to 150 µs | bench, "element in the hub" |
| The hub to the module process and back: a second round trip | about 80 to 140 µs | bench, element process minus element in the hub |
| The hub reads the inputs from memory and forwards them | about 50 to 90 µs | bench2 part 8, pure function minus shared import |

The CPU work is small; the time goes to system calls and wakeups, two per hop. What would cut it:

1. **Fewer round trips per hook.** A hook that makes five asks pays five times. One batch ask with several names
   pays once. This gives the largest cut, and HUB1.6 can add it.
2. **Send the state set only when it changed.** The request carries the state set's id and a generation number. A
   module may keep a throwaway copy keyed by both (R23 allows caches keyed by workspace). Large state sets then cost
   nothing per ask.
3. **Callers inside the hub process.** A caller in the hub skips the first hop (in-process connection). It fits only
   callers that live in the hub, not the shell or a hook.
4. **Not worth it now:** a binary codec instead of JSON, since 2 KB costs a few µs. Unix sockets: the NATS server
   takes only TCP from clients.

For scale: 0.3 ms is about 0.6 % of the 50 ms hook budget. Nothing is measured on the reference machine.

## Open

1. **Windows is not run.** `LockFileEx` with fail-immediately and the job object build, but nothing runs them
   here. DEC-U46 lists this as open.
2. **Hash cost.** S3 hashes a binary of about 20 MB once per path, size and time. That is about 20 to 40 ms in the
   hub at the first register after a build, not per command. Not measured yet.
3. **Values stay where they are.** Until HUB1.5, values live in the process that writes them (HUB1.2). A module
   that writes a value loses it when it stops. No element is a module before HUB1.9, so nothing breaks.

## Proposed split

Six packages replace the card HUB1.4. The cards below are ready for `ch6/i2/packages.yaml`, group HUB1. Each one
needs only the packages before it.

```yaml
      HUB1.4: {title: Module supervisor, kind: enabler, serves: [DEC-U46, DEC-U41], in: [HUB1.3], do: "Start one process per module version on first request; lock out a second hub or copy.", out: module supervisor, where: [se/internal/hub/supervise.go, se/internal/module/, se/internal/io/osdoor/], test: "ten first asks start one process; a second copy or hub exits at its lock; a start answers starting after 200 ms; a crash answers its caller at once"}
      HUB1.5: {title: State sets and the process model, kind: enabler, serves: [DEC-U46], in: [HUB1.4], do: "Keep each module's state set per workspace in the hub; bind it to each request; save on idle stop.", out: state sets in the hub, where: [se/internal/hub/model.go, se/internal/module/], test: "one process serves two state sets with their own answers; a state set replaced between two asks gives the new answer from the same process; a module restarted between two asks answers the same; an idle hub saves values and the next one loads them"}
      HUB1.6: {title: Pure-function inputs and outputs, kind: enabler, serves: [DEC-U46, Q11.d], in: [HUB1.5, MF1.1], do: "Push declared inputs, timer ticks included; write declared outputs to values and files.", out: declared module inputs and outputs, where: [se/internal/hub/pure.go, se/internal/registry/manifest.go], test: "a module gets only its declared inputs; a declared 30 s tick arrives as an input from the clock port; a declared file output is written by the hub through the file door and excluded through the version-control door; an undeclared write is refused; no module can name another workspace"}
      HUB1.7: {title: Claims, kind: enabler, serves: [DEC-U46], in: [HUB1.4], do: "Count claims per resource id and claimer; drop a claimer's claims on disconnect; tell the owner at zero.", out: hub claims, where: [se/internal/hub/claims.go], test: "a resource is free at zero claims and its owner gets a zero event; a killed claimer's claims go; the claimer's identity comes from the server, not the message; ids record:<project>:<id> and page:<workspace>:<page> are accepted, others refused"}
      HUB1.8: {title: Hot swap, kind: enabler, serves: [DEC-U46], in: [HUB1.5, HUB1.7], do: "Start a module's new version, move workspaces to it, drain the old one; at most two live.", out: module hot swap, where: [se/internal/hub/swap.go], test: "a swap loses no request; another workspace stays on its version; a third version waits for the drain; the new version claims before the old drains"}
      HUB1.9: {title: Log as the first module, kind: port, serves: [DEC-U46, Q14], in: [HUB1.6, LOG1.1], do: "Run Log as a module process and count each module's requests and time.", out: Log module and profile, where: [se/internal/log/, se/internal/hub/profile.go], test: "the LOG1.1 contract tests pass through the hub; the no-state test restarts Log between two asks; the profile shows requests and their time"}
```

Notes on the split:

- HUB1.5 is the centre of "pure code over a state set". A state set is a map per workspace and module in the
  hub's memory, with a generation number. The hub binds it to each request. The module reads and writes it only
  through that request. The hub applies the writes when the answer passes: one writer per turn (Dapr's actor
  pattern). Replacing a state set is a hub act between two asks, with no module restart.
- HUB1.5 names the test that proves it: `TestOneProcessManyStateSets`. One `echo` process serves workspaces A and
  B with different state sets, and each gets its own answer. The hub replaces A's state set between two asks; the
  second ask gives the new answer. The process count stays one throughout.
- HUB1.5 also takes the "save values on idle exit" of the old card. It gives the no-state test (R23) as a test
  kit for other modules.
- HUB1.6 adds the manifest fields `inputs` and `outputs`. The capability per request (bench2 part 8 (a)) waits for a
  module that must read what it cannot declare. No such module is known yet.
- HUB1.6 has no timer inside a module. A tick (for example CK1.3's 30 s tick) is a declared input that the hub
  sends from the clock port. A file output (`review/`, the state folder) is written by the hub through the file
  door. The hub adds Git's exclude through the version-control door (PG3.1, PG1.2).
- HUB1.7 takes claim ids of two forms: `record:<project>:<id>` (VC2.4 claims the next record number before a
  write) and `page:<workspace>:<page>`. At zero claims the hub sends an event, so PG1.2's page server can stop.
- HUB1.7 does not need HUB1.5; it can run beside HUB1.5.
- The index as one module per machine (R26) stays with IT1, on top of HUB1.7.
- Old `in` of HUB1.4 that move: MF1.1 to HUB1.6, LOG1.1 to HUB1.9. IT1.1 and CL1 are no longer needed by any of
  the six.
