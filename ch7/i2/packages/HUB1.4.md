---
id: HUB1.4
title: Module supervisor
group: HUB1
serves: [DEC-U46, DEC-U47, DEC-U41]
in: [HUB1.3]
where: [se/internal/hub/supervise.go, se/internal/hub/daemon.go, se/internal/hub/job_windows.go, se/internal/module/, se/internal/io/osdoor/]
estimate_min: 240
---
# HUB1.4 Module supervisor

Outcome: when SE starts, every installed module runs and answers through the hub, and a crashed or missing
module gives its caller a clear answer at once, instead of a timeout or a second copy.

Bottom line: when SE starts, the hub starts every installed module, one process per module version per machine. It
is the only path to a module. A second hub or a second module copy cannot start. No element moves here. The old
card is too big for one issue (DEC-U43) and was written for WebAssembly (DEC-U44, replaced by DEC-U46). "Proposed
split" at the end gives seven packages; this file is the first.

## For the person:

1. Every module is its own program, installed from your remotes by the installer (DEC-U46, DEC-U47). The hub starts
   every installed, enabled module when SE starts. It never starts one on first request and never stops an idle one.
2. Each module has its own version. Projects on one version share one process; a workspace in editable mode can run
   its own build of one module beside the installed one.
3. The hub is in the path of every request to a module (blessed). It adds about 0.1 ms per ask (bench2 part 8).
4. A request that comes while a module starts or restarts gets "`<module>` is starting, ask again in N s" after
   200 ms. A module that dies while it answers gives its caller a refusal at once, not a 5 s timeout. Three faults
   in one minute make it "broken" for one minute.
5. Module code is pure; the process key is module and version only, never a workspace or its data.
6. Risk: the OS lock and the Windows job object are built for Windows but not run on Windows here.

## What the package does

- The hub daemon takes an OS lock before it opens its port, so one hub runs per machine.
- At its start, the hub reads the install record of the modules and starts each enabled module.
- For each name of a module, the hub answers in each workspace account and forwards the request to the module.
- The module process locks its version, joins the hub, says hello with a protocol version, and serves its names as a
  NATS micro service. It exits when its connection closes.
