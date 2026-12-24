---
title: "Hub Pugh matrix: how SE's elements run and talk"
obs: {bless: pending}
---

# How SE's elements run and talk (the hub)

Bottom line: the matrix suggests option B, as the person reshaped it. Keep the NATS hub with one account per
workspace. Run one process per module version per machine, locked so that no second copy can start, and shared by
every workspace that uses that version.

A module holds no handle to a workspace. The hub pushes declared inputs and writes declared outputs; a module that
must read more gets a capability that dies with the request. Private state lives in a sidecar per workspace and
module in the hub. The index is one module per machine over declared folders. Claims die with their claimer.

B, I (one process per element and workspace), G and H pass every hard gate. B has the highest total, +4; I has −1.
The choice holds: B wins all seeded draws within ±1. No single weight makes I tie B.

If crash containment falls from 3 to 1, B ties the datum A, but A fails three hard gates. No outside system is a
better fit to adopt; NATS (already in) stays the one dependency. This note does not decide.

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
  - {key: g-swap, label: "Gate: hot swap of each element (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: g-crash, label: "Gate: a fault stops one element only (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: g-versions, label: "Gate: element versions per workspace (1 = yes)", weight: 0, better: higher, floor: 1}
  - {key: crash, label: "Crash containment", weight: 3, better: higher, kind: judged}
  - {key: swap, label: "Swap quality", weight: 1, better: higher, kind: judged}
  - {key: separation, label: "Workspace separation", weight: 2, better: higher, kind: judged}
  - {key: procs, label: "Processes per machine (3 workspaces, 11 elements, the index)", weight: 2, better: lower, floor: 15}
  - {key: index, label: "Index text query at 50,000 items, p50 (ms)", weight: 2, better: lower, tolerance: 0.2}
  - {key: doors, label: "Only doors touch the outside", weight: 2, better: higher, kind: judged}
  - {key: code, label: "Fit with built code, undo cost", weight: 2, better: higher, kind: judged}
  - {key: simplicity, label: "Simplicity", weight: 2, better: higher, kind: judged}
  - {key: cue, label: "CUE check of one item, p50 (ms)", weight: 1, better: lower, floor: 1}
  - {key: memory, label: "Memory, 3 workspaces, 11 elements, one checks with CUE (MB)", weight: 1, better: lower, floor: 100}
  - {key: ixmem, label: "Index memory, 3 work trees of one 50,000 item repository (MB)", weight: 1, better: lower, floor: 100}
  - {key: latency, label: "Short ask that reads one value, p99 (µs)", weight: 1, better: lower, floor: 1000}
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
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, index: 43.8, cue: 0.19, memory: 58, ixmem: 902, latency: 320, size: 27.2}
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
    label: "NATS hub, one process per module version, shared by workspaces"
    short: "Process per version"
    what: "The NATS hub with one account per workspace stays; each module version runs as one process per machine in an account of its own, locked so that no second copy can start, and every workspace that uses that version imports its service; a module holds no handle to any workspace: the hub pushes the declared inputs with each request and writes the declared outputs (pure function), and a module that must read more uses a capability that the hub binds to the request and revokes with the answer; private state lives in a sidecar per workspace and module in the hub; the index is one module per machine over the folders that workspaces declare; claims tie each resource to its claimers and die with them; a swap starts the new version, moves the workspaces, and drains the old one."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 13, index: 60.6, cue: 0.19, memory: 156, ixmem: 386, latency: 987, size: 27.2}
    marks:
      crash: {mark: 2, because: "An OS process isolates every fault, also a fatal Go error and out of memory. A crashed module restarts at the next ask in about 5 ms; its values and its sidecar state are in the hub, so nothing is lost but the ask in flight (bench2 parts 2 and 6). A crash stops that module for every workspace on that version. A crash of the index stops queries for every folder until it restarts."}
      swap: {mark: 2, because: "Measured per version: ws1 moves to v2 in 5.8 to 7.2 ms (p50; two account reloads of about 1 ms each), 0 failed requests in ws1 and ws2, and ws2 stays on v1 (bench2 part 4). The sidecar state survives the swap (part 6). The new version claims before the old drains, so a shared resource never reaches zero claims (part 7: lowest count 1 in 10 of 10 swaps)."}
      separation: {mark: 1, because: "Accounts as A, and mechanical inside shared modules: a module account imports no process model, so a module reaches a workspace only through the inputs the hub pushed or a capability that the hub revokes with the answer (bench2 part 8: a kept capability is refused, a named workspace has no responders). Left: a module can carry data in its memory from one request to the next; I has no such path. The index is no boundary: any workspace may declare any folder."}
      doors: {mark: 0, because: "As A: a process can import os, so the rule holds by the AT1.5 import check, not by construction."}
      code: {mark: -1, because: "Keeps daemon.go, real.go, book.go and the element packages. Adds a supervisor, an account per module version with a config reload, and the process model service per workspace. Elements that hold state today must move it into the process model (not counted). Undo is cheap: an element stays a Go package behind ports."}
      simplicity: {mark: -1, because: "A process lifecycle (start, swap, idle stop, exit with the hub), an account per module version, sidecars and a claim registry fed by the server's disconnect events. Fewer processes than one per workspace; a module process ends when its connection closes, so it does not outlive the hub."}
      profiling: {mark: 2, because: "Each module version has its own pprof and its own CPU and memory in the OS. Per workspace, the module must label its own time by the asking account."}
      languages: {mark: 1, because: "A Python module is a NATS client in its own account. DEC-U41's exception becomes the rule."}
      windows: {mark: -1, because: "Not measured on Windows. Old SE had about 110 hidden Windows failures and 'Windows refused to replace the shared binary' (retro #2326, #2413). A swap starts the new version from its own path, so no running binary is replaced."}
    wins: "Passes every gate. Crash isolation and hot swap with plain Go, no wasm toolchain. 12 module processes and about 97 MB for 11 modules and the index, for 1 or for 3 workspaces on the same versions; 4 processes and 33 MB with idle stop. One index for 3 work trees of a 50,000 item repository takes 386 MB, against 902 MB for 3 indexes."
    losses: "A pure-function ask takes 272 to 335 µs p50 and 493 to 601 µs p99; an ask with a capability read takes 471 to 568 µs p50 and 883 to 987 µs p99, against 246 to 269 and 404 to 466 µs inside the workspace account. A module can still carry data in its memory from one workspace's request to another's."
    success: "On Windows 11 and Linux, a machine runs 1 hub and at most one process per module version in use, the index included; a second workspace on the same versions adds no process; a module swaps per workspace with no failed request; a module restarted between two asks gives the same answers; no claim outlives its claimer."
  - key: C
    label: "Wasm modules in the hub, NATS door (DEC-U44)"
    short: "Wasm, NATS door"
    what: "DEC-U44 as written: each element is a wazero module, one instance per workspace, in the hub process; NATS is the door for everything outside."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 1, index: 183, cue: 4.1, memory: 772, ixmem: 2472, latency: 950, size: 50.2}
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
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 1, index: 183, cue: 4.1, memory: 768, ixmem: 2472, latency: 850, size: 42}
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
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 1, index: 56.6, cue: 0.19, memory: 641, ixmem: 902, latency: 950, size: 30.8}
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
    values: {g-swap: 0, g-crash: 0, g-versions: 0, procs: 7, index: 60.6, cue: 0.19, memory: 105, ixmem: 902, latency: 420, size: 27.2}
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
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 34, index: 60.6, cue: 0.19, memory: 344, ixmem: 902, latency: 600, size: 19}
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
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 4, index: 60.6, cue: 4.1, memory: 744, ixmem: 902, latency: 950, size: 50.2}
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
  - key: I
    label: "NATS hub, one process per element and workspace (B before the reshape)"
    short: "Process per workspace"
    what: "The NATS hub with accounts stays; the hub starts each element as its own process on first use, once per workspace, and every SE instance of that workspace shares it; a new process joins before the old one drains, so a restart is the swap."
    values: {g-swap: 1, g-crash: 1, g-versions: 1, procs: 34, index: 60.6, cue: 0.19, memory: 315, ixmem: 902, latency: 466, size: 27.2}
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
    losses: "34 processes for 3 workspaces and 11 elements (measured with 5 elements: 15 element processes). About 8 MB per empty element process. A hard kill loses the request in flight until the caller's timeout; only the overlap swap loses none."
    success: "On Windows 11 and Linux, 3 workspaces with 5 SE instances each run 1 hub plus one process per element and workspace; an element swaps with no failed request; a killed element restarts at the next ask."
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
| R6 | Search, link and state queries within 100 ms* at 50,000* items | Q21.a to Q21.c (`requirements/Q21.md`) | yes, max 100 ms |
| R7 | An outside edit reaches the index and the hub within 1 s | Q21.d; its verification in `requirements/Q21.md` | no: the patch update (spike C) fixes it in every option |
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
| R23 | A module keeps no state in its own process. Values live in the process model; private state lives in a sidecar per workspace and module, which survives a swap. Check: a module restarted between two asks gives the same answers. Disposable caches keyed by workspace are allowed | The person ("modules have no state"; "with 3 workspaces you have 3 state sidecars") | no: a check for B; bench2 part 6 shows it catches a counter in module memory and passes the same counter in the sidecar |
| R25 | Claims die with their claimer: a resource is free when its last claim is released. When a claimer's connection closes, the hub drops all its claims. In a swap the new version claims before the old one drains | The person (claims as a hub mechanism) | no: a check for B, bench2 part 7 |
| R27 | Never a second copy of a module version (or of the hub) by mistake. Two starts that race leave one copy, and a crash leaves no lock behind | The person ("what matters: never start a second copy by mistake") | no: every option can meet it with an OS lock; tested for B in bench2 part 9 |
| R28 | A module cannot reach another workspace's values, by mechanism, not by its code | The person; the integrator | no: judged in "Workspace separation"; bench2 part 8 |
| R26 | A workspace queries the index only for folders it declared. A query for another folder is refused with cause and remedy. A folder drops out when its last declaration is released. Two workspaces may declare the same folder | The person | no: a check for B, index-share |
| R24 | Every page reads on a phone about 412 px wide | DEC-U45 | no: a check of this page, see the last tab |

