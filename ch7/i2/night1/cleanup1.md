---
title: Cleanup 1 of the night branch
---
# Cleanup 1 of the night branch

## Bottom line

- 14 ports that no production code calls are gone, with 38 tests and 1,023 lines (5 lines added).
- The seven wall-clock asserts of the night now count instructions under Cachegrind, or are hang-safety timeouts.
  Their wall time moved to the benchmark (`overhaul_test.go`, `SE_OVERHAUL=1`).
- The conversion factor of this container is 9,434,916 instructions per ms. It is provisional.
- A new normal test fails on a wall-clock read in a normal test. It was red first and named the seven places.
- The shell test of `cli` names the examples its replies take. The skip of an empty answer is gone.
- `gofmt`, `go vet`, `go test ./...`, `SE_REAL=1 go test ./...` and `SE_OVERHAUL=1` on the moved tests pass.

## 1. Ports that nothing calls

A port is a function that binds to one hub name: a reader, a writer, a caller, a responder, or its raw-bytes
twin. Two kinds stay:

- A reader or caller that production code calls. Code of an element that no `main` starts yet counts, because who
  hosts the elements is open (handover, point 2).
- The element's own offer: the writer of its value and the responder of its request. Hosting is open, so these
  are not dead.

A reader or caller that only tests call is gone, with its tests. The named cases are gone too. That includes
EX1.1's `items/query` call for terms: `Ask` called it, but the use was made up to fit the row.

| Package | Card | Ports removed | Tests removed | Lines removed (code, tests) |
|---|---|---|---|---|
| `process/guards/shell` | SH1.1 | 2: reader of `install/record`, reader of `items/changed` | 6 | 65, 90 |
| `settings` | ST1.1 | 1: the raw type-only reader of `install/record` and `registry/manifests` | 2 | 10, 13 |
| `private` | PC1 | 4: the door's callers of `items/put`, `person/ask`, `programs/run`; reader of `settings/effective` | 15 | 155, 266 |
| `help` | EX1.1 | 2: caller of `items/query` for terms, raw reader of `registry/manifests` | 3 | 49, 64 |
| `checks/designinput` | DI1.1 | 2: reader of `items/changed`, caller of `items/query` | 6 | 47, 120 |
| `checks/designoutput` | DI1.2 | 1: reader of `items/changed` | 1 | 15, 12 |
| `checks` | CK1.1 | 1: reader of `settings/effective` (`Level`) | 2 (T4, and the default row C2) | 22, 33 |
| `registry` | RG1.1 | 1: reader of `registry/manifests` (`FromItems`) | 1 | 21, 17 |
| `io/clock` | CL1 | 0 | 1 subtest (the default row M2) | 0, 9 |
| `cmd/se-hook` | AB1.2 | 0 | 1 (the default row C2) | 0, 15 |
| All | | 14 | 38 | 384, 639 |

Decisions:

- **The whole PC1 door went, not only `person/ask`.** No production code builds the door. Its callers belong to
  Learn, the package that first calls them. The scrub stays in `List.Scrub`, with its tests.
- **The raw-bytes entries stay** (`Runner.RunRaw`, `Log.AppendRaw`, `Server.Raw`). They bind to no hub name. Their
  tests also check the element's own refusal of a newer version.
- **The kept readers are real.** `settings.Params` reads both inputs for `Writer.Write`. `help.Ask` reads the
  manifests. `cli` reads `work/state` for `se status`.

## 2. Instructions, not wall time

### The helper

`se/internal/testkit/cost` is the test kit for cost.

- `AtMost(t, label, budget, op)` runs the test binary again under Cachegrind, with only the subtest `label`. The
  budget in instructions is the time budget times the factor.
- The copy calls Cachegrind's client requests around `op`: start before, stop after (`--instr-at-start=no`). So
  the setup before `op` is not counted. A test of the kit counts 14,000,021 instructions each time.
- The copy runs `runtime.GC()` before the count and runs with `GOMAXPROCS=1`. Without these, one count of the
  same work gave 57 M, 63 M and 14.5 G.
- The parent runs the copies in parallel, after the test's body.
- Child processes are not traced. A count holds the test process alone. `AtMostCommand` counts one program
  instead, from its start: R1 counts the built `se-hook`. The hub there is another process and is not counted.
- It skips with the reason when valgrind is missing, under the race detector, or off linux/amd64.
- The client request needs a few lines of amd64 assembly, so `request_other.go` carries one build tag.

### The seven asserts

