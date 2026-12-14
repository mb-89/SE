# Spike C: the Items index as its own process

Bottom line:

- A wasm module is too slow for a large index. At 50,000 items a build takes 30 s, and every query waits during that time.
- A separate process costs about 80 µs per query. Its build does not slow the hub, and it restarts in about 1.3 s.
- A Go bridgehead (a native index in the host, the query logic in a wasm core) is the fastest isolated placement. A query costs 30 to 40 µs if the core passes the answer through. A core swap takes 7 ms and keeps the index. A fault in the bridgehead still stops the hub.
- In every placement, the update of today is the largest problem. One changed file starts a full derive: 0.74 s at 50,000 items, with all readers blocked.

Not the reference machine: a managed Linux cloud container, 4 cores, Go 1.24.7, wazero v1.9.0 (compiler engine). Each number is from one run. Windows is not measured.

## What was measured

The package `ix` is a copy of the pure part of `se/internal/items`: `parse`, `derive`, `resolve`, the back links, `Search` and the `apply` of `watch.go`. It has no ports, so the same code runs in three placements:

1. **Native**: in the hub process, as the index runs today.
2. **Wasm**: one wazero instance of a wasip1 reactor (`guest/`). The host reads the files and hands their bytes in. The module has no file door.
3. **Process**: `indexd`, its own OS process. It reads the workspace folder itself and answers length-prefixed JSON on a unix socket.
4. **Bridgehead**: the index is native Go in the host, as the Go part of the module. A wasm core (`core/`) takes each request and asks the bridgehead through the host function `se.index`. The core holds no index state. Two cores are measured. The "decode" core decodes the answer and encodes it again in wasm. The "pass" core checks only the request and passes the answer bytes through.

The generator (`gen/`) writes items in the real format. Each item has YAML front matter: `kind`, `id`, `title`, `status`, and `traces` with wiki links. Its Markdown body has 300 to 3,800 bytes with `[[...]]` links. There are 8 kinds. One item in 100 holds the rare word "zephyr". About 1 link in 200 is broken.

For each placement and each size the bench measures:

- The full build, with 1 worker and with 4 workers where the placement allows it.
- The memory of the index: the Go heap (native), the linear memory (wasm), the resident memory (process).
- Five queries: by id, by kind, by link (the back links of an id), a rare text and a common text.
- The update after one file change: the full derive of today, and a patch that changes only the lookups of that file.
- Callers during a build: a probe in the hub process does a small routed call (JSON, one goroutine hop) every millisecond. A second caller sends an index query 10 ms after the build starts.
- The restart after a fault.

The build does not go through `vc/read`. It reads the files from disk with a warm cache. The real build asks `vc/read show` for each file, so it is slower than these numbers.

## How to run

```
cd ch5/i2/spikes/index-proc
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o guest.wasm ./guest
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o core.wasm ./core
go build -o indexd ./cmd/indexd
go build -o bench ./cmd/bench
./bench -dir <scratch folder> -n 5000,50000
```

`-only native,wasm,process,bridge` selects the placements. The first run writes the workspaces (about 2 s for 50,000 items). The full output is in `results/`. The bridgehead runs are in `results/bridge-5000.txt` and `results/bridge-50000.txt`.

## Numbers

Size of the workspaces: 5,000 items are 9 MB of Markdown; 50,000 items are 99 MB.

### Build, memory and restart

| Measure | Native 5k | Wasm 5k | Process 5k | Native 50k | Wasm 50k | Process 50k |
|---|---|---|---|---|---|---|
| Build, 1 worker | 153 ms | 3.4 s | 202 ms (with start and read) | 2.2 s | 30.2 s | 2.3 s (with start and read) |
| Build, 4 workers | 100 ms | not possible | 130 ms (with start and read) | 1.05 s | not possible | 1.42 s (with start and read) |
| Read the files from disk | 34 ms | in the host | in the build | 328 ms | in the host | in the build |
| Memory of the index | 30 MB heap | 88 MB linear | 74 MB resident | 300 MB heap | 824 MB linear | 692 MB resident |
| Compile, start | none | 1.4 s compile, 6 ms start | 3 to 4 ms to an open socket | none | 1.6 s compile, 5 ms start | 4 ms to an open socket |
| Restart after a fault | the hub stops too | 2.6 s (new instance, build again) | 121 ms from the saved index | the hub stops too | 25.7 s | 1.31 s from the saved index |

