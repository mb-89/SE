# Hub options: numbers for option B of the hub Pugh matrix

Two benches. `bench2` measures option B as the person reshaped it: one process per module version per machine,
shared by the workspaces. `bench` measures the first form, one process per element and workspace (option I of the
matrix now).

## bench2: one process per module version, shared by workspaces

Bottom line: a shared module sees the asking workspace from the server, keeps no state, and swaps per workspace with
no failed request. One workspace with 11 modules and an index runs 12 processes in 95 MB (5 in 41 MB with idle stop).

How it works (`cmd/bench2`, `cmd/mod2`):

- The hub (inside the bench process) writes a NATS config: one account per workspace, one account per module
  version. A module account exports `se.<module>.>`. Each workspace imports the version it uses with `share: true`,
  so the server adds `Nats-Request-Info` with the asking account.
- Each workspace exports its process model `pm.<workspace>.>` only to the module accounts of its versions. The hub
  answers it from memory.
- A module keeps no state. It reads and writes values only on `pm.<asker>.*`, where the asker comes from the header.
- The index is a stand-in process in the workspace's own account, one per workspace.
- A swap per version: reload the config with the new version's account, start the new process, reload with the
  workspace's import moved. Other workspaces stay on the old version.
- A module process exits when its NATS connection closes.

| Measure (three runs) | Result |
|---|---|
| Who asked | The module sees `acc` = the asking workspace; a forged header is overwritten by the server |
| ws1 asks ws2's process model directly | No responders |
| Module bug that reads a workspace sharing its version | Works (on purpose: the separation rests on module code there) |
| The same bug on a workspace of another version | No responders |
| 2 KB echo, shared module / module in the workspace account | p50 175 to 247 / 141 to 198 µs; p99 342 to 458 / 247 to 394 µs |
| Read one value from the process model, shared / in the workspace account | p50 384 to 425 / 246 to 269 µs; p99 765 to 868 / 376 to 466 µs |
| Module killed between two asks, then restarted | Same answers (no state in the module) |
| 1 workspace, 11 modules plus index | 12 processes, 95.1 to 95.4 MB; hub 22 MB |
| With idle stop (300 ms), 4 modules in use | 5 processes, 40.7 to 41.0 MB |
| 3 workspaces, same versions | 14 processes, 111.3 MB |
| With idle stop | 7 processes, 57.4 to 57.8 MB |
| 3 workspaces, one editable with its own versions of 2 modules | 16 processes, 127.3 to 127.5 MB |
| With idle stop, 2 of the 4 modules in use have own versions | 9 processes, 73.8 to 74.4 MB |
| Swap: ws1 moves to v2, ws2 stays on v1 | 6.4 to 7.2 ms p50; first v2 answer 7.1 to 7.8 ms; 0 failed requests in both; ws2 got only v1 |
| Of which the two config reloads | about 1.0 and 0.8 ms p50 |
| Hub shutdown to module process gone | 0.47 to 0.54 ms p50; 0 of 30 left over |

Raw output: `results/bench2-run1.txt` to `bench2-run3.txt`. The hub RSS is the bench process, an upper bound.

## bench: one process per element and workspace

Bottom line: an element as its own process per workspace on the NATS hub starts in about 4 to 5 ms. It swaps with
no failed request when the new process joins before the old one drains. Each empty element process takes about
8 MB. 3 workspaces with 5 SE instances each give 15 element processes for 5 elements, not 75.

The decision note is `ch5/i2/hub-pugh.md`. This code can be thrown away.

## What was measured

- `cmd/hub`: one embedded NATS server (v2.11.9) with one account per workspace (3 workspaces, user and password
  per account). A supervisor starts each element process once per workspace on `hub.start`. It swaps on `hub.swap`:
  "overlap" starts the new process, waits for its ready message, then sends SIGTERM to the old one; "hard" kills
  first. The hub also answers `se.inhub.echo` in its own process, as a stand-in for a compiled-in element (option A).
- `cmd/mod`: one element process. It joins its workspace with the token, answers `se.<element>.*` in a queue group,
  says ready, and drains on SIGTERM. `se.<element>.crash` makes it exit.
- `cmd/client`: one SE instance. It asks each element once and starts it through the hub if no process answers.
- `cmd/bench`: all parts below, three runs.

Run `./run.sh`. It builds stripped binaries for Linux and Windows and runs the bench. Output: `results/bench-run1.txt`
to `bench-run3.txt` and `results/sizes.txt`.

Machine: a managed Linux cloud container, 4 cores, Go 1.24.7. **This is not the reference machine. Windows is not
run**; only the Windows sizes come from a cross build.

## Numbers (range over three runs)