| Place | Card | Now | Count here | Budget |
|---|---|---|---|---|
| `hook_test.go` T5, a slow responder | AB1.2 | hang-safety only: a `select` with 10 s | none | none |
| `hook_test.go` T8, a PreToolUse | AB1.2 | instructions, 200 calls | 67 M | 47 G (200 x 25 ms) |
| `real_test.go` R1, se-hook with a real hub | AB1.2 | instructions of the program, one call | 43 M | 472 M (50 ms) |
| `index_test.go` T10, cold index and restart | IT1.1 | instructions | 2.1 G, 0.42 G | 61 G (6.5 s), 1.9 G (0.2 s) |
| `index_test.go` T11, three queries | IT1.1 | instructions | 28 M, 2.8 k, 0.4 k | 943 M (100 ms) each |
| `links_test.go` K5, three link queries | IT1.4 | instructions | 6.6 k, 6.2 k, 85 k | 472 M (50 ms) each |
| `watch_test.go` W7, one burst | IT1.2 | instructions | 1.7 G | 4.2 G (450 ms) |

T5 no longer checks that the client waits about 50 ms. That needs the clock port in the static hub's request
time-out, a change outside this cleanup. The test still proves that the client gives up and fails open.

The normal suite now takes about 60 s here, before 52 s. The items package takes about 50 s, before 8 s.

### The benchmark

`cost.Turns` runs the operation (A) and the reference task (B) in turns, five times by default
(`SE_OVERHAUL_REPEATS`). It judges the median of A/B, times B's time on the reference machine, against the
budget. So it never uses a fixed limit alone. The overhaul tests judge against the full requirement budget.

- `se/internal/items/overhaul_test.go`: T10, T11, K5 and W7.
- `se/cmd/se-hook/overhaul_test.go`: T8, and R1 with the built programs and a real hub.
- The reference task is a tenth of the spike's provisional one (`ch5/i2/spikes/push-time/reftask`). It took 206 ms
  here.

### The factor

`TestOverhaulFactor` (`SE_OVERHAUL=1`, `-update` writes `factor.json`) times each reference operation natively
(median of 21) and counts it under Cachegrind. The factor is the sum of instructions over the sum of milliseconds.

- The reference operations are plain Go: JSON, maps and sorting of 2,000 records, and text with a regular
  expression.
- SHA-256 is left out: Go picks its SHA code by the CPU's features, and Valgrind's CPU differs from the real one.
- File work is left out: Cachegrind does not count the kernel.
- Here: 9,434,916 instructions per ms (JSON part 7,982,088, text part 11,901,083). Three other runs gave 8.5 M to
  10.3 M. It is provisional.

## 3. The guardrail

`se/tests/walltime_test.go` parses every `_test.go` file of the module. It fails on `time.Since`, `time.Until`,
`time.Now().Sub`, and `time.Now()` kept in a variable. It allows `time.After`, `context.WithTimeout`,
`time.Now().Add` and `time.Now().After`. Files named `overhaul_test.go` and `Benchmark` functions are the benchmark.

The case-file suite of iteration 1 is allowed by name: `tests/runner_test.go`, `memory_test.go`, `real_test.go`,
`judged_test.go` and `claude_test.go`. Their tiers gate them (correction of the integrator).

Red on the tree before part 2, after that correction:

```
18 reads of the wall clock in normal tests
cmd/se-hook/hook_test.go:179 (TestASlowResponderPasses): time.Now() kept as the start of a measurement
cmd/se-hook/hook_test.go:274 (TestUnderTheBudget): time.Now() kept as the start of a measurement
cmd/se-hook/real_test.go:90 (TestRealHookTime): time.Now() kept as the start of a measurement
internal/items/index_test.go:558 (TestTwoThousandItems): time.Now() kept as the start of a measurement
internal/items/index_test.go:599 (TestQueriesAtFiftyThousand): time.Now() kept as the start of a measurement
internal/items/links_test.go:135 (TestLinksBothWaysAtFiftyThousand): time.Now() kept as the start of a measurement
internal/items/watch_test.go:401 (TestBurstAtFiftyThousand): time.Now() kept as the start of a measurement
```

The list shows the first line of each of the seven places. Each place also had its `time.Since` lines.

## 4. One fixture

`sample()` in `se/internal/cli/line_test.go` took the first fixture of a type and skipped an empty answer. Now
`samples()` names the example of each reply type: `answer/what-is-dsm.yaml` and `settings/a-session-setting.yaml`.

## Other changes

- `internal/io/programs/scan_test.go` names `internal/testkit/cost/cost.go` as a door: it starts Valgrind.
- `newRealRig` skips with `SE_HUB_OFF=1`. With the hub off, the built `se-hook` uses a bus of its own. This failed
  on the night branch before this cleanup too, under `SE_REAL=1` through the fake hub's hub-off run.
- `internal/items/race_test.go` is gone: no test reads `raceOn` now.