- The hub restarts a module that dies, with limits, and on Windows puts each module in a job object.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The hub daemon takes a non-blocking OS lock on `hub.lock` in the runtime folder before it opens its port. If the lock is held, it exits with code 4 and the text "another hub runs". The O_EXCL start claim stays, only to let callers wait for one start. | DEC-U46, R27. Today a start slower than the 5 s `claimStale` can make a second hub. The OS frees the lock on any exit, so it is never stale. | A longer stale time: it only moves the race. |
| S2 | `osdoor` gets `TryLock(path) (unlock func(), held bool, err error)`: `flock` with `LOCK_NB` on Unix, `LockFileEx` with `LOCKFILE_FAIL_IMMEDIATELY` on Windows, beside the waiting `Lock`. The hub and the module SDK use it. | Port of bench2 part 9 (10 starts at once, 1 copy in 30 of 30 rounds). | A lock in the hub only: two hubs that race could start two copies. |
| S3 | A module is its own program. The installer (IN1.8) writes it to `<install>/modules/<module>/<version>/` and lists it in the install record `components.json`. Each entry has name, version, program path, `hub` (from the manifest: attaches to the hub or not), names, dependencies and `enabled`. The hub only reads that record. | DEC-U46 and DEC-U47: installed from the remotes, one install path for every component. | Modules inside the `se` binary: a rebuild would swap all modules. |
| S4 | The version is the module's declared version plus 8 hex of its program's SHA-256, for example `1.2.0+3fa94c1e`. The installer computes it once. | A change to one module swaps only that module. The hash separates two editable builds with one declared version. | The declared version alone: editable rebuilds would collide. |
| S5 | The hub starts every enabled entry with `hub: true` at its own start. Side tools (`hub: false`, for example the cockpit page or the call listener) are listed but never started by the hub. The hub modules start all at once, in no order. A dependency that is still starting answers "starting" (S11). A disabled module is not started; a request to it gets "`<module>` is disabled", with the remedy to enable or install it. | DEC-U46: installed modules run; no start on first request, no idle stop. Dependencies are installed by the installer. | Start in dependency order: slower, and "starting" already covers it. |
| S6 | `hub.register` may carry `modules`, a folder with a record of the workspace's own module builds (editable mode). For those modules the workspace uses its own version; for the rest the installed one. The hub starts those versions at the register. | R4 and DEC-U11: an editable workspace runs its own build. | One version per machine: no editable mode. |
| S7 | One account per module version, `MOD_<module>_<version>`. Only the hub and the module connect to it, each with a token that the hub makes and gives the child in `SE_MODULE_TOKEN`. A module account imports and exports nothing. | The module can reach no workspace account; the hub is the only path (bench2 part 8). | Workspace imports with `share: true`: a module could read any workspace of its version. |
| S8 | The hub keeps one in-process connection per registered workspace account. It subscribes to the request subject of each module name and forwards each request to `mod.<workspace>.<name>` in the module account. | The hub, not the caller, sets the workspace. The in-memory fake `Conn` needs no headers. | Headers: the fakes do not carry them. |
| S9 | The module SDK (`se/internal/module`) serves `mod.*.<name>` for each name as endpoints of one NATS micro service `se-<module>`, with the module version as service version. | DEC-U46: micro gives ping, info and stats. | Plain subscriptions: no info or stats. |
| S10 | Start handshake: the child takes `<module>@<version>.lock` (S2), else it exits with code 4. Then it connects, adds its service, and publishes `hub.hello` with `protocol`, `module`, `version`, `names` and `pid`. Names that differ from the record, or another protocol, give a stop and a refusal with the remedy "run the installer again". | The go-plugin pattern. A half update shows with cause and remedy. | No check: a silent mismatch. |
| S11 | A request to a module that has not said hello waits up to 200 ms of clock time. Then it gets the Q5 refusal "`<module>` is starting, ask again in N s". N is the module's last start time rounded up, else 1. | DEC-U41, R11: the hub answers at once. Linux start is 4 to 5 ms. | Wait for the end of the start: a slow Windows start would block a hook. |
| S12 | The hub tracks the forwarded requests that are not answered. When a module's connection closes, each gets the Q5 refusal "`<module>` stopped while it answered; ask again". | Bench finding 3: with NATS core the caller waits its full 5 s. | The caller's timeout. |
| S13 | An exit the hub did not ask for is a fault; the hub starts the module again. Three faults within one minute make it "broken" for one minute; requests get a refusal with the last exit text. A child that exits with code 4 is no fault. | OTP restart limits. It stops a crash loop. | Restart at once for ever. |
| S14 | Module connections do not count as clients for the hub's 30 minute idle stop (HUB1.1); only workspace connections do. When the hub stops, every module stops with it. | Today `NumClients() > 1` would let modules keep the hub alive for ever. | |
| S15 | A module exits when its NATS connection closes (bench2: 0.5 ms after the hub ends). On Windows the hub also puts each child in a job object with `KILL_ON_JOB_CLOSE`. | DEC-U46. The job object covers a module that hangs before it connects. | `Pdeathsig` on Linux: it is tied to the starting thread, which Go does not fix. |
| S16 | The process key is module and version only. Nothing about a workspace or its data enters it. The workspace travels with each request (S8); its state set joins it in HUB1.5. | DEC-U46, "Pure code over a state set". | A process per workspace: 34 against 13 processes for 3 workspaces. |
| S17 | The supervisor runs against a port `Procs` (start a program, kill it, wait for its exit code). The fake runs a module's main in a goroutine with a fake lock. The real one is `os/exec`, in the door suite. | Tests run in memory, with no network (brief). | Real processes in the normal suite. |
| S18 | No element moves here. A test module `echo` (answers, or crashes or hangs on request) is a small program under `se/internal/module/testdata/echo`. The door suite builds it and writes a test install record. | DEC-U43: one package per issue. Log moves in HUB1.10. | Log here: too big for one issue. |

## Ports and message types

- Uses: `Conn`, `Machine`, `Serve` and the token book of HUB1.1; the strict decode of HUB1.2; `sio.Clock`; the
  `osdoor` lock. With the hub off (HUB1.3), a module name goes to the static router as today.
- Reads: the install record `components.json` that IN1.8 writes. If IN1.8 is not merged yet, the format is fixed here
  and IN1.8 takes it over.
