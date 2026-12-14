---
title: "Hub Pugh matrix: how SE's elements run and talk"
obs: {bless: pending}
---

# How SE's elements run and talk (the hub)

Bottom line: the matrix suggests option B. Keep the NATS hub with one account per workspace. Run each element as its
own process, once per workspace, shared by every SE instance of that workspace. A restart is the swap.

B, G and H pass every hard gate, and B has the highest total of the three. B also has the highest total when the
gates are lifted. It holds
under the sensitivity check, with one exception. If crash isolation and hot swap get weight 1 each, the datum A wins
on totals. But A fails three hard gates. This note does not decide. The person and the integrator decide.

## Current situation

SE has one hub per machine: an embedded NATS server in a detached `se hub` process (DEC17, spike SP1). Each workspace
has its own NATS account, and a token selects the account. Workspaces cannot see each other (SP1 prediction 3).

DEC-U41 put the elements into the hub process, compiled in, and started per workspace on first use. The person then
asked for hot swap. Go cannot unload code, and the plugin package does not work on Windows. So DEC-U44 chose
WebAssembly modules (wazero) in the hub, with NATS only as the outside door. HUB1.4 is written for DEC-U44 but is
not blessed.

The code in `se/` has the NATS hub with accounts (`se/internal/hub/`, 2,058 lines). The elements are Go packages
behind ports (Log, Items, Help, version control, the clock). Nothing starts them in the hub yet. There is no wazero
code in `se/`.

## The problem

Four spikes since DEC-U44 show costs of the WebAssembly line:

- A module cannot run a long job and answer short asks at the same time, unless the job is sliced (spike A).
- A wasm index of 50,000 items builds in 30 s and answers a common text query in 183 ms. Native Go takes 1.05 s and
  44 ms (spike C).
- A Go bridgehead next to a wasm core is fast. But a fatal Go error in it stops the whole hub (spikes A and C).
- NATS is 12.8 MB of the 18.3 MB `se` binary, and a browser cannot use it (spike B).

The person asked to open the question again: "Open yourself up to all the options. Maybe we rediscover that the
old solution was the best." Two points of the person change the frame. NATS accounts give workspace separation for
free. And module processes are acceptable if they start once per workspace, not once per SE instance.

## What others do

- A widely used Go plugin library runs each plugin as a child process of the host and talks RPC over a local
  socket. Go cannot unload code, so a restart is the swap. Option G follows it.
- A common code editor runs all extensions of one window in one separate extension host process. A fault there does
  not stop the editor; a restart reloads all extensions.
- Language servers run one process per language per editor window. This is the per-instance pattern that gives many
  processes.
- Actor runtimes (Erlang/OTP) swap code in a running system and isolate each fault to one light process. They need a
  runtime made for it.
- NATS services: each service is a process in a queue group. A new copy joins before the old copy drains. This is
  the overlap swap measured for option B.
- quackitect, SE's predecessor, ran one index process, one IO process and one process per placed module. Its
  defaults give about 21 processes per project tree (count from code, not measured).