## What each option breaks in se/

Today `se/` has the NATS hub (`internal/hub/`, 2,058 lines). Only `daemon.go` and `real.go` import NATS. The
elements are packages: Log 572 lines, Items 1,504, Help 301, version control 445, the clock in `internal/io/`.

- **A:** nothing. HUB1.4's second design input adds the activation in the hub.
- **B:** nothing removed. Adds a supervisor in the hub, an entry point `se serve <element>`, an account per module
  version with a config reload, and the process model service per workspace. The module process can be the same `se`
  binary, so no binary is added. Elements that hold state must move it into the process model; not counted here.
- **C:** adds wazero and a guest library. Every element moves behind it. Items' `watch.go` loses its goroutine and
  timer. Version control needs git through a door. Long jobs need slices.
- **D:** all of C, and the NATS files plus `book.go` are replaced by a socket door.
- **E:** all of C, and each module splits in a bridgehead and a core. Items splits along `index.go` and `item.go`.
- **F:** B for Items and version control; A for the others.
- **G:** replaces the NATS hub with RPC and own routing; the elements stay as in B.
- **H:** C for Log, Help and the clock; B for Items.
- **I:** as B, without the accounts per version and the move of state.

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

The memory row adds the CUE element per workspace. It is 12 MB heap native and 80 MB per wasm instance (36 MB
linear memory and 44 MB host heap, spike D). The memory row has no index in it. The index takes 300 MB native and 824
MB in wasm at 50,000 items (spike C).