- New: the port `Procs`; `osdoor.TryLock`; the module SDK `module.Serve(conn, module, names, handle)`.
- Hub-internal messages: `hub.register` with `modules`; `hub.hello`. Neither is in `contracts.cue`.
- To callers: `msg.Refusal` for "starting", "stopped while it answered", "broken", "disabled", "another hub runs"
  and a handshake mismatch. No change of `contracts.cue`.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Hub start | se, at the first call of the machine | the command `se hub` (detached daemon) | none; reads `components.json` at `SE_COMPONENTS`, else `~/.se/components.json` | exit 0 at idle stop; exit 4 and "another hub runs" when the lock `hub.lock` is held |
| Workspace register | se, each call | NATS request `hub.register` in the admin account | `{workspace, modules?}`: the workspace name; `modules` is the folder of its own builds | `msg.Reply`: `answer` is the workspace token, or `refused` (Q5) |
| Ask a module | an element, a hook, the shell: any workspace client | NATS request `se.<workspace>.<name>` in the workspace account | the ask, as the name defines it | the module's `msg.Reply`, or a hub refusal: disabled, starting, broken, stopped while it answered, handshake mismatch |
| Forward | the hub | NATS request `mod.<workspace>.<name>` in the account `MOD_<module>_<version>` | the ask, unchanged | the module's `msg.Reply` |
| Module start | the hub | the program path of `components.json`, with `SE_MODULE`, `SE_MODULE_VERSION`, `SE_MODULE_TOKEN`, `SE_MODULE_URL`, `SE_MODULE_LOCKS` | none | exit 0 when its connection closes; exit 4 when its lock is held; exit 3 when it cannot join |
| Hello | the module | NATS publish `hub.hello` in its account | `Hello{protocol, module, version, names, pid}` | none; a mismatch stops the module |
| Service info | a person or an agent with the module token | `$SRV.PING`, `$SRV.INFO`, `$SRV.STATS` of the service `se-<module>` | none | NATS micro info: name, version, endpoints |
| Install record | the installer (IN1.8) writes, the hub reads | the file `components.json` | `{components: [{name, version, program, hub, names, dependencies, enabled}]}` | none |
| Module SDK | a module program | Go: `module.Main(names, handler)`; `handler(workspace, name, ask) reply` | the ask | the reply |

## Tests

In memory, fake clock, fake `Procs`, no network:

- T1 `TestOneHubLock`: a second daemon on the same folder exits with "another hub runs", also when the start claim
  is older than 5 s.
- T2 `TestInstalledModulesStartWithHub`: the hub starts `echo` and `twin` of the record before any request. A disabled third
  module does not start; a request to it gets "disabled".
- T3 `TestStartingAnswersAtOnce`: a start held back gives "echo is starting, ask again in 1 s" after 200 ms of fake
  time.
- T4 `TestOneProcessPerVersion`: two workspaces with different data on one version share one process. A workspace
  that registers its own build of `echo` gets a second process for that version only; `twin` stays shared.
- T5 `TestSecondCopyExits`: a child whose lock is held exits with code 4; the hub counts no fault.
- T6 `TestHandshakeMismatch`: another protocol, or names that differ from the record, stop the child; a request
  gets cause and remedy.
- T7 `TestCrashAnswersInFlight`: the module dies during an ask; that ask gets "stopped while it answered" at once;
  the hub starts the module again.
- T8 `TestRestartLimit`: three faults within one minute give "broken"; one minute later the hub starts it again.
- T9 `TestModulesKeepNoHubAlive`: with only module connections, the hub stops after its idle time and its modules
  stop with it.
- T10 `TestModuleReachesNoWorkspace`: from a module account, a publish to a workspace subject reaches nothing; a
  workspace client cannot publish to `mod.>`.
- T11 `TestRouterHasNoElements` (kept): the `hub` package imports no element package.

Door suite, `SE_REAL=1`, Linux here:

- D1 `TestRealOneCopy`: ten starts of the built `echo` at once leave one process; nine exit with code 4. After a
  kill, a new copy takes the lock at once.
- D2 `TestRealHubLock`: two `se hub` started at once leave one standing file and one process.
- D3 `TestRealModulesStartAndEnd`: a real `se hub` with a test record starts `echo`; a killed hub leaves no module.
- D4 `TestRealMicroInfo`: `$SRV.INFO.se-echo` in the module account names the version and the endpoints.

