# Spike A: non-blocking module patterns (one wazero instance per module)

## Bottom line

- A ticket queue in the host accepts work in 0.2 µs (p99 1.5 µs). It costs no throughput. Alone, it does not stop a long job from blocking short messages.
- A long job that returns "not done, call me again" after a slice of 5 to 20 ms keeps short messages under 25 ms (p99). The job gets no measurable slower.
- A second instance for the long job gives short messages 0.8 ms (p99). It costs 9 MB and splits the state in two.
- Goroutines in a wasip1 reactor do not run between calls. They run only while a call is in the module. They give no parallel work.
- A wait inside an export (channel, `time.Sleep`) works on Go 1.24 and 1.25. Only a true deadlock traps. This corrects the reason of HUB1.4 W4.

The numbers favour option A below (queue plus slices). Option B is the fallback for work that cannot be sliced.

## What was measured, and how

The code is a Go module of its own, outside `se/`. It can be thrown away.

- `guest/`: a wasip1 reactor. It exports `handle` (the 1 KB JSON message of the wasm spike), the long job in one call (`job_all`), the long job in slices (`job_start`, `job_step`, `job_result`), and probes for goroutines.
- `host/queue.go`: the ticket queue. One FIFO and one feeder goroutine per instance. `Submit` gives a ticket at once. The caller can wait on `Done`, poll with `Poll`, or set `OnDone` (the done event).
- `host/queue.go`, `Slice`: with 0, a long job runs in one call (design 1). With more than 0, the feeder calls `job_step` once and puts the job back at the tail of the queue. This is the continue envelope (design 2).
- `host/main.go`: the benchmarks. Design 3 uses two queues on two instances of the same module, `main` and `worker`.
- The long job is pure CPU work (a mix function). The host calibrates the rounds per millisecond first, then sizes the job to 2 s or 5 s.
- The short-message probe sends one 1 KB message every 20 ms while the long job runs. It records the time from `Submit` to done for each message.

Run:

1. `cd guest && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ../host/guest.wasm .`
2. `cd host && go run . -job 2s` (parts: `queue`, `during`, `worker`, `goroutines`; default all).
3. For the Go 1.24 probe: build the guest with `GOTOOLCHAIN=go1.24.7` (set `go 1.24` in `go.mod` for that build), then `go run . -guest guest124.wasm goroutines`.

Versions: wazero v1.12.0 (compiler engine), Go 1.25.0 for host and guest; the probe 4 results are the same with a Go 1.24.7 guest.

Machine: a managed Linux cloud container, 4 cores. **This is not the reference machine.** Windows numbers are open. Raw output of three runs at 2 s and one run at 5 s: `bench.txt`.

## Numbers

Ranges are over the three runs at 2 s, unless the row says 5 s.

### The queue (design 1, short messages only)

| Measure | Result |
|---|---|
| Direct call into the instance, no queue, 1 KB message | p50 225 to 278 µs, p99 518 to 740 µs |
| Enqueue, 1 producer, 50,000 messages into a busy queue | p50 0.2 µs, p99 1.2 to 1.6 µs, max 0.4 to 0.8 ms |
| Enqueue, 4 producers at once | p50 0.4 to 0.6 µs, p99 43 to 76 µs, max 0.5 to 3.5 ms |
| Throughput through the queue | 3,100 to 3,350 messages per s; direct 3,070 to 3,860 per s (same within noise) |
| Memory per queued ticket (message bytes shared) | about 360 B; 50,000 queued tickets about 17 MB |
| Round trip on an idle queue, caller waits | p50 261 to 294 µs, p99 520 to 673 µs |
| Round trip on an idle queue, caller polls | p50 279 to 340 µs, p99 638 to 800 µs |
| Round trip on an idle queue, done event | p50 243 to 263 µs, p99 464 to 731 µs |

### A short message while a long job runs in the same module

| Design | Short message latency | Long job wall time |
|---|---|---|
| 1: whole job in one call, 2 s job | p50 1.0 to 1.1 s, p99 2.0 to 2.1 s | 2.06 to 2.13 s |
| 1: whole job in one call, 5 s job | p50 2.6 s, p99 4.95 s | 5.03 s |
| 2: slice 1 ms | p50 0.8 to 0.9 ms, p99 1.4 to 1.6 ms | 2.06 to 2.12 s (5 s job: 5.12 s) |
| 2: slice 5 ms | p50 2.4 to 2.9 ms, p99 5.2 to 5.7 ms | 2.03 to 2.13 s (5 s job: 5.19 s) |
| 2: slice 20 ms | p50 10 to 12 ms, p99 21 to 23 ms | 2.10 to 2.14 s (5 s job: 5.10 s) |
| 2: slice 100 ms | p50 51 to 56 ms, p99 98 to 107 ms | 2.02 to 2.13 s (5 s job: 5.14 s) |
| 3: job on a worker instance, short on the main instance | p50 412 to 503 µs, p99 704 to 786 µs | 1.99 to 2.11 s |

The slices cost nothing that this machine can measure. The job times vary by about ±5 % from run to run, for all slice sizes.

### The worker instance (design 3)

| Measure | Result |
|---|---|
| Start of the second instance | 3.1 to 5.4 ms |
| Memory of the second instance | Go heap +9 MB; linear memory 8 MB |
| State | After 100 messages to `main`, the worker's counter reads 0. Each instance has its own copy. |