The native saved index is 113 MB at 50,000 items. It saves in 0.98 s and loads in 1.18 s. A load from it is not faster than a build from disk with 4 workers. In the real code, the saved index saves the `vc/read` calls, and these are not measured here.

### Queries (p50 / p99)

| Query | Native 5k | Wasm 5k | Process 5k | Native 50k | Wasm 50k | Process 50k |
|---|---|---|---|---|---|---|
| By id (whole entry back) | 0 / 1 µs | 73 / 252 µs | 81 / 154 µs | 1 / 13 µs | 87 / 169 µs | 85 / 145 µs |
| By kind (625 or 6,250 paths) | 2 / 10 µs | 418 / 779 µs | 268 / 1,463 µs | 19 / 511 µs | 4.4 / 6.2 ms | 2.3 / 4.0 ms |
| By link (back links) | 1 / 12 µs | 35 / 83 µs | 73 / 136 µs | 1 / 3 µs | 48 / 137 µs | 93 / 199 µs |
| Text, rare (50 or 500 hits) | 0.9 / 2.1 ms | 3.6 / 5.1 ms | 1.0 / 2.3 ms | 18.8 / 24.9 ms | 67 / 70 ms | 23.9 / 35.6 ms |
| Text, common (all items) | 2.2 / 2.9 ms | 10.6 / 73 ms | 3.9 / 6.7 ms | 43.8 / 47.5 ms | 183 / 286 ms | 60.6 / 84.1 ms |

### Bridgehead queries (p50 / p99)

The build and the update in the bridgehead are the native code, with the native numbers. The core has 8 MB of linear memory. A swap of the core (close, start a new instance, first answer) takes 7 ms at both sizes, and the index stays.

| Query | Decode core 5k | Pass core 5k | Decode core 50k | Pass core 50k |
|---|---|---|---|---|
| By id | 222 / 542 µs | 36 / 107 µs | 221 / 401 µs | 39 / 100 µs |
| By kind | 1.7 / 3.4 ms | 179 / 307 µs | 17.6 / 35.9 ms | 1.6 / 2.2 ms |
| By link | 149 / 576 µs | 25 / 73 µs | 132 / 268 µs | 29 / 75 µs |
| Text, rare | 1.9 / 3.0 ms | 0.7 / 1.7 ms | 22.3 / 25.9 ms | 21.4 / 23.8 ms |
| Text, common | 15.4 / 18.5 ms | 3.1 / 3.8 ms | 195 / 1,041 ms | 56.6 / 90.7 ms |

JSON in wasm is the cost of the decode core. A core that must look into large answers is slow, so the bridgehead should give the core small answers.

Native queries are direct calls with no JSON. Wasm and process queries include the JSON encode and decode on both sides.

### Update after one file change (p50 / p99)

| Update | Native 5k | Wasm 5k | Process 5k | Native 50k | Wasm 50k | Process 50k |
|---|---|---|---|---|---|---|
| Full derive (today) | 50 / 51 ms | 279 / 868 ms | 48 / 50 ms | 735 / 759 ms | 5.1 / 12.5 s | 742 / 906 ms |
| Full derive, 4 workers | 31 / 45 ms | not possible | not measured | 541 / 574 ms | not possible | not measured |
| Patch of one entry | 48 / 178 µs | 1.1 / 1.6 ms | 158 / 403 µs | 71 / 139 µs | 1.0 / 1.3 ms | 273 / 426 µs |

A full derive holds the write lock. At 50,000 items a by-id reader waited up to 792 ms.

### Callers during a build

The idle probe gives p50 8 to 13 µs and p99 about 50 µs.