## Red

Each test failed against empty stubs, for the reason it guards:

- T1 `TestOneHubLock`: `second lock: <nil>; want the refusal another hub runs`
- T2 `TestInstalledModulesStartWithHub`: `started echo 0, twin 0, all 0; want 1, 1, 2`
- T3 `TestStartingAnswersAtOnce`: `panic: test timed out after 5s` (no wait of 200 ms was made)
- T4 `TestOneProcessPerVersion`: `ask echo/ask: nats: no responders available for request`
- T5 `TestSecondCopyExits`: nil process at `supervise_test.go:295` (no module was started)
- T6 `TestHandshakeMismatch`: `ask echo/ask: nats: no responders available for request`
- T7 `TestCrashAnswersInFlight`: `ask echo/ask: nats: no responders available for request`
- T8 `TestRestartLimit`: `ask echo/ask: nats: no responders available for request`
- T9 `TestModulesKeepNoHubAlive`: `3 workspace clients among [SE_HUB_ADMIN se-hub:ws-1 mod:MOD_echo_1.0.0+aaaaaaaa]; want 0`
- T10 `TestModuleReachesNoWorkspace`: `ask echo/ask: nats: no responders available for request`
- T11 `TestRouterHasNoElements`: passed at once. It did not exist before; I added it, and it holds.
- `TestRecordAndVersion` (added): `{Components:[]} <nil>` (the record was not read)
- Module SDK: `endpoints map[]; want echo-ask on mod.*.echo.ask ...`, `exit 0; want 4`, `no hello`
- `osdoor.TestTryLock`: `fake second: not held`; `real while another process holds it: held false, <nil>; want held`
- D1 `TestRealOneCopy`: `a copy exited with 0; want 4`
- D2 `TestRealHubLock`: `both hubs run`
- D3 `TestRealModulesStartAndEnd`: `ask: nats: no responders available for request`
- D4 `TestRealMicroInfo`: `no hello: nats: timeout`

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

1. **Windows is not run.** `LockFileEx` with fail-immediately and the job object build, but nothing runs them here.
2. **The install record.** IN1.8 has no card field for the record yet. This package fixes the format of
   `components.json` (S3); IN1.8 must write it. The card change is in "Proposed split".
3. **Values stay where they are.** Until HUB1.5, values live in the process that writes them (HUB1.2). No element is
   a module before HUB1.10, so nothing breaks.

## Output

Outcome: when SE starts, every installed module runs and answers through the hub, and a crashed or missing
module gives its caller a clear answer at once, instead of a timeout or a second copy.

Reached in memory and on Linux (tests T1 to T10, D1 to D4). Not reached on Windows: the lock and the job object are
built but not run.

### For the person (output)

1. The hub starts every enabled module of `components.json` when it starts, one process per module version.
2. A second hub stops at its OS lock with exit code 4 and "another hub runs"; a second module copy exits with 4.
3. A crash during an ask answers that ask at once; three crashes in a minute make the module "broken" for a minute.
4. Risk: the Windows lock and job object compile (`GOOS=windows go vet ./...`) but never ran.

### What was built, where

- `se/internal/hub/supervise.go`: the install record (`Component`, `Record`, strict `ReadRecord`, `VersionOf`),
  the port `Procs`, and the `Supervisor`: start at hub start, register per workspace, forward, hello check,
  restart limits, `Tick`, `Stop`, the idle count of workspace clients.
- `se/internal/hub/hublock.go`: the hub lock `hub.lock` (S1), `HubRuns`, `ExitHubRuns`.
- `se/internal/hub/daemon.go`: `Serve` takes the lock first, reads the record, runs the supervisor, binds module
  tokens and the hub's own connections in its auth, and counts only workspace clients for the idle stop.
- `se/internal/hub/procs_real.go`, `job_windows.go`, `job_other.go`: real processes; the job object on Windows.
- `se/internal/hub/fakeprocs.go`, `fake.go`: processes in memory; the fake hub now has the hub lock, wildcard
  endpoints, module grants and the supervisor's register.