### Probe 4: goroutines in a wasip1 reactor

| Probe | Result (Go 1.24.7 and 1.25.0 guest) |
|---|---|
| Start a busy goroutine, return; the host waits 50 ms | The goroutine ran 0 times |
| The same, then 1,000 calls of an empty export | 0 times |
| The same, then one export that calls `runtime.Gosched` 1,000 times | 968 to 1,000 times |
| A goroutine that sleeps 1 ms per round; the host waits 100 ms | 0 rounds |
| The same goroutine; one export sleeps 20 ms | 17 rounds |
| An export waits on a channel that a goroutine fills | Works, 31 to 41 µs |
| An export calls `time.Sleep(10 ms)` | Works, the call takes 10 to 11 ms |
| An export waits on a channel that nothing fills | Trap: `wasm error: unreachable` in `runtime.abort` |
| One export splits 400 M rounds over 1 and over 4 goroutines | 748 to 769 ms and 737 to 771 ms: no gain |

Meaning: the Go runtime in the module runs other goroutines only while the host is inside an export. A wait inside an export is legal. It keeps the instance busy for the full wait, so it is a blocking call for the queue. HUB1.4 W4 says such a wait is a fatal error. That is not what this probe shows. The rule "no wait in a module" stays sound, but for a different reason: the wait blocks the one instance.

## What a caller in `se` sees

A caller in `se` (the CLI, a hook) asks through `Bus.Call`. That is one NATS request with a 5 s wait (`se/internal/hub/route.go`, `Options.Wait`). SP1 measured a NATS round trip of 0.21 to 0.26 ms median. HUB1.4 names a hook budget of 50 ms.

- Plain FIFO, no slices: a hook that asks while a 2 s job runs waits 1 s (p50) to 2 s. It misses the 50 ms budget. With a 5 s job, the caller hits the 5 s wait and gets the refusal "did not answer".
- Ticket answer at once: the caller gets "accepted, ticket N" in about one NATS round trip (0.3 ms). The work goes on after the caller exits. A CLI process cannot get a done event after it exits. It needs a later read of the ticket's state, or a value the module writes.
- Slices of 20 ms: a hook that waits for the answer sees about 21 to 23 ms p99 plus 0.3 ms of NATS. That fits the 50 ms budget. Slices of 100 ms do not fit.
- Worker instance: the hook sees about 1 ms. The state that the hook asks about must be in the main instance.

## Options

### Option A: ticket queue plus sliced jobs (designs 1 and 2)

The host keeps one FIFO per instance (HUB1.4 W8). A short request runs in one call. A long job returns "continue" after a slice; the host puts it back at the tail. A caller that does not want to wait gets a ticket.

- Cost: the guest library gets a job API (start, step, result) and a `continue` reply. The envelope of W2 gets the kind `continue`. The host gets the requeue (about 20 lines in `queue.go`). A ticket needs a reply form `accepted` and a read of the ticket state.
- Risk: a module author can forget to slice. Then the module blocks as in design 1. The profile of W15 shows a slow call. The host can also log each call longer than the slice budget. Work that cannot stop in the middle (one large library call) cannot be sliced.
- For `se/`: W2, W4 and W8 of HUB1.4 change a little. The router code (`route.go`) needs the `accepted` reply and the ticket read. The rule "one instance per module" stays.

### Option B: a worker instance per role (design 3)

A module that has slow work gets a second instance with the role "worker". The host sends the long jobs there.

- Cost: 9 MB and about 4 ms start per worker. No change in the guest library for slices.
- Risk: the state splits. The worker does not see what the main instance changed. The two must share through the host's held values (W13) or through messages. An index built in the worker must be written as a value, and the main instance must read it. A race between the two is possible. Each worker is one more instance to watch and to swap.
- For `se/`: the rule becomes "one instance per module and role". The manifest names the role. The cycle check (W11) must treat the two instances as two nodes.

### Option C: plain FIFO, profile first (HUB1.4 as written)

- Cost: no new code.
- Risk: the first long job (an index build, a `git push`) blocks every caller of that module for its full time. A hook misses its budget. A CLI gets "did not answer" after 5 s.
- For `se/`: none now. It is a fair start while Log is the only module, because Log has no long job. The profile (W15) must then show the first long call.

### Option D: long work outside the module, through the outside door

The slow work (for example the file index) runs as its own process. The module sends a job through the door and gets a done event later, as a `timer` or event envelope.

- Cost: a process to start and watch, and a door protocol. This spike did not measure it. SP1's NATS numbers apply if the door is NATS.
- Risk: one more process breaks "one SE process on the machine" (DEC-U41). The state of the index is outside the hub.
- For `se/`: the door (W5) needs a "send and get a done event later" form. The module code stays non-blocking with no slices.

## Open questions for the person

1. Is a 20 ms slice good enough for a hook? It gives about 23 ms p99 on this machine. A 5 ms slice gives about 6 ms.
2. Must a CLI caller be able to start long work and exit? If yes, the ticket needs a state that outlives the caller: a read by ticket number, or a value.
3. For the index: slices in one instance (option A), a worker role (option B), or a process outside the hub (option D)?
4. The queue lives in the host memory. It needs no NATS. NATS is only the door for callers in other processes. Is another door (for example a local socket) a candidate for a separate spike?
5. Should the host enforce the slice budget (log each call over the budget, or refuse a module that blocks too long), or only show it in the profile?
