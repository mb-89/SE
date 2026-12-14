---
id: HUB1.4
title: Activation
group: HUB1
serves: [DEC-U41, DEC-U44]
in: [HUB1.1, HUB1.2, LOG1.1, MF1.1]
where: [se/internal/host/, se/internal/module/, se/modules/log/, se/internal/hub/daemon.go, se/cmd/se/main.go]
---
# HUB1.4 Activation

The card is DEC-U41 with DEC-U44 (`ch5/i2/records.md`, commit 5de32877 on `claude/happy-tesla-va0d5i`). This is the
third design input. DEC-U44 replaces "every element compiled in": each element is a WebAssembly module that the hub
loads per workspace on its first request. The idle stop, the saved values and the immediate "starting" answer of
the second design input stay.

## For the person:

1. Still one SE process on the machine: the hub. It loads each element (Log first) as a WebAssembly module from the
   project's own SE build, so two projects can run two SE versions side by side.
2. A module that crashes stops only itself. The hub stays up, answers "starting, ask again in N s", and loads the
   module again at the next request.
3. In editable mode a rebuilt module is swapped in at its next request, in about 6 ms, with no restart. The first
   load of a new build compiles for about 1 s; later loads take about 40 ms from a cache in the state folder.
4. A module cannot touch files, the network or programs itself. It gets only the doors that its manifest names.
5. Each request costs a little more than native code: about 0.25 ms for a 1 KB message, about 0.5 % of the 50 ms
   hook budget. The hub measures each module's time per request, so a slow module shows.
6. Modules call each other inside the hub. A call that would come back to a module that waits is refused with a
   cause, so nothing hangs.

## What the package does

It builds the module runtime of the hub and moves the first element, Log, into it. The hub (one Go program) loads
WebAssembly modules with wazero. Each workspace gets one instance of each module of its own build, on the first
request. The host routes requests and values between modules in memory, and keeps NATS as its door to the outside:
agents, the shell, pages and components in other languages. It hands the doors in as host functions. It refuses a
call cycle, survives a module crash, swaps a changed module in editable mode, and measures each module's time per
request. On an idle stop it saves the values of each workspace and loads them at the next start.

## Decisions