### Option B as reshaped (bench2)

`spikes/hub-options/cmd/bench2`, three runs, the range is given. The hub is inside the bench process. Modules are
empty and keep no state; the index process is a stand-in with no index.

| Measure | Result |
|---|---|
| The module sees who asked | Yes: the server sets `Nats-Request-Info` with the asking account (service import with `share: true`) |
| A client forges `Nats-Request-Info` naming another workspace | The server overwrites it; the module sees the real account |
| ws1 asks ws2's process model directly | No responders: ws2 exports its process model only to the module accounts |
| A workspace that does not import the module asks it | No responders |
| A module bug reads a workspace that shares its version (on purpose) | It works: the module account imports the process models of all its workspaces |
| The same bug reads a workspace on another version | No responders |
| 2 KB echo: shared module / module in the workspace account | 175 to 247 / 141 to 198 µs p50; 342 to 458 / 247 to 394 µs p99 |
| Read one value from the process model: shared / in the workspace account | 384 to 425 / 246 to 269 µs p50; 765 to 868 / 376 to 466 µs p99 |
| A module killed and restarted between two asks (R23) | Same answers in all runs; between kill and restart, "no responders" at once |
| 1 workspace, 11 modules plus one index (one per machine) | 12 processes, 96.5 to 96.8 MB, hub 22 MB |
| The same, idle stop, 4 modules in use | 4 processes, 32.8 to 33.1 MB |
| 3 workspaces on the same versions | 12 processes, 96.5 to 97.0 MB, hub 23 to 24 MB |
| The same, idle stop | 4 processes, 33.9 to 34.0 MB |
| 3 workspaces, ws3 editable with its own versions of 2 modules | 14 processes, 112.8 to 113.2 MB, hub 24 to 25 MB |
| The same, idle stop, 2 of the 4 modules in use with ws3's own versions | 6 processes, 50.2 to 50.5 MB |
| Swap per version: ws1 moves to v2, ws2 stays on v1 | 5.8 to 7.2 ms p50 to done; first v2 answer 7.1 to 7.8 ms; 0 failed requests in ws1 and ws2; ws2 got only v1 |
| Of which: reload that adds v2's account / that moves ws1's import | 0.92 to 1.03 / 0.73 to 0.82 ms p50 |
| Hub shutdown to module process gone | 0.50 to 0.55 ms p50; 0 of 30 processes left as orphans |
| Sidecar get / put, module to hub and back | 107 to 117 / 110 to 116 µs p50; 184 to 229 / 200 to 202 µs p99 |
| Sidecar after a swap | ws1's state reads the same through v2; v1 can no longer reach ws1's sidecar |
| No-state check (R23) | A counter in module memory fails (2 against 1); the same counter in the sidecar passes (2 and 2) |
| Claim of a killed process (SIGKILL) dropped by the hub | 0.6 to 1.6 ms p50, at most 1.8 ms (the server's disconnect event) |
| Claim of a process that drains and exits (SIGTERM) | 21.4 to 21.5 ms p50 (the drain) |
| Two SE instances claim one folder; one closes; the other releases | Count 2, then 1, then 0 |
| Swap with a claimed resource: v2 claims before v1 drains | Lowest count 1 in 30 of 30 swaps |
| Capability per request (part 8): client, hub, module, hub, module, hub, client | 471 to 568 µs p50, 883 to 987 µs p99 |
| Pure function (part 8): the hub reads the input, pushes it, writes the output | 272 to 335 µs p50, 493 to 601 µs p99 |
| A module reuses a capability of an earlier request | Refused: "no valid capability", with remedy |
| A module asks another workspace's process model by name, in capability mode | No responders: module accounts import no process model |
| 10 starts of one module version at once (part 9), 30 rounds | 1 copy runs each time; 9 exit, refused by the lock |
| The copy is killed; a new copy starts at once | It takes the lock; answers 5.1 to 5.8 ms p50 after the kill. No stale lock |

### One index for several work trees (index-share)

`spikes/hub-options/index-share`, three runs, 50,000 items (99 MB of Markdown), three work trees of the same commit,
4 workers. It reuses the parser of spike C. The shared index parses each file content once, keyed by its SHA-256.

| Measure | 3 separate indexes | 1 shared index |
|---|---|---|
| Memory after 3 trees | 902 MB | 386 MB |
| First tree: read, then parse and derive | 0.28 to 0.30 s, then 0.91 to 0.99 s | 0.28 to 0.29 s, then 0.82 to 0.86 s |
| 2nd and 3rd tree: read, then parse or hash, and derive | 0.28 to 0.31 s, then 1.00 to 1.14 s | 0.28 to 0.30 s, then 0.35 to 0.45 s; 0 files parsed |
| Text query, common word, p50 | 34 to 35 ms | 27 to 30 ms |
| Text query, rare word, p50 | 18 to 20 ms | 28 to 30 ms |
| Query by id | under 0.01 ms | under 0.01 ms |
| Remove one tree | free (the garbage collector) | 2.1 to 2.5 ms; 345 MB left |
| Remove the last tree | | 21 to 22 ms; 0 MB left |

The folder rule ran in the same program. ws1 declares and queries. ws2's query of an undeclared folder is refused
with "declare the folder first". ws2 declares the same folder with no second build. ws1 releases, and ws2 still
queries. ws2 releases last, and the folder drops out of the index.

For comparison, I (one process per element and workspace) gives 1 + 3 × 11 = 34 processes for 3 workspaces. The
first table measures it with 5 elements.

## What we take from outside

A background survey looked at eight systems against B's requirements (sources are the projects' own documents).
None fits well enough to adopt as a whole. NATS, already in SE, stays the one dependency.