- `se/internal/hub/start.go`: `StartModules` sends `modules` with the register (S6).
- `se/internal/module/`: the SDK (`Run`, `Serve`, `Main`, `Hello`, the variables) on a NATS micro service; the
  test module `testdata/echo`.
- `se/internal/io/osdoor/`: `TryLock` for Unix, Windows and the fake.
- `se/cmd/se/main.go`: `se hub` reads `SE_COMPONENTS`, else `~/.se/components.json`, and exits 4 when a hub runs.
- `se/internal/io/programs/scan_test.go`: `internal/hub/procs_real.go` is named as a door that starts processes,
  with its reason, as the test asks.

### How it differs from the design input

- S12: the hub sees a module die by the exit of its process (the `Procs` port), not by its closed connection. A
  module exits when its connection closes, so both end the same.
- S8: the hub's own connection into an account logs in with the user `se-hub:<account>` and the admin token as
  password, and has the client name `se-hub:`. The idle stop counts connections by account and that name.
- S5: the names of a disabled module are answered with "disabled"; side tools get no subscription.
- S13: a held copy (exit 4) is started again at the next `Tick` (at most 1 s in the daemon). The daemon tick is now
  at most 1 s, was 1 min.
- T1 and T9 run in memory on parts of the daemon: the hub lock with the fake lock, and the idle count. D2 and the
  old `TestRealIdleStop` cover the real daemon.
- A missing or broken `components.json` gives a hub with no modules. It does not stop the hub.

### Removed (DEC-U52)

- The idle stop by `s.NumClients() > 1`: replaced by the count of workspace clients.
- The 5 s claim as the only guard against a second hub: the claim stays only to let callers wait; the OS lock
  decides. No old module start path existed: the old card "elements in the hub on first use" was never built.

### Untested

- `osdoor` `TryLock` on Windows (`LockFileEx` with fail-immediately) and `job_windows.go`: built, vetted, not run.
- macOS: vetted only.

### Findings for later packages

1. No se call sends `modules` yet: `StartModules` exists, but the CLI has no editable mode. HUB1.9 or IN1.8.
2. The micro service runs the asks of one name one after another in the module. A hanging ask holds the asks behind
   it to that name in that module; the hub's forward is concurrent. HUB1.5 or HUB1.6.
3. `dependencies` is read but not used: all modules start at once (S5). HUB1.9 uses it for install.
4. A broken record is silent: the detached daemon has no place to report it. The installer's repair (IN1.8) or a
   hub status request should show it.
5. The proposed split is not written into `ch6/i2/packages.yaml`; that is the integrator's change.
6. Module programs are not yet checked for outside-world imports (AT1.5 change in the split).

## Proposed split

Seven packages replace the card HUB1.4, and two existing cards change. The cards are ready for
`ch6/i2/packages.yaml`, group HUB1, unless named otherwise.