| Caller | Native 5k | Wasm 5k | Process 5k | Native 50k | Wasm 50k | Process 50k |
|---|---|---|---|---|---|---|
| Hub call, max, build with 1 worker | 0.1 ms | 0.5 to 260 ms (3 runs) | not measured | 0.9 ms | 1.9 ms | not measured |
| Hub call, max, build with 4 workers | 11.4 ms | not possible | 0.1 ms | 16.3 ms | not possible | 0.1 ms |
| Index query sent 10 ms into the build | no index yet | waits 2.7 s | waits 129 ms | no index yet | waits 24.9 s | waits 1.52 s |

The wasm stall of the hub call changes from run to run (0.5, 32 and 260 ms at 5,000 items). A possible cause: the Go garbage collector of the host waits for the goroutine that runs compiled wasm code. This spike did not prove the cause.

## What the numbers say

- Wasm parse and derive are about 20 times slower than native. The earlier wasm spike gave 12 times for a JSON message. YAML, SHA-256 and the garbage collector run in the module, on one thread.
- A wasm instance has one thread. One instance per module means no parallel build. Every query waits for the whole build.
- Wasm linear memory is 2.7 times the native heap. wasm32 stops at 4 GB, so the limit is near 200,000 items of this shape.
- A process query costs about 80 µs more than native, like a wasm query. Large answers (by kind) cost more for JSON.
- The process build does not touch the hub. The native build with 4 workers takes the CPU from the hub and gives stalls of 11 to 16 ms.
- The native heap is 3 times the Markdown. The search text keeps a lower-case copy of each body.
- The patch makes the update 10,000 times cheaper. The full derive of today uses three quarters of the one-second budget of Q21.d at 50,000 items.

## Options

### Option 1: keep the index native in the hub, as an exception to DEC-U44

The Items element stays Go code in the hub process. It does not become a wasm module.

- Cost: small. The code of today stays. Add the patch update and the 4-worker build.
- Risk: an index fault stops the hub and every workspace. 300 MB of hub heap per workspace at 50,000 items. The build with 4 workers stalls hub calls by up to 16 ms. The module rule gets an exception.
- For `se/`: `se/internal/items` stays as it is. HUB1.4 lists Items as a native element. The doors stay Go interfaces.

### Option 2: the index in a wasm module (DEC-U44 as written)

- Cost: the guest library of HUB1.4 must give a file door, or the host hands in each file. The patch update is necessary. A saved index must load inside the module.
- Risk: at 50,000 items the build takes 30 s and a restart takes 26 s. During that time every Items request gets "starting". Memory is 824 MB, with a hard limit at 4 GB. Text search is 3 to 4 times slower. At 5,000 items it works (3.4 s build, 88 MB).
- For `se/`: `se/internal/items` moves behind the guest library. `watch.go` cannot run in the module: its goroutine and timer must become host timers (HUB1.4 W4).
- The module rule holds without an exception.

### Option 3: the index in its own process, behind the outside door

The hub starts `indexd` per workspace and talks to it over a socket. An Items module (wasm or native) is a thin client for `items/get`, `items/put` and the queries.

- Cost: process start and supervision in the hub (start on first use, restart after a crash, stop at idle). A small protocol. The patch update. The process needs its own watcher of the working tree.
- Risk: the process is an OS process. It can read any file the user can read, so "doors handed in only" holds by convention, not by construction. The socket on Windows is not measured. Two processes to profile and to log.
- For `se/`: `se/internal/items` becomes a program and a client. `hub` gets a supervisor. The outside door must carry requests from the hub to a component, not only from components to the hub.
- After a crash: about 1.3 s at 50,000 items from the saved index, and the hub stays up. The index process can also outlive an idle stop of the hub.

### Option 4: the index as a host door, the Items logic in a wasm module

The host holds the index natively, like the files door. The Items module asks it through a door function (`door(ptr, len)` of HUB1.4 W3) and keeps the rules of `items/get` and `items/put`.

- Cost: the index code moves from the element to the host. The door protocol is the `ix.Request` of this spike.
- Risk: the host holds element logic, against DEC-U41 ("the routing code holds no element logic"). An index fault stops the hub, as in option 1. Memory as in option 1.
- For `se/`: `se/internal/items` splits in two: an index package that the host imports, and the module. Query speed is native plus one door call, about 80 µs with JSON.