### The interface between the hub and a module

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | A module is a Go `main` package built with `GOOS=wasip1 GOARCH=wasm -buildmode=c-shared` (a WASI reactor). It exports four functions with `//go:wasmexport`: `se_alloc(size) ptr`, `se_init(ptr, len) u64`, `se_handle(ptr, len) u64` and `se_save() u64`. A `u64` result is a pointer and a length, or an error code. | A reactor keeps its state between calls; `wasmexport` is Go 1.24's way to export. The module's state (Log's gap counts, later Items' index) lives in the instance. | A command module started per request: no state, 0.9 s per start. TinyGo: a second compiler to install. |
| W2 | `se_handle` takes one envelope, JSON: `kind` (`request`, `read`, `timer`), `name`, `chain` and `body` (the message of `contracts.json`). It gives `{"answer": …}` or `{"refused": …}`, the `#Reply` of HUB1.2 R6. The host still decodes each message strictly (HUB1.2 R7) before it gives it to the module, and after it gets it back. | One entry point, one form, the contract's own reply. The host's check stays one code path for all modules. | One export per name: the host would need to know each module's names in Go. |
| W3 | The module asks through host functions imported from module `se`: `call(ptr, len) u64` (a request to a name), `read(ptr, len) u64` and `write(ptr, len) u32` (values), `door(ptr, len) u64` (a door operation) and `timer(ms, tag)`. A result is a handle and a length; the module copies the bytes with `take(handle, ptr)` into memory it allocated itself. | The host never calls into the module while the module waits in a host function, so no re-entry into Go's runtime. | The host calls `se_alloc` from inside a host function: a re-entry that Go's wasm runtime does not promise to allow. |
| W4 | The module side never blocks. Every host function is synchronous for the module: it returns the answer. The guest library (`se/internal/module/guest`) gives a `sio.HubPort`, a `sio.Clock`, a `sio.Files` and the other doors over these imports, so an element's code keeps its ports. A wait becomes `timer`: the host calls `se_handle` with kind `timer` and the tag when it fires. No goroutine, channel wait or `time.Sleep` runs in a module; a test of the guest library checks the imports of each module package for them. | Go's `//go:wasmexport` functions must not block (the integrator's note): a goroutine wait inside an export ends the call with a fatal error. | Goroutines in the module: a fatal error at the first wait. |
| W5 | A door is a host function, given only when the module's manifest names it in a new field `doors` (for example Log: `[statedir, clock]`). A door the manifest does not name gives a Q5 refusal. The WASI setup gives no preopened folder, no network and no environment. | DEC-U44: "the hub hands in only the doors", so the door rule holds by construction. | Preopened WASI folders: a module could write anywhere under them. |
| W6 | A manifest names a module with `module: <file>.wasm`. The manifests give the hub every module's names at the start (A of DEC-U41); the wiring gives the names of each instance. | DEC-U41: "known at start from the manifests". | A list in the hub's Go code. |

### Loading, routing and faults

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W7 | `hub.register` carries the project's top folder and its module folder (the build of DEC-U11). The token book keeps both. `hub.Serve` gets a hook `Options.OnWorkspace(workspace, top, modules, conn)`; `main` sets it to the host. The `hub` package imports no host or element code. | Each workspace runs its own build. The routing code stays free of element logic (DEC-U41). | One module folder per machine: one version for every project. |
| W8 | One instance per module and workspace (DEC-U44). The instance takes one envelope at a time from a queue. Different modules and different workspaces run in parallel on their own goroutines. | DEC-U44: one instance, no pools; four instances use four cores. | Pools: the person chose profiling first. |
| W9 | A first request makes the host compile (wazero, with its compile cache in `<state>/se/cache/wazero`) and run `se_init` with the saved values, in a goroutine. It waits up to 200 ms. After that the request gets the Q5 refusal "`<module>` is starting, ask again in N s". N is the module's last load time, else 1 s. | The hub answers at once (DEC-U41). Measured: first compile 0.9 s, 36 ms from the cache. | Block until the load ends. |
| W10 | Between modules, requests and values go in memory: `call` of a name whose lead is a module of the same workspace goes to that instance's queue. Only names with no module go out over NATS (an outside component, DEC-U41). The host subscribes on NATS only to the names of its modules, and forwards them to the queues. | DEC-U44: NATS only as the hub's outside door. Measured: 256 µs per 1 KB message through wasm against 22 µs native. | Every call over NATS: a network round trip for each call inside one process. |
| W11 | A cycle is refused. Each envelope carries `chain`, the instances it passed. The host refuses a call to an instance in the chain. It also keeps a wait graph of busy instances and refuses a call that would wait on an instance that waits on the caller. The refusal names the cycle, for example `items → vc → items`. | DEC-U44. One instance per module turns any cycle into a hang; the chain alone misses two calls that cross. | A timeout: a hang of the wait time, with no cause. |
| W12 | A trap or a fatal error of a module (wazero gives an error) closes that instance. The request in work gets a Q5 refusal with the trap's text; the queued ones get "starting, ask again". The next request loads the module again with the last values the host holds. After three faults within one minute, the host refuses with "broken" for one minute and logs it. | DEC-U44: a fault stops that module only. The limit stops a crash loop that compiles again and again. | Restart at once for ever. |
| W13 | The host holds the last value that each module wrote, per workspace. It answers reads from modules in memory and from outside over NATS. A read with no value gives the default, not provided (HUB1.2 R2). | The value outlives an instance fault and a swap. The idle save needs no call into the modules. | Values inside the instance: lost at each fault. |
| W14 | Editable mode: before each envelope the host compares the module file's size and time with the loaded one (one `stat`). When it differs, it lets the instance finish its envelope, closes it, and loads the new file with the held values. During the load, requests get "starting". | DEC-U44 hot swap. Measured: 5.8 ms per swap. | A file watcher: one more door for a check that costs one `stat`. |
| W15 | Per module and workspace the host counts requests and sums their time, from the clock port. The sums go to `log/append` at each idle stop and swap, and to a read `se.<workspace>.host.profile` over NATS. | DEC-U44: the first profile decides. | No numbers: no way to see which module needs more. |
| W16 | The idle stop (30 minutes, HUB1.1 H10) counts only outside clients. Before the stop the host writes `values.json` per workspace (A10 of the second input) in `<state>/se/<workspace>/hub/`, through `statedir`. At a module's load the host gives it its saved values in `se_init`. | DEC-U41, unchanged. | |

### Scope

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W17 | This package builds the runtime, the guest library and one module: Log (LOG1.1, with `log/append`, `log/read`, `notes/local`). Items, the clock, Help and version control become modules in their own packages, one each. | One package must fit one issue (DEC-U43). Log needs only two doors, so it proves the interface; the others need Git and files. | All five modules here: too big for one review. |
| W18 | The modules are built by a Go program, `se/internal/module/build`, called by the install (`RUNME setup`) and by the tests. Its output folder is the workspace's module folder. | DEC-U11: installs build; a session does not. | `go generate`: the hub would depend on a step a person forgets. |
| W19 | wazero (`github.com/tetratelabs/wazero`, pure Go, no cgo) is a new dependency. | DEC-U44 names it. No cgo keeps the Windows build simple. | wasmtime-go: cgo. |

## Ports and message types

- Gives the host functions of W3 and W5; the guest library gives `sio.HubPort`, `sio.Clock` and the door ports
  inside a module.
- Uses the `Conn` and `Serve` of HUB1.1 (new: `Options.OnWorkspace`, the folders in `hub.register`), the strict
  decode and the defaults of HUB1.2, `statedir` (IT1.1), the manifests (MF1.1; new fields `module` and `doors`),
  `sio.Clock`.
- Message types: those of Log; `msg.Refusal` for "starting", "broken", a cycle and a door not given. No change of
  `contracts.cue`.

## Tests

The tests build small test modules once per run with `GOOS=wasip1` (`TestMain`, the compile cache in a temporary
folder). No network. Time comes from the fake clock; a cost is counted, not timed (DEC-U38).

- M1 `TestModuleCrashLeavesHubUp`: a test module panics on one ask. That ask is refused with the trap's text; a
  second module and a second workspace still answer; the next ask to the crashed module gets "starting", then an
  answer from a new instance with the held values. Three faults within a minute give "broken".
- M2 `TestSwap`: in editable mode, a new build of a test module (it answers version 2) replaces the old one at the
  next ask. An envelope in work finishes on the old instance. Values survive the swap.
- M3 `TestTwoWorkspacesTwoVersions`: workspace A loads version 1 and workspace B version 2 of one module; each answers
  with its own version; a swap in A does not touch B.
- M4 `TestCycleRefused`: module A calls B, which calls A: refused with `a → b → a`. Two calls that cross (A busy and
  waiting on B, B busy and waiting on A) are refused too, not hung.
- M5 `TestStartingAnswersAtOnce`: while a load is held back, an ask gets "starting, ask again in N s" after 200 ms of
  fake time, with N from the last load time.
- M6 `TestDoorsOnlyFromManifest`: a module asks a door its manifest does not name and is refused; it has no folder,
  network or environment through WASI.
- M7 `TestInMemoryBetweenModules`: a call from one module to another sends no NATS message (a counting `Conn`); a
  call to a name with no module goes out over NATS to an outside client, which answers it.
- M8 `TestProfileCounts`: after three asks of known fake duration, the profile shows three requests and their sum.
- M9 `TestIdleStopSavesValues` and `TestRestartLoadsValues`: as the second design input, now with the host's held
  values.
- M10 `TestModuleImportsNoBlocking`: no module package imports `time.Sleep`, `sync.WaitGroup.Wait`, or starts a
  goroutine (a parse of the module packages).
- M11 `TestLogModuleContract`: the LOG1.1 contract tests run against the Log module through the host.
- M12 `TestManifestsMatchModules`: each manifest with `module` has a built module and each module a manifest; an
  unknown door name is refused by the loader.
- M13 `TestRouterHasNoElements`: the `hub` package imports no host, module or element package.
- M14 (door, `SE_REAL=1`) `TestRealHubLoadsLog`: the real `se hub`, a real project; the first `log/append` loads the
  Log module and writes the line in the state folder.

## Open

1. **A busy module queues.** One instance takes one envelope at a time (W8). A slow request, for example a `git
   push` in version control later, delays every other caller of that module. Provisional: queue, and let the profile
   show it (W15). The 200 ms "starting" rule applies to loads only.
2. **Items' index build in one instance.** The parallel build of the second design input (A17) does not fit one
   instance. The Items package must decide: a batch door for file reads that the host runs in parallel, or a serial
   build. Not in this package (W17).
3. **The module folder.** W7 and W18 assume that the install writes the modules beside the clone's build. The
   install record (DEC-U11) has no field for it yet. Provisional: `<install folder>/modules/`.