```yaml
      HUB1.4: {title: Module supervisor, kind: enabler, serves: [DEC-U46, DEC-U47, DEC-U41], in: [HUB1.3], do: "Start every installed module with the hub, one process per version; lock out a second hub or copy.", out: module supervisor, where: [se/internal/hub/supervise.go, se/internal/module/, se/internal/io/osdoor/], test: "installed modules start with the hub; a second copy or hub exits at its lock; a request during a start gets starting after 200 ms; a crash answers its caller at once"}
      HUB1.5: {title: State sets and the process model, kind: enabler, serves: [DEC-U46], in: [HUB1.4], do: "Keep each module's state set per workspace in the hub; bind it to each request; save on the hub's idle stop.", out: state sets in the hub, where: [se/internal/hub/model.go, se/internal/module/], test: "one process serves two state sets with their own answers; a state set replaced between two asks gives the new answer from the same process; a module restarted between two asks answers the same; an idle hub saves values and the next one loads them"}
      HUB1.6: {title: Pure-function inputs and outputs, kind: enabler, serves: [DEC-U46, Q11.d], in: [HUB1.5, MF1.1], do: "Push declared inputs, timer ticks included; write declared outputs to values and files.", out: declared module inputs and outputs, where: [se/internal/hub/pure.go, se/internal/registry/manifest.go], test: "a module gets only its declared inputs; a declared 30 s tick arrives as an input from the clock port; a declared file output is written by the hub through the file door and excluded through the version-control door; an undeclared write is refused; no module can name another workspace"}
      HUB1.7: {title: Claims, kind: enabler, serves: [DEC-U46], in: [HUB1.4], do: "Count claims per resource id and claimer; drop a claimer's claims on disconnect; tell the owner at zero.", out: hub claims, where: [se/internal/hub/claims.go], test: "a resource is free at zero claims and its owner gets a zero event; a killed claimer's claims go; the claimer's identity comes from the server, not the message; ids record:<project>:<id> and page:<workspace>:<page> are accepted, others refused"}
      HUB1.8: {title: Hot swap, kind: enabler, serves: [DEC-U46], in: [HUB1.5, HUB1.7], do: "Start one module's new version, move workspaces to it, drain the old one; at most two live.", out: module hot swap, where: [se/internal/hub/swap.go], test: "a swap loses no request; other modules and other workspaces stay as they are; a third version waits for the drain; the new version claims before the old drains"}
      HUB1.9: {title: Module install and enable, kind: feature, serves: [DEC-U46, DEC-U47], in: [HUB1.4, IN1.8], do: "List the remotes' modules, install with dependencies, enable, disable and uninstall a running module.", out: module install through the hub, where: [se/internal/install/components.go, se/internal/hub/supervise.go], test: "an install starts the module and its dependencies without a hub restart; a disabled module stops and refuses with cause; an uninstall drains it first"}
      HUB1.10: {title: Log as the first module, kind: port, serves: [DEC-U46, Q14], in: [HUB1.6, HUB1.9, LOG1.1], do: "Make Log its own installed module program and count each module's requests and time.", out: Log module and profile, where: [se/modules/log/, se/internal/hub/profile.go], test: "the LOG1.1 contract tests pass through the hub; the no-state test restarts Log between two asks; the profile shows requests and their time"}
```

Changes to existing cards:

```yaml
      AT1.5: {title: Boundary import check, kind: tool, serves: [Q11.d, DEC-U46], in: [AT1.2, VC1.3], do: "Find each outside-world import beyond the boundary modules and in every module program.", out: import check, where: [se/internal/checks/boundary/], test: "a planted import of os outside the boundaries is an error; a module that imports os, net, os/exec, syscall or unsafe is refused with cause"}
      IN1.8: {title: Components, kind: feature, serves: [Q17.a, Q17.b, Q17.c, DEC-U47], in: [IN1.3, ST1.6], do: "Install, remove, list, repair and upgrade every component from the remotes; write the install record.", out: component setup, where: [se/internal/install/components.go], test: "with all removed only RUNME and the folders in use remain; a missing one is named; each installed component is in components.json with its version, dependencies and hub flag; a side tool installs, lists and uninstalls like a hub module"}
```

Notes on the split:

- The linter goes into AT1.5, not a card of its own. AT1.5 already refuses outside-world imports beyond the
  boundary modules; a module program is one more place it checks. It guards against misuse, not malice (DEC-U46).
- DEC-U47: hub modules and side tools share one install path and one record. The manifest field `hub` (MF1.1)
  says which ones the hub starts. HUB1.4 reads the flag; MF1.1 and IN1.8 own it.
- HUB1.9 is the hub side of install: start, drain and stop without a hub restart. IN1.8 keeps the installer side.
- HUB1.5 is the centre of "pure code over a state set". A state set is a map per workspace and module in the
  hub's memory, with a generation number. The hub binds it to each request. The module reads and writes it only
  through that request. The hub applies the writes when the answer passes: one writer per turn (Dapr's actor
  pattern). Replacing a state set is a hub act between two asks, with no module restart.
- HUB1.5 names the test that proves it: `TestOneProcessManyStateSets`. One `echo` process serves workspaces A and
  B with different state sets, and each gets its own answer. The hub replaces A's state set between two asks; the
  second ask gives the new answer. The process count stays one throughout.
- HUB1.5 also takes the "save values on the hub's idle stop" of the old card. It gives the no-state test (R23) as a test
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
- Old `in` of HUB1.4 that move: MF1.1 to HUB1.6, LOG1.1 to HUB1.10. IT1.1 and CL1 are no longer needed.
- Dropped from the first split: start on first request and idle stop of modules (DEC-U46 now). Also dropped: the
  module as the `se` binary, with the hash of `se` as its version.