- Old SE ran about 12 processes per session and about 50 per machine (old SE issue #2355). Retro #2413 gives the
  cause: nine Python command groups, each its own process per checkout and session, "never designed".

```pugh
title: How SE's elements run and talk (the hub)
context: SE runs one hub per machine for many workspaces and SE instances; the person wants hot swap and crash isolation per element
concern: which process model and transport the hub and its elements use
criteria:
  - {key: g-swap, label: "Gate: hot swap of each element (1 = yes)", weight: 0, better: higher}
  - {key: g-crash, label: "Gate: a fault stops one element only (1 = yes)", weight: 0, better: higher}
  - {key: g-versions, label: "Gate: element versions per workspace (1 = yes)", weight: 0, better: higher}
  - {key: crash, label: "Crash containment", weight: 3, better: higher, kind: judged}
  - {key: swap, label: "Swap quality", weight: 2, better: higher, kind: judged}
  - {key: separation, label: "Workspace separation", weight: 2, better: higher, kind: judged}
  - {key: procs, label: "Processes per machine (3 workspaces, 5 instances, 5 elements)", weight: 2, better: lower, floor: 15}
  - {key: index, label: "Index text query at 50,000 items, p50 (ms)", weight: 2, better: lower, tolerance: 0.2}
  - {key: doors, label: "Only doors touch the outside", weight: 2, better: higher, kind: judged}
  - {key: code, label: "Fit with built code, undo cost", weight: 2, better: higher, kind: judged}
  - {key: simplicity, label: "Simplicity", weight: 2, better: higher, kind: judged}
  - {key: cue, label: "CUE check of one item, p50 (ms)", weight: 1, better: lower, floor: 1}
  - {key: memory, label: "Memory, 3 workspaces x 5 elements, one checks with CUE (MB)", weight: 1, better: lower, floor: 100}
  - {key: latency, label: "Short ask from outside, p99 (µs)", weight: 1, better: lower, floor: 1000}
  - {key: size, label: "se binary plus modules, stripped (MB)", weight: 1, better: lower, tolerance: 0.2}
  - {key: profiling, label: "Profiling per element", weight: 1, better: higher, kind: judged}
  - {key: languages, label: "Elements in other languages", weight: 1, better: higher, kind: judged}
  - {key: windows, label: "Windows risk", weight: 1, better: higher, kind: judged}
gates:
  - {criterion: g-swap, min: 1, why: "The person asked for hot swap in editable mode (DEC-U44); a hub restart stops every workspace"}
  - {criterion: g-crash, min: 1, why: "DEC-U44 and the person: a module crashes by itself"}
  - {criterion: g-versions, min: 1, why: "DEC-U11: several clones on one machine run different builds"}
  - {criterion: index, max: 100, why: "Q21.a to Q21.c: a search answers within 100 ms* at 50,000* items"}
  - {criterion: latency, max: 50000, why: "The hook budget of 50 ms (HUB1.4, DEC-U44)"}
  - {criterion: cue, max: 5, why: "SP2: one item checks within 5 ms on every save"}
  - {criterion: procs, max: 50, why: "Old SE reached about 50 processes per machine; that was the problem (issue #2355)"}
datum: {prefer: [A]}
candidates:
  - key: A
    label: "NATS hub, elements compiled in (DEC-U41)"
    short: "Compiled in"
    what: "Keep what we have: one NATS hub per machine with one account per workspace; every element is Go code compiled into the hub and started per workspace on first use; no hot swap."
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, index: 43.8, cue: 0.19, memory: 58, latency: 320, size: 27.2}
    marks:
      crash: 0
      swap: 0
      separation: 0
      doors: 0
      code: 0
      simplicity: 0
      profiling: 0
      languages: 0
      windows: 0
    wins: "One process per machine; fastest index (native, 4 workers); the code exists; simplest to run and to test."
    losses: "No hot swap: a change of any element needs a hub restart, which stops every workspace. A fatal Go error in any element stops the hub. One element version per machine, against DEC-U11. An index build with 4 workers stalls other calls by up to 16 ms (spike C)."
    success: "HUB1.4 (second design input) starts the elements in the hub, and the person accepts a hub restart per change."
  - key: B
    label: "NATS hub, one process per element and workspace"
    short: "Process per workspace"
    what: "The NATS hub with accounts stays; the hub starts each element as its own process on first use, once per workspace, and every SE instance of that workspace shares it; a new process joins before the old one drains, so a restart is the swap."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 16, index: 60.6, cue: 0.19, memory: 178, latency: 420, size: 27.2}
    marks:
      crash: {mark: 2, because: "An OS process isolates every fault, also a fatal Go error, a stack overflow and out of memory. Measured: a crashed element restarts at the next ask in 5.1 to 6.6 ms (p50), and the other element answers (hub-options bench, part 5). The hub holds only NATS and the supervisor."}
      swap: {mark: 2, because: "Measured overlap swap: new version answers 5.1 to 6.2 ms after the swap request, 0 failed requests, longest gap 1.7 to 2.1 ms (p50) while a caller asks every 1 ms. Any element swaps, the index too; the index process restarts from its saved index in 1.3 s at 50,000 items (spike C)."}
      separation: {mark: 1, because: "Same NATS accounts as A (SP1 prediction 3). In addition each element process holds the data of one workspace only, so a fault or a memory bug cannot cross to another workspace."}
      doors: {mark: 0, because: "As A: a process can import os, so the rule holds by the AT1.5 import check, not by construction. A compiled-in element can do the same."}
      code: {mark: -1, because: "Keeps daemon.go, real.go, book.go and every element package. Adds a supervisor in the hub (start, swap, reap, crash limit) and one entry point `se serve <element>`. Undo is cheap: the element code stays a Go package behind ports and can go back into the hub."}
      simplicity: {mark: -1, because: "A process lifecycle to own: start claim, swap, restart limit, exit when the hub goes. Old SE failed here with orphans (an orphaned hook process hung 18 minutes, retro #2326)."}
      profiling: {mark: 2, because: "Each element has its own pprof and its own CPU and memory in the OS (spike B door table)."}
      languages: {mark: 1, because: "A Python element is the same as any element: a NATS client in its own process. DEC-U41's exception becomes the rule."}
      windows: {mark: -1, because: "Not measured on Windows. Old SE had about 110 hidden Windows failures and 'Windows refused to replace the shared binary' (retro #2326, #2413). A swap must start the new build from a new path."}
    wins: "Passes every gate. Real crash isolation and hot swap with plain Go, no wasm toolchain. The index process does not stall the hub during a build (0.1 ms against 16 ms, spike C). Keeps the accounts and the code built."
    losses: "16 processes for 3 workspaces and 5 elements (37 with 12 elements). About 8 MB per empty element process. A hard kill loses the request in flight until the caller's timeout; only the overlap swap loses none."
    success: "On Windows 11 and Linux, 3 workspaces with 5 SE instances each run 1 hub plus one process per element and workspace; an element swaps with no failed request; a killed element restarts at the next ask."
  - key: C
    label: "Wasm modules in the hub, NATS door (DEC-U44)"
    short: "Wasm, NATS door"
    what: "DEC-U44 as written: each element is a wazero module, one instance per workspace, in the hub process; NATS is the door for everything outside."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 1, index: 183, cue: 4.1, memory: 517, latency: 950, size: 50.2}
    marks:
      crash: {mark: 1, because: "A module trap returns an error and the host stays up (wasm spike). The host is still one process: a host bug stops all workspaces, and the host GC stalled other calls by 0.5 to 260 ms during a wasm build (spike C)."}
      swap: {mark: 1, because: "5.8 ms per swap (wasm spike), but the instance state goes: the index builds again, 30 s at 50,000 items (spike C). A new build of the CUE module compiles for about 9 s before it answers (spike D)."}
      separation: {mark: 0, because: "Accounts at the door as A; inside the hub, one instance per workspace, routed by host code."}
      doors: {mark: 2, because: "By construction: the module gets only the doors that its manifest names (HUB1.4 W5)."}
      code: {mark: -2, because: "Adds wazero and a guest library; every element moves behind it. Items' watcher goroutines become host timers (W4). Version control cannot run git in a module, so it needs a door. Long jobs need slices (spike A). Hard to undo once the elements are wasm."}
      simplicity: {mark: -1, because: "A second build target, a guest ABI, cycle refusal, slices or worker instances. A CUE module needs a forced guest GC and a new CUE context every 1,000 checks, or its memory grows to 2.5 GB (spike D). The hub stays one process."}
      profiling: {mark: 1, because: "The host times each call and sees linear memory (W15); no pprof inside a module."}
      languages: {mark: 0, because: "As A: another language attaches over the NATS door."}
      windows: {mark: 0, because: "wazero is pure Go, no cgo (W19). Not measured on Windows."}
    wins: "One process per machine; doors by construction; hot swap and versions per workspace in one process."
    losses: "Fails the index gate at 50,000 items (183 ms, 30 s build). JSON 12 times slower than native. CUE in wasm works with findings equal to native, but a check takes about 25 times as long and the module is 29 MB (spike D)."
    success: "A 50,000 item index answers within 100 ms in a module, and the hub stays calm during its build."
  - key: D
    label: "Wasm modules, socket and HTTP door, no NATS"
    short: "Wasm, no NATS"
    what: "As C, but NATS goes: a unix socket door for processes and an HTTP door for pages (spike B option B); the token book maps a token to a workspace."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 1, index: 183, cue: 4.1, memory: 513, latency: 850, size: 42}
    marks:
      crash: {mark: 1, because: "As C."}
      swap: {mark: 1, because: "As C."}
      separation: {mark: -1, because: "No broker accounts: SE's own door and host code keep workspaces apart. A bug in the routing can leak, where NATS refuses by account (SP1)."}
      doors: {mark: 2, because: "As C."}
      code: {mark: -2, because: "C, plus replace daemon.go and the NATS part of real.go (about 180 lines) with a door of 300 to 400 lines, and change book.go (spike B)."}
      simplicity: {mark: -1, because: "Removes NATS, but SE owns a frame protocol, subscriptions and outside responders."}
      profiling: {mark: 1, because: "As C."}
      languages: {mark: -1, because: "CPython on Windows has no AF_UNIX (spike B, not run); a Python element needs a TCP or HTTP fallback."}
      windows: {mark: -1, because: "AF_UNIX on Windows not run; the socket path limit of about 108 characters."}
    wins: "Smallest binary (NATS is 12.8 MB); one door form for processes; pages get the HTTP door they need anyway."
    losses: "Fails the index gate like C. Gives up the accounts that the person values."
    success: "As C, and workspace separation tests pass on SE's own door."
  - key: E
    label: "Go bridgehead plus wasm core per module"
    short: "Bridgehead"
    what: "Each module has a native Go part compiled into the hub (I/O, goroutines, the index) and a wasm core with the rules; only the core swaps."
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, index: 56.6, cue: 0.19, memory: 313, latency: 950, size: 30.8}
    marks:
      crash: {mark: 0, because: "The core is isolated, but a fatal Go error in a bridgehead stops the hub (measured: concurrent map writes, spike A). The risky code, I/O and the index, sits in the bridgehead."}
      swap: {mark: 1, because: "Core swap 6 to 16 ms, the index stays (spikes A, C). A bridgehead change needs a new hub."}
      separation: {mark: 0, because: "As C."}
      doors: {mark: 0, because: "The core is closed, but the bridgehead holds the I/O, by convention."}
      code: {mark: -2, because: "Two halves per module in two forms, a contract between them, and a bridgehead register in the host (spike C option 5)."}
      simplicity: {mark: -2, because: "Two kinds of code per module, plus all of C."}
      profiling: {mark: 0, because: "Mixed: the bridgehead is in the host profile, the core time per call."}
      languages: {mark: 0, because: "As C."}
      windows: {mark: 0, because: "Plain Go plus wazero."}
    wins: "Fast queries with a swappable core (39 µs by id at 50,000 items, pass core)."
    losses: "Fails the swap, crash and versions gates for the bridgehead part: two projects share one set of bridgeheads."
    success: "Bridgeheads change so seldom that a hub restart per change is acceptable."
  - key: F
    label: "Mixed: core elements compiled in, process modules over NATS"
    short: "Mixed"
    what: "Log, Help and the clock stay compiled into the hub; Items (the index) and version control run as processes per workspace over NATS, as in B."
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 7, index: 60.6, cue: 0.19, memory: 105, latency: 420, size: 27.2}
    marks:
      crash: {mark: 1, because: "The risky parts (index, git, Python) are processes; a fatal error in a compiled-in element still stops the hub."}
      swap: {mark: 1, because: "Process elements swap as in B; compiled-in elements need a hub restart."}
      separation: {mark: 0, because: "As A."}
      doors: {mark: 0, because: "As A."}
      code: {mark: -1, because: "As B for two elements only."}
      simplicity: {mark: -2, because: "Two kinds of element with two lifecycles; a rule for which kind each element is."}
      profiling: {mark: 1, because: "Full for the process elements, shared for the others."}
      languages: {mark: 1, because: "As B."}
      windows: {mark: -1, because: "As B, for fewer processes."}
    wins: "Fewer processes than B (7); the hub stays calm during an index build."
    losses: "Fails the swap, crash and versions gates for the compiled-in elements."
    success: "The person accepts a hub restart for a change of Log, Help or the clock."
  - key: G
    label: "Child processes over RPC, no broker (plugin-library style)"
    short: "Plugin children"
    what: "The hub starts each element as its own child process per workspace and talks RPC to it over a pipe or socket, as a widely used Go plugin library does; the hub routes and separates workspaces in its own code."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 16, index: 60.6, cue: 0.19, memory: 193, latency: 450, size: 19}
    marks:
      crash: {mark: 2, because: "As B: an OS process per element and workspace."}
      swap: {mark: 2, because: "The hub can start the new child before it stops the old one. Expected, not measured."}
      separation: {mark: 0, because: "Process per workspace (as B), but no accounts: the hub's own routing separates."}
      doors: {mark: 0, because: "As B."}
      code: {mark: -2, because: "Replaces the NATS hub, the token book and the route code with RPC and own routing; outside clients and pages need yet another door."}
      simplicity: {mark: -2, because: "SE owns routing, subscriptions, separation and the process lifecycle."}
      profiling: {mark: 2, because: "As B."}
      languages: {mark: 0, because: "Other languages need the RPC stubs."}
      windows: {mark: -1, because: "As B."}
    wins: "Process isolation without a broker; the children end with the hub."
    losses: "Rebuilds what NATS gives (accounts, routing, outside clients). Memory and process count as B. Size is an estimate."
    success: "The RPC layer plus own routing stays smaller than the NATS code it replaces."
  - key: H
    label: "Wasm modules plus the index as a process"
    short: "Wasm plus index process"
    what: "DEC-U44 for the small elements, with the index in its own process per workspace over NATS (spike C option 3)."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 4, index: 60.6, cue: 4.1, memory: 490, latency: 950, size: 50.2}
    marks:
      crash: {mark: 1, because: "Wasm traps and the index process are isolated; the host is one process for the other elements (as C)."}
      swap: {mark: 1, because: "Wasm swap 5.8 ms; the index process keeps its index and restarts from it in 1.3 s at 50,000 items. A new build of the CUE module compiles for about 9 s (spike D)."}
      separation: {mark: 0, because: "As C."}
      doors: {mark: 1, because: "By construction for wasm modules; by convention for the index process."}
      code: {mark: -2, because: "All of C for the small elements, plus a supervisor for the index process."}
      simplicity: {mark: -2, because: "Two element kinds: wasm and process."}
      profiling: {mark: 1, because: "As C, full for the index."}
      languages: {mark: 0, because: "As C."}
      windows: {mark: -1, because: "As B for the index process."}
    wins: "Passes every gate with 4 processes; doors by construction for most elements."
    losses: "Two element kinds and the full wasm toolchain; 12 times slower JSON in the small elements."
    success: "The small elements stay small enough that wasm speed and memory do not matter."
checklist:
  - {item: "Class or case", answer: "Decides the process model of every element, not of one element; the index placement follows from it (tab The index).", pass: true}
  - {item: "Is the problem real", answer: "Hot swap failed with Go (plugin package, no Windows); spikes A to C measured the costs of the wasm line; old SE's process count is recorded (issue #2355).", pass: true}
  - {item: "Keep what we have", answer: "The datum A is DEC-U41 on the NATS hub with accounts, the state of `se/`.", pass: true}
  - {item: "A named loser", answer: "Each option has its losses and its gate verdicts; A, E and F fail three gates, C and D fail the index gate.", pass: true}
  - {item: "Fair criteria", answer: "Criteria come from records, budgets and the person's words (tab Requirements); measured ones from the spikes and the hub-options bench. G's size and memory and C's to H's memory are estimates from spike numbers.", pass: true}
  - {item: "Right before cheap", answer: "Effort to build is in 'fit with built code', weight 2; it does not decide alone.", pass: true}
  - {item: "What if", answer: "Tripwire: on Windows 11 a module process start or swap exceeds 50 ms, or the processes per machine exceed 50; fallback: F or H.", pass: true}
  - {item: "Undo cost", answer: "B keeps every element as a Go package behind ports, so an element can go back into the hub. C, D, E and H move code behind a guest ABI that is hard to undo.", pass: true}
  - {item: "Consistency", answer: "B replaces DEC-U44 and the 'one SE process on the machine' part of DEC-U41; DEC17, DEC-U11 and AT1.5 hold.", pass: true}
checklistWeight: 3
```

## Requirements

Each requirement with its source. "Gate" means a hard gate in the matrix.

| # | Requirement | Source | Gate |
|---|---|---|---|
| R1 | Hot swap of an element in editable mode, without a stop of other elements or workspaces | The person; DEC-U44; HUB1.4 W14 | yes |
| R2 | A fault in an element stops that element only | DEC-U44; the person: "crashes by itself" | yes |
| R3 | Workspaces cannot see each other | DEC17; SP1 prediction 3; the person's point 1 | all options pass; judged in "Workspace separation" |
| R4 | Each workspace runs the element versions of its own build | DEC-U11 ("Rejected: one version per machine") | yes |
| R5 | A hook answers within 50 ms | HUB1.4; DEC-U44; `TestRealHookTime` budget 471.7 M instructions | yes, max 50,000 µs |
| R6 | Search, link and state queries within 100 ms* at 50,000* items | Q21.a to Q21.c (`ch6/i2/verification.md`) | yes, max 100 ms |
| R7 | An outside edit reaches the index and the hub within 1 s | Q21.d; IT test in `ch6/i2/verification.md` | no: the patch update (spike C) fixes it in every option |
| R8 | Runs on Windows 11 and Ubuntu LTS | Q12 | no: nothing is measured on Windows; judged as "Windows risk" |
| R9 | Few processes per machine; once per workspace, not once per SE instance | The person's point 2; old SE issue #2355 (about 12 per session, 50 per machine) | yes, max 50 |
| R10 | Memory | No budget; spike C index sizes | no |
| R11 | The hub answers at once; "starting, ask again in N s" | DEC-U41; HUB1.4 W9 | no: every option can |
| R12 | Profiling per element | DEC-U44; HUB1.4 W15 | no |
| R13 | Add an element at run time | Spike A requirement list | no: the same mechanism as R1 |
| R14 | Provisional components in other languages (Python) | DEC-U41 | no |
| R15 | Pages need HTTP | Spike B (a browser cannot use NATS) | no: every option needs an HTTP door |
| R16 | Binary size: NATS adds under 15 MB | SP1 prediction 6 | no |
| R16a | One item checks with CUE within 5 ms, on every save | SP2 (`spikes/cue/note.md`) | yes, max 5 ms |
| R17 | Only doors touch the outside | AT1.5; Q11.d; DEC-U44 | no |
| R18 | Code already built in `se/` | This decision | no |
| R19 | Simplicity | CR-18 | no |
| R20 | Undo cost | Old SE's checklist | in the checklist |
| R21 | Every refusal names cause and remedy | Q5 | no: every option can |
| R22 | Every log line on one clock | Q14 | no: every option can |

## What each option breaks in se/

Today `se/` has the NATS hub (`internal/hub/`, 2,058 lines). Only `daemon.go` and `real.go` import NATS. The
elements are packages: Log 572 lines, Items 1,504, Help 301, version control 445, the clock in `internal/io/`.

- **A:** nothing. HUB1.4's second design input adds the activation in the hub.
- **B:** nothing removed. Adds a supervisor in the hub and an entry point `se serve <element>`. The element process
  can be the same `se` binary, so no binary is added. Element packages stay as they are.
- **C:** adds wazero and a guest library. Every element moves behind it. Items' `watch.go` loses its goroutine and
  timer. Version control needs git through a door. Long jobs need slices.
- **D:** all of C, and the NATS files plus `book.go` are replaced by a socket door.
- **E:** all of C, and each module splits in a bridgehead and a core. Items splits along `index.go` and `item.go`.
- **F:** B for Items and version control; A for the others.
- **G:** replaces the NATS hub with RPC and own routing; the elements stay as in B.
- **H:** C for Log, Help and the clock; B for Items.

## Measurements

New numbers come from `spikes/hub-options/` (three runs, the range is given). The other numbers come from the spikes
named in each mark. The machine is a managed Linux cloud container with 4 cores. It is not the reference machine.
Windows is not measured.

| Measure (option B) | Result |
|---|---|
| Element process: exec, NATS connect, subscribe, ready | 3.9 to 4.4 ms p50, 5.1 ms p99 |
| Cold start of an element, caller's view (no responders, start, answer) | 4.4 to 5.0 ms p50, 6.0 ms p99 |
| 2 KB round trip to an element process | 222 to 290 µs p50, 374 to 478 µs p99 |
| 2 KB round trip to an element in the hub (A) | 140 to 151 µs p50, 296 to 336 µs p99 |
| 12 empty element processes | 94 MB in total, 7.7 to 8.1 MB each; hub 22 MB |
| Overlap swap: request to first answer of the new version | 5.1 to 6.2 ms p50; 0 failed requests; longest gap 1.7 to 2.1 ms p50 |
| Hard swap (kill, then start) | 1 to 5 failed requests; the request in flight waits for the caller's timeout (2 s here) |
| A crashed element, next ask to answer | 5.1 to 6.6 ms p50; the other element answers |
| 3 workspaces, 5 SE instances each, 5 elements | 15 element processes, not 75; 142 MB with the hub; all 15 instances served in 54 to 65 ms |
| The same with 12 elements | 36 element processes, not 180; 309 to 310 MB |
| Stripped sizes | hub 14.9 MB; element process 5.9 MB (Windows 15.5 and 5.9 MB) |

CUE numbers come from spike D (`spikes/cue-wasm/`). A check of one item takes 0.08 to 0.20 ms native and 2.1 to
4.4 ms in wasm, with byte-equal findings. The CUE module is 29 MB, compiles in about 9 s, and its compile cache
holds 108 MB per build. Native CUE adds 8.9 MB to `se` (SP2), so A, B, E, F and G carry it in the binary.

Estimates in the matrix: memory of C, D, E and H is 22 MB plus 17 MB per wasm instance. An instance has 8 MB
linear memory and 9 MB Go heap (spike A). G's memory and size are estimates.

wazero adds 3.6 MB to a stripped binary (measured here). D's size is 5.5 MB without NATS, plus wazero, the socket
door and an HTTP door for pages.

The memory row adds the CUE element per workspace: 12 MB heap native, 80 MB per wasm instance (36 MB linear
memory and 44 MB host heap, spike D). The memory row has no index in it. The index takes 300 MB native and 824 MB in wasm at 50,000 items (spike C).

## The index

The person asked to keep two things apart. The process model is the names that elements register and the functions
they share. The index is the warm model over the files. They separate in part. The process model limits where
the index can live:

- With A, the index is native in the hub (spike C option 1). A fault stops the hub; a build stalls calls by 16 ms.
- With B, F, G and H, the index is an element process like any other (spike C option 3). It answers queries in
  about 80 µs more than native, restarts in 1.3 s from its saved index, and does not stall the hub.
- With C and D, the index is a wasm module (spike C option 2). It fails R6 at 50,000 items. C with the index moved
  out is H.
- With E, the index is the bridgehead (spike C option 5).

Every access to the index is a query: by id, by kind, by link, by text, and the `items/changed` event. No name
reads all items. This rule holds in every option, because it is a rule of the names, not of the placement.

In every placement the patch update must come first. One changed file starts a full derive of 0.74 s at 50,000
items today; a patch takes 71 µs (spike C).

## Old SE's processes

The person remembered "about 12 processes per SE instance". The records agree.

- Old SE issue #2355 ("one kern for components") gives "about 12 per session and 50 per machine".
- Retro #2413, finding 26, gives the cause: nine Python command groups, each its own process per checkout and
  session, started through `uv`. They were "never designed".
- Old SE's `wiring.toml` lists the nine groups. The Go core with embedded NATS ran once per checkout. Each cloud
  session had its own checkout, so each session had its own core.
- Related costs in retro #2326: a test battery reached 67 to 76 processes, and an orphaned hook process hung 18
  minutes. Hooks that started `uv` and Python made a commit take 94 s.
- quackitect ran one index process, one IO process and one process per placed module. That is about 21 processes per
  project tree, counted from its code (`spec/wiring.yaml`, `src/quack/placements.go`), not measured.

The difference to option B: old SE started its processes per session and per checkout. B starts them once per
workspace, and all SE instances of the workspace share them. Measured: 3 workspaces with 5 instances each give 15
element processes for 5 elements, not 75.

## Sensitivity

Totals with the gates lifted (weight times mark): B +5, A 0, G −1, F −5, C −6, D −10, E −11, H −11. With the gates,
only B, G and H fit. B leads G by 6 and H by 16. B wins all of the page's seeded weight draws within ±1.

- B leads A by 5. B's gains are crash containment (+6), swap quality (+4), separation (+2) and profiling (+2).
- If the weights of crash containment and swap quality both fall to 1, B's total is −1 and A leads. This is the
  person's choice: is hot swap worth processes? A still fails three gates.
- G ties B only if the size weight goes from 1 to 7. H ties B only if the doors weight goes from 2 to 18. The page
  calls both changes not reasonable.
- One-step marks: if B's simplicity or Windows mark falls by one, B still leads A and G.
- The CUE numbers of spike D lower C, D and H further: a CUE check takes about 25 times native in wasm, and
  the CUE module needs a forced GC.

## Weak points of B

1. **Windows is not measured.** Process start, the overlap swap and a locked binary on Windows are open. Old SE had
   Windows trouble with exactly these (retro #2326, #2413).
2. **A crash loses the request in flight until its timeout.** NATS core gives no error when a responder process
   dies. The caller waits its full wait (5 s in `Bus.Call`). A swap must always overlap, never kill first.
3. **More processes and memory.** 16 processes and 142 MB for 3 workspaces with 5 empty elements, against 1 and 22
   MB for A. An element process must end when its hub ends, or it becomes an orphan as in old SE. That exit is not
   built or measured.
