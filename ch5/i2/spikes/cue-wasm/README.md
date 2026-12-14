# Spike D: CUE inside WebAssembly

Question: can the elements that check with CUE (PS1.1, PS2.1, the SP2 note in `../cue/note.md`) run as wasm
modules under DEC-U44?

## Bottom line

- **Yes, it builds and it gives the same findings as native Go.** CUE v0.15.4 builds as a wasip1 reactor with no
  change. All four test checks give byte-equal answers.
- **It is heavy.** The module is 29 MB. The first compile takes about 9 s; from the compile cache it takes about
  0.3 s, and the cache holds 108 MB per build. One check takes 2 to 4 ms, about 25 times native.
- **Memory grows without a bound unless the host forces a GC.** Go's GC does not finish inside a reactor's export
  calls. Linear memory reached 2.5 GB after 28,000 checks. A new CUE context every 1,000 checks and a guest GC every 10
checks keep it at 32 MB, for about 30 % more time per check.

The numbers favour CUE native in a Go bridgehead in the host, handed to modules as a call (option B), if the
project's CUE version may follow the hub. If each
project must keep its own CUE version, option A works, with the GC fix and a slow first start.

This is not the reference machine. It is a managed Linux cloud container with 4 cores. The raw output is in
[`results.txt`](results.txt).

## What I measured and how to run it

The code is a Go module of its own (`cuewasm`), outside `se/`. It can be thrown away.

- `check/`: the checker. It is the field walk of the SP2 probe (`../cue/probe/main.go`), with a JSON envelope
  (`Handle`). The same package runs native and in the guest. It embeds `data/templates.cue` (the SP2 templates:
  `#Item`, `#Requirement` derived by embedding, `#StepItem` with a nested `#SIPOC`), the SP2 items, and a copy of
  `ch6/i2/contracts/contracts.cue` (1,660 lines).
- `guest/`: a wasip1 reactor. It exports `se_alloc`, `se_init` (compile the models), `se_handle` (one check),
  `se_heap` and `se_gc`. This is the shape of HUB1.4 W1, with no host functions.
- `host/`: wazero v1.12.0, compiler engine. It measures native first, then the module.
- `leak/`: native heap growth per check in one CUE context.

Run:

1. `cd guest && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ../host/guest.wasm .`
2. `cd host && go run .` (about 10 minutes; the GC-per-check row is the slow one)
3. `go run ./leak` from the module folder.

The go directive is 1.25, because wazero v1.12.0 needs it. The Go tool fetched go1.25.0 by itself. CUE stays at
v0.15.4, as SP2 pins it.

The four checks:

1. Good item `F43.md` against `#Requirement`: no finding.
2. Bad item `F44-bad.md` against `#Requirement`: wrong value, unknown field, missing field.
3. Bad item `S1-bad.md` against `#StepItem`, with the errors inside the nested SIPOC: three findings.
4. A bad `#Finding` message (JSON) against `contracts.cue`: three findings.

## Numbers

| Measure | Native Go | wasm in wazero | Ratio |
|---|---|---|---|
| Size | `se` +8.9 MB stripped (SP2) | `guest.wasm` 29.0 MB (28.3 MB stripped) | |
| Build of the module | | 13 s | |
| Compile the module, no cache | | 8.8 to 9.5 s | about 10 times the small module of `../wasm` |
| Compile from the file cache (new runtime, warm) | | 0.28 to 0.37 s | |
| Compile cache on disk | | 108 MB | |
| Start one instance (`_initialize`) | | 38 to 48 ms | |
| Compile `templates.cue` (CUE, in the context) | 0.17 to 0.22 ms | 2.8 to 3.3 ms | 15 to 17 |
| Compile `contracts.cue` | 41 to 43 ms | 0.80 to 0.86 s | 20 |
| Check 1, good item | 0.08 to 0.10 ms (p95 0.36) | 2.1 to 2.4 ms (p95 2.9 to 4.1) | 25 to 27 |
| Check 2, bad item, 3 findings | 0.09 to 0.10 ms | 2.7 ms (p95 4.0 to 4.2) | 28 to 29 |
| Check 3, nested, 3 findings | 0.17 ms (p95 0.7) | 3.9 to 4.0 ms (p95 5.9 to 6.0) | 23 |
| Check 4, `#Finding` vs `contracts.cue` | 0.18 to 0.20 ms (p95 0.7) | 3.8 to 4.4 ms (p95 5.0 to 7.4) | 21 to 22 |
| Answers | | equal to native, byte for byte | |
| Memory after `se_init` (both models) | heap 12 MB | linear memory 36 MB; host heap for the instance 44 MB | |
| Growth per check in one CUE context | 5 to 9 KB of live heap | the same live heap (47 MB after 5,000) | |
| Linear memory after 8,000 / 28,000 checks, no forced GC | | 760 MB / 2.5 GB | |
| 4 instances on 4 goroutines | | 3.5 to 3.8 times one | |

