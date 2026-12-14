# Hub options: numbers for option B of the hub Pugh matrix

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