### Option 5: a Go bridgehead per module, with a wasm core

This option comes from the person. The Items module has a native Go part, compiled into the host: the bridgehead. It holds the index, the file watcher, the parallel build and the saved index. The wasm core holds the rules of `items/get`, `items/put` and the queries.

- Cost: the module API gets two halves. The bridgehead API must give small answers, because JSON in wasm is slow. The watcher and the build stay Go code, with goroutines.
- Risk: the bridgehead is fixed per host build. A change of the index code needs a new hub, not a module swap. A fatal Go error in the bridgehead (a nil map write, a stack overflow) stops the hub. Memory as in option 1.
- For `se/`: `se/internal/items` splits into the bridgehead (index.go, links.go, watch.go) and the core (item.go, findings.go). The host gets a register of bridgeheads per module. This is option 4 with a clear owner: the bridgehead belongs to the module, not to the routing code. With nothing in wasm, option 5 becomes option 1 with a module boundary in Go.

## The placements against the requirements

| Requirement | 1 Native | 2 Wasm | 3 Process | 4 Host door | 5 Bridgehead |
|---|---|---|---|---|---|
| Hot swap | no; a new hub | yes, but the index builds again (30 s at 50k) | yes; start a new process (1.3 to 1.4 s) | the logic yes (7 ms); the index no | the core yes (7 ms), the index stays; the bridgehead no |
| Crash isolation | none | full; a fault stops only the module | full; a fault stops only the process | the logic yes; an index fault stops the hub | the core yes; a bridgehead fault stops the hub |
| Profiling per module | Go profiles with labels; shared heap | time per call; linear memory size | full Go profiler of its own; own resident memory | mixed: host part in the host profile | mixed: bridgehead in the host profile, core time per call |
| Windows | no question | wazero runs there (not measured) | AF_UNIX exists on Windows 10 and later (not measured); else a named pipe | as native | as native, plus wazero |
| Speed: query by id at 50k | 1 µs | 87 µs | 85 µs | about 40 µs (as the pass core) | 39 µs (pass), 221 µs (decode) |
| Speed: build at 50k | 1.05 s, 4 workers | 30.2 s, 1 thread | 1.42 s, 4 workers | 1.05 s | 1.05 s |
| Hub calls during a build at 50k, max | 16 ms (4 workers) | 2 ms (0.5 to 260 ms at 5k) | 0.1 ms | 16 ms (4 workers) | 16 ms (4 workers); fewer workers trade build time for calm |
| Restart after a crash at 50k | the hub and every workspace start again | 25.7 s | 1.3 s, the hub stays up | core 7 ms; index fault: the hub starts again | core 7 ms; bridgehead fault: the hub starts again |

The numbers favour option 3 when full crash isolation and a calm hub matter most. They favour option 5 when fast queries and a fast core swap matter most, and the index code changes seldom. Option 5 and option 3 can share one core: the core asks a bridgehead or a socket through the same door call. Option 2 is workable only for small projects. In all options the patch update must come first; it matters more than the placement.

## Open questions for the person

1. How large is a large project? At 5,000 items all placements work. At 50,000 items wasm does not.
2. Is "doors handed in only" a rule that the system must enforce, or a convention? A process (option 3) can only keep it by convention, or with an OS sandbox.
3. May the index process outlive the hub? Then an idle stop and a hub restart do not rebuild the index.
4. Is a text search of 45 to 60 ms at 50,000 items enough? If not, a word index is a separate piece of work in any placement.
5. For option 5: is a hub restart acceptable when the index code changes? The core swaps in 7 ms, but the bridgehead does not swap.
6. Should the outside door be a general request door (hub to component), so that the index and a later NATS module use the same mechanism?

## Limits

- One run per number. The wasm stall changed by a factor of 500 between runs.
- The build reads from disk, not through `vc/read`. The real start is slower.
- The files are synthetic. Real items have more varied front matter.
- No reconcile at start is measured: only a full build and a load of the whole saved index.
- `byKind` is a map that this spike adds. The real index has no kind lookup.