Memory per instance over 5,000 checks of check 3 (templates only):

| Host action | Time per check | Guest live heap at the end | Linear memory at the end |
|---|---|---|---|
| None | 4.1 ms | 47 MB | 699 MB |
| New CUE context every 1,000 checks | 4.6 ms | 0.5 MB | 699 MB |
| `se_gc` every 100 checks | 5.0 ms | 47 MB | 84 MB |
| `se_gc` every 10 checks | 14 ms | 47 MB | 68 MB |
| `se_gc` every check | 114 ms | 47 MB | 68 MB |
| New CUE context every 1,000 checks and `se_gc` every 10 | 5.5 ms | 0.5 MB | 32 MB |

## What the numbers say

1. **CUE runs in wasm.** No build fault, no missing syscall. The checker does not use `cue/load`, so it needs no
   files. The model source comes in through `se_init`; in SE it would come through a door.
2. **Speed: inside the SP2 budget on the median, over it at p95 for larger checks.** SP2 gives 5 ms per item.
   The wasm median is 2 to 4 ms; p95 is 4 to 7 ms. A repository check of 500 items takes about 2 s in one
   instance, against 0.1 s native. DEC-U44 gives one instance per module, so it cannot spread over cores.
3. **Start: slow for a hub that answers "ask again in N s".** The first load of a new build takes about 9 s to
   compile, then 40 ms to start, then 0.8 s to compile `contracts.cue`. HUB1.4 W9 assumes about 1 s. From the
   cache it is about 0.35 s plus the CUE compile.
4. **Memory: the host must drive the GC.** Go's wasip1 reactor runs its GC workers as goroutines. They cannot run
   while an export call runs, and the module never idles in Go. So the garbage of each check stays, and linear
   memory never shrinks. A `runtime.GC()` in the guest every 100 checks costs about 20 % and keeps linear memory
   near 84 MB. A GC costs in proportion to the live heap, so it is cheap only with the context reset of point 5.
   Both together (reset every 1,000, GC every 10) give 32 MB at 5.5 ms per check. The guest library (HUB1.4 W4) should run it, for example after N envelopes or when the queue is
   empty.
5. **The CUE context also grows, also native.** Each check adds 5 to 9 KB of live heap to the context, through the
   YAML or JSON value it builds. This corrects the SP2 note ("no growth"): its measure let the models be freed
   before it read the heap. A new context every 1,000 checks clears it. For `templates.cue` that costs 3 ms in
   wasm; for `contracts.cue` it costs 0.8 s.

## Options

### A. CUE inside each module that checks (DEC-U44 as written)

The Process steps and template elements embed CUE and the checker. The host gives them the model text through a
door.

- **Cost:** 29 MB per module that embeds CUE; about 9 s first compile per build; 108 MB cache per build; 2 to 4 ms
  per check; 0.8 s per start with `contracts.cue`.
- **Risk:** the GC behaviour is Go's, not ours. A Go release can change it either way. A module that forgets the
  GC call grows to gigabytes; the host needs a memory limit per instance (wazero `WithMemoryLimitPages`) and must
  treat the limit as a fault (HUB1.4 W12).
- **For `se/`:** the guest library gets a GC rule and a context reset rule. HUB1.4 W9 must expect a load of about
  10 s on a new build. Two modules that both embed CUE (Process steps and templates) double the size and the
  compile. Each project keeps its own CUE version, which DEC-U44 wants.

### B. CUE native in a shared Go bridgehead, handed to modules as a call