| Measure | Result |
|---|---|
| Hub ready (exec to standing file) | 8.5 to 9.3 ms |
| Element process: exec, connect, subscribe, ready (`hub.start`) | 3.9 to 4.4 ms p50, 5.0 to 5.1 ms p99 |
| Cold start, caller's view: no responders, `hub.start`, answer | 4.4 to 5.0 ms p50, 5.7 to 6.0 ms p99 |
| 2 KB round trip, long-lived client, element in the hub | 140 to 151 µs p50, 296 to 336 µs p99 |
| 2 KB round trip, long-lived client, element process | 222 to 290 µs p50, 374 to 478 µs p99 |
| 12 empty element processes, one workspace | RSS 94.2 to 94.7 MB in total, 7.7 to 8.1 MB each; hub 22 MB |
| Overlap swap: `hub.swap` to done | 15.2 to 17.1 ms p50 (includes the drain of the old process) |
| Overlap swap: swap request to first answer of the new version | 5.1 to 6.2 ms p50 |
| Overlap swap: longest gap between answers, caller asks every 1 ms | 1.7 to 2.1 ms p50, at most 4.1 ms |
| Overlap swap: failed requests | 0 in 30 swaps |
| Hard swap: failed requests | 1 to 5 per swap; in at least 1 and up to half of the 10 swaps per run, the request in flight waits for its 2 s timeout |
| Crash of one element: next ask to answer, restarted through the hub | 5.1 to 6.6 ms p50 |
| Crash: another element of the same workspace answers | yes, each time |
| 3 workspaces x 5 SE instances x 5 elements, all instances start at once | 15 element processes (not 75); hub plus elements 141.4 to 141.9 MB; all served in 54 to 65 ms |
| The same with 12 elements | 36 element processes (not 180); 308.9 to 309.8 MB; 107 to 130 ms |

Stripped sizes (`results/sizes.txt`): hub 14.9 MB (Windows 15.5 MB), element process 5.9 MB (Windows 5.9 MB). In SE
the element process can be the `se` binary with a subcommand, so no binary is added.

Also measured here: wazero v1.12.0 adds 3.6 MB to a stripped binary (the wasm spike's host, 5.3 MB, against a JSON
hello program, 1.6 MB).

## Findings

1. **Once per workspace works with a plain map in the supervisor.** Five SE instances that start at the same time
   ask for the same element; the hub starts it once.
2. **A swap must overlap.** NATS core gives no error when a responder process dies. A request that the old process
   took and did not answer waits for the caller's full timeout (5 s in `se`'s `Bus.Call`). The overlap swap loses
   nothing, because the old process drains.
3. **A crash costs the caller its timeout too.** The request that crashed the element waits until its timeout. The
   next request gets "no responders" at once, and the hub restarts the element in about 5 ms.
4. **Not built:** the element process does not end when the hub ends. A real element must exit when its NATS
   connection closes, or it becomes an orphan.

## Limits

- The elements are empty: no index, no state. The memory is the floor of a Go process with a NATS client.
- Static accounts; SE's hub registers workspaces at run time (SP1).
- Windows start, swap and a locked binary are not measured.

## bench2 parts 6 and 7, and index-share (added later)

- **Part 6, state sidecar:** a module's private state lives in the hub's memory per workspace and module
  (`pm.<workspace>.state.<module>.*`). A get or put from the module costs 107 to 117 µs p50, 184 to 229 µs p99. The
  state survives a swap; the old version can no longer reach it. The no-state check fails a counter kept in module
  memory (2 against 1) and passes the same counter in the sidecar.
- **Part 7, claims:** the hub keeps a count per resource and claimer and drops a claimer's claims on the server's
  disconnect event (system account). After SIGKILL the claim goes in 0.6 to 1.6 ms p50; after SIGTERM (drain) in
  21.4 to 21.5 ms. In 30 swaps where v2 claims before v1 drains, the lowest count was 1. The claimer's client id
  comes from the claim message here; the real hub must take it from the server.
- **Part 3 recount:** the index is one module per machine. 1 workspace: 12 processes, 96.5 to 96.8 MB; 3 workspaces
  on the same versions: 12, 96.5 to 97.0 MB; with ws3 editable (2 own versions): 14, 112.8 to 113.2 MB. With idle
  stop: 4, 4 and 6 processes.
- **index-share** (`index-share/`, its own module, reuses `../index-proc`): run `go build -o ../bin/index-share .`
  then `../bin/index-share -dir <scratch>`. Three work trees of one 50,000 item repository: one shared index takes
  386 MB against 902 MB for three; the 2nd and 3rd tree take 0.35 to 0.45 s after the read, against 1.00 to 1.14 s.
  A common text query is 27 to 30 ms against 34 to 35 ms; a rare one 28 to 30 ms against 18 to 20 ms. Removing a
  tree takes 2.1 to 2.5 ms, the last one 21 to 22 ms. It also runs the folder rule. Output: `results/index-share-run*.txt`.

## bench2 parts 8 and 9 (separation and one copy)

Run `./bin/bench2 -bin bin -parts 8,9`. Output: `results/bench2-sep-run1.txt` to `bench2-sep-run3.txt`.

- **Part 8, capability per request:** the hub sits in the path. It binds a random capability to the request and
  its workspace, accepts process model reads only with it, and revokes it when the answer passes. Module accounts
  import no process model. 471 to 568 µs p50, 883 to 987 µs p99 per ask with one read. A capability kept from an
  earlier request is refused; naming another workspace gives no responders.
- **Part 8, pure function:** the hub reads the declared input, pushes it with the request, and writes the output.
  272 to 335 µs p50, 493 to 601 µs p99, less than a module reading through its import (384 to 425 µs p50).
- **Part 9, one copy:** each module version locks `<account>.lock` (flock; LockFileEx on Windows, not tested)
  before it connects. 10 starts at once leave 1 copy in 30 of 30 rounds; 9 exit with code 4. After a SIGKILL, a new
  copy takes the lock at once and answers 5.1 to 5.8 ms p50 after the kill: no stale lock.