| System | What matches B | What does not | Windows | Verdict |
|---|---|---|---|---|
| wasmCloud | Explicit links between components and providers, deny by default ([providers](https://wasmcloud.com/docs/concepts/providers/)) | v1 is no longer maintained; v2 is built for Kubernetes and runs host plugins in process ([v2](https://wasmcloud.com/blog/wasmcloud-v2-is-here/)); modules must be wasm | Native | Copy the pattern: explicit links as the model for workspace imports |
| Dapr | State held outside the app; turn-based actors give one writer per key ([actors](https://docs.dapr.io/developing-applications/building-blocks/actors/actors-overview/)) | One sidecar process per app, a placement service and an outside store ([self-hosted](https://docs.dapr.io/operations/hosting/self-hosted/self-hosted-overview/)) | Native | Copy the pattern: state outside the module, one writer per turn |
| Orleans, Proto.Actor | Virtual actors activated on demand and removed when idle; version-aware routing (project documentation) | .NET only; Proto.Actor for Go is beta and needs Consul for clusters ([repo](https://github.com/asynkron/protoactor-go)) | Orleans native | Copy the pattern: a sidecar per (workspace, module) as an actor keyed by identity |
| Erlang/OTP | Two code versions at once, new calls to the new one, the old one drained then purged ([code loading](https://www.erlang.org/doc/system/code_loading.html)); restart limits per supervisor ([supervisors](https://www.erlang.org/doc/system/sup_princ.html)) | A runtime of its own | Not relevant | Copy the pattern: at most two live versions, restart intensity limits, restart types |
| NATS micro and JetStream KV | Named, versioned services with queue groups, ping, info and stats; a service stops when its connection closes ([micro](https://pkg.go.dev/github.com/nats-io/nats.go/micro)); KV with watch and compare-and-set ([KV](https://docs.nats.io/nats-concepts/jetstream/key-value-store)) | KV needs JetStream storage; the hub's memory may be enough | Native | Adopt: micro for module services; KV only if values must persist or be watched |
| systemd, s6 | Start on first request; hold a socket across restarts ([systemd.socket](https://www.freedesktop.org/software/systemd/man/latest/systemd.socket.html)) | Not on Windows; they manage OS services | No | Copy the pattern: lazy start. On Windows, a job object ends every module when the hub ends (Windows API documentation, job objects) |
| go-plugin | A process per plugin, a panic stays in the plugin, a handshake checks the protocol version (the project README) | One process per host and plugin pair, no sharing between callers, a second transport | Native (loopback TCP) | Copy the pattern: the start handshake with a protocol version |
| Extism, Spin | Cheap swap and a sandbox in one process ([host functions](https://extism.org/docs/concepts/host-functions/)) | In process, so weaker isolation; modules must be wasm | Spin native; Extism's Go SDK not stated | Reject for now; maybe later for small modules |

What B takes:

- NATS micro for every module service;
- Erlang's two versions with drain and purge for the swap;
- restart limits from OTP supervisors;
- the go-plugin handshake at module start;
- lazy start on first request;
- a job object on Windows.

Of these, B already has the swap and lazy start; the rest are small additions.

## No second copy by mistake

The person: restart time after a crash does not matter; a second copy started by mistake does. So "Swap quality" now
weighs 1, and this section gives the mechanism.

1. **One hub per machine.** Today the hub's start claim is a file made with O_EXCL that counts as stale after 5 s
   (`se/internal/hub/start.go`, `claimStale`). A start slower than 5 s can let a second caller start a second hub.
   Add an OS lock: the hub daemon locks `hub.lock` in the runtime folder before it opens its port, and exits if the
   lock is held.

   The OS frees the lock when the process ends, also on a crash, so a lock is never stale. On Linux this is
   `flock`; on Windows `LockFileEx`, with the same rule. The O_EXCL claim stays, to let callers wait for one start.
2. **One process per module version per machine.** The module process locks `<module>@<version>.lock` before it
   connects to the hub, and exits with "another copy runs" if the lock is held. This does not depend on the hub: two
   hubs that race, or one hub that starts twice, still leave one copy.

   bench2 part 9: 10 starts at once leave 1 copy in 30 of 30 rounds. After a kill, a new copy takes the lock at
   once and answers in about 5 to 6 ms.
3. **The hub checks first.** Before it starts a module, the hub asks the module's service. If it answers, the hub
   starts nothing. This saves a process start; the lock is the guarantee.
4. **Overlap swaps are not second copies.** The lock is per version, so v2 runs beside a draining v1.

Not tested: `LockFileEx` on Windows, and a lock file on a network drive (the runtime folder is local).

## Mechanical separation

Inside a shared module, separation rested on module code. Four ways to make it mechanical:

| Way | What it is | Measured or judged | Leaks that remain |
|---|---|---|---|
| (a) Capability per request | The hub sits in the path, and binds a random capability to the request and its workspace. It accepts process model and sidecar calls only with it, and revokes it when the answer passes. Module accounts import no process model | 471 to 568 µs p50, 883 to 987 µs p99 per ask with one read. A kept capability is refused | Data the module keeps in memory between requests |
| (b) Pure function | The hub fetches the declared inputs, pushes them with the request, and writes the declared outputs. The module has no handle | 272 to 335 µs p50, 493 to 601 µs p99, cheaper than the shared import (384 to 425 µs) | The same. Inputs must be declared up front |
| (c) One process per workspace for modules marked sensitive | Option I for those modules | As I: 444 µs p99; one process per workspace | None across workspaces; more processes |
| (d) NATS permissions per connection | Publish and subscribe allow lists per user | Judged: a module process serves all its workspaces on one connection, so a list cannot tell their requests apart | All: it separates connections, not requests |

Suggested for B: (b) by default, (a) where a module must read what it cannot declare, (c) as a per-module setting.

Within one request, a module sees one workspace only, so it cannot mix two workspaces inside one answer. Across
requests, a module could keep what it saw for one workspace and send it to another. Only (c) closes that path; the
no-state check (R23) finds it when it changes an answer.

## The index

The person asked to keep two things apart. The process model is the names that elements register and the functions
they share. The index is the warm model over the files. They separate in part. The process model limits where
the index can live:

- With A, the index is native in the hub (spike C option 1). A fault stops the hub; a build stalls calls by 16 ms.
- With B, the index is one module per machine (per index version). It wraps what is on disk, and that exists once.
  Each workspace declares the folders (work trees) it works on, as claims; it may query only those. A folder drops
  out when its last claim goes. The index parses each file content once over all trees (index-share: 386 MB for
  three trees against 902 MB).
- With F, G, H and I, the index is an element process like any other (spike C option 3). It answers queries in
  about 80 µs more than native, restarts in 1.3 s from its saved index, and does not stall the hub.
- With C and D, the index is a wasm module (spike C option 2). It fails R6 at 50,000 items. C with the index moved
  out is H.
- With E, the index is the bridgehead (spike C option 5).

Every access to the index is a query: by id, by kind, by link, by text, and the `items/changed` event. No name
reads all items. This rule holds in every option, because it is a rule of the names, not of the placement.

Open points of the shared index:

- An item format version that the index cannot read. Either the index refuses the folder with cause and remedy, or
  a second index version runs beside the first. Not decided.
- The index is no separation boundary. Any workspace on the machine may declare any folder and then query it. The
  declaration controls what a workspace sees; it does not protect a folder.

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

The difference to option B: old SE started its processes per session and per checkout. B starts one process per
module version on the machine. All SE instances and all workspaces on that version share it.

Measured with 11 modules and the index: 1 workspace gives 12 processes besides the hub, and 3 workspaces on the
same versions give 12 too. Old SE gave about 12 per session.

## Sensitivity

The totals are weight times mark, with the gates lifted. They are B +4, A 0, I −1, F −6, G −7, C −9, E −12, H −12,
D −13. With the gates, B, I, G and H fit. The choice holds: B wins all seeded draws within ±1.

- Swap quality now weighs 1, not 2: the person does not care whether a restart takes milliseconds or seconds.
- B against I: B gains on processes (13 against 34 for 3 workspaces), memory (156 against 315 MB) and index memory
  (386 against 902 MB). Both now get +1 on separation. I keeps one path closed that B leaves open: data a module
  carries from one request to the next.
- No single weight makes I tie B. G ties only if the size weight goes from 1 to 12; H only if the doors weight goes
  from 2 to 18. The page calls both not reasonable.
- If crash containment falls from 3 to 1, B ties A. A still fails three gates.
- Fairness: the shared index gives B +2 on index memory. Any option with one index per machine could share it the
  same way; only B is written so. Without that row B leads I by 3.

## Weak points of B

1. **Windows is not measured.** Process start, the swap and a locked binary on Windows are open. Old SE had Windows
   trouble with exactly these (retro #2326, #2413).
2. **Separation inside shared modules rests on their code.** The server names the asker and refuses forged headers.
   But a module serves every workspace on its version, and the index serves any folder that a workspace declares.
   A module bug can cross between workspaces; the index protects no folder.
3. **A module can carry data between requests.** Mechanical separation (pure functions, capabilities) stops a
   module from reaching another workspace's values. It cannot stop a module from keeping what it saw in one
   request and using it in the next. Only one process per workspace (I, or (c) per module) closes that path.

The process and memory point is small now. It is 12 processes and about 97 MB for 1 or 3 workspaces, and 4 and
33 MB with idle stop. A module process ends 0.5 ms after its hub ends.

Open in the bench: the claimer's identity comes from the claim message; the real hub must take it from the server
(the shared request info). quackitect's `claims` in `src/index/door.go` is an exclusive start marker (a file made
with O_EXCL and a stale timeout), not a counted claim. SE already has that start claim. The counted claims are new
code, about 100 lines in the bench.

## Phone width (DEC-U45)

Checked with Playwright on the built page, device Pixel 7 (412 px wide). The page reads, with limits.

- No part of the page is wider than 412 px, and the page does not scroll sideways. Checked on the first page and on
  the Matrix view.
- The text column is 278 px wide, with 67 px of margin on each side. Long option texts become long columns.
- The Matrix view shows each criterion as a card. With 9 options, each card wraps: A to G on the first line, H and I
  on a second line with their own heads.
- The 13 tabs under Details wrap into 7 rows.
- A script error occurs only at phone width: "Cannot read properties of null (reading 'replaceChildren')" in the
  function `place`. The desktop page has no error. The figure's options menu on the phone shows only "Reset". The
  effect of the error is not known.
- Not checked: the tables inside the tabs (Requirements, Measurements). Playwright did not open those tabs at phone
  width.
- Fixed in this note: the gate rows showed "?" where an option fails (0 against the datum's 0). With a floor of 1
  they now show 0 for a fail and + for a pass. The gate rows have weight 0, so they add nothing to the totals.