The person's "Go bridgehead per module" idea: a native Go part in the host holds what wasm does slowly, and only
the wasm core reloads. Here the bridgehead is shared: the host links CUE (+8.9 MB stripped, SP2). A call `cue`
takes a model text, a definition and the data, and gives the findings of the walk. A module calls it like any door
(HUB1.4 W3, W5). The rules of a check (which template, which finding to report) stay in the wasm core, so they
still swap.

- **Cost:** native speed, 0.1 to 0.2 ms per check plus one copy each way. The module stays small. The model
  compile (41 ms for `contracts.cue`) can be cached in the host per model hash.
- **Risk:** the CUE version is the hub's, not the project's build. Two projects with two SE versions share one
  CUE. A CUE change that alters a finding then shows in both projects at once. The door also holds checker logic
  in the host, which DEC-U41 keeps free of element logic.
- **For `se/`:** a new door in `se/internal/host/`, named in the manifest of each checking module. The walk
  (`check.go`) moves to a host package. The SP2 rule to pin CUE stays; the hub's release test loads each fixture
  project's model.

### C. CUE in a separate native process per build

Each project's build has a small native `se-cue` program. The hub starts it on first use and talks to it over
stdin and stdout or over NATS.

- **Cost:** native speed plus a round trip, about 0.1 to 0.3 ms locally (not measured here). The process start is
  native, about 10 ms plus the model compile. One more binary per build, +9 MB.
- **Risk:** a second process per workspace goes against "one process on the machine" (DEC-U41). The hub must
  supervise it, as it supervises module faults.
- **For `se/`:** a door in the host that forwards to the process; a small `cmd/se-cue`. The project keeps its own
  CUE version.

### D. A smaller checker in the module

SE compiles each template to a plain form at install time, natively (the SP2 own JSON Schema walker). The module
checks items against that form with small Go code and no CUE.

- **Cost:** a small, fast module; no CUE at run time. The install step grows.
- **Risk:** two code paths that must agree. SP2 found that CUE's own schema export was wrong for derived templates,
  so the plain form only covers the subset the walker knows. Steps with parameters (PS1.1) need CUE's
  unification at resolve time, so D does not cover PS1.
- **For `se/`:** an export step in the module build (HUB1.4 W18), a schema walker and a small validator. PS1 still
  needs A, B or C.

## The options against the criteria

The criteria come from the person: hot swap, crash isolation, Windows, speed, memory per instance.

| Criterion | A. CUE in the module | B. Go bridgehead | C. Separate process | D. Smaller checker |
|---|---|---|---|---|
| Hot swap | Yes, the whole checker; about 0.35 s from cache, 9 s after a new build | The core swaps in milliseconds; CUE and the walk swap only with the hub | Yes, by a restart of the process | Yes; the plain form swaps with the templates |
| Crash isolation | Yes, wazero traps; a memory limit is necessary | A panic in CUE is in the hub; the call must recover it (a `recover` per call); an endless loop in CUE is not stopped | Yes, an OS process | Yes |
| Windows | Expected the same (pure Go, no cgo); not measured | The same as the hub | A second binary and its start on Windows; not measured | Expected the same |
| Speed per check | 2 to 4 ms (p95 up to 7 ms) | 0.1 to 0.2 ms plus a copy | Native plus a round trip, not measured | Not measured; expected below 1 ms |
| Memory per instance | 36 MB at start; 32 MB with a context reset and a GC every 10 checks; gigabytes without | The module stays small; CUE models in the host, about 12 MB for both | One process, about 12 MB heap plus the Go runtime | Small |
| Covers PS1 (steps with parameters) | Yes | Yes | Yes | No |

The CUE unifier is the code that changes least often in this element. The templates and the finding rules change
more. This is why a bridgehead loses little hot swap here.

## Open questions for the person

1. Must each project keep its own CUE version, as each keeps its own SE build? If no, B is the simple path.
2. Is a first load of about 10 s after each new build acceptable, if the hub answers "starting, ask again"?
3. Is 108 MB of compile cache per SE build acceptable in the state folder, and who cleans old builds?
4. Should Process steps and templates be one module, so CUE is in one module only?
5. Option C was not measured here. If the answer to 1 is yes, should a short follow-up measure the round trip?

Not measured: Windows; host functions (the guest has none); the wazero interpreter engine; TinyGo.
