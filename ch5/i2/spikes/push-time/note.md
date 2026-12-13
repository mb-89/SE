---
title: SP11 Push time on a managed machine, spike note
---
# SP11 Push time on a managed machine (R22, Q21.a, Q2)

Package SP11 of iteration 2. Design input and open points: [`ch7/i2/packages/SP11.md`](../../../../ch7/i2/packages/SP11.md).
Raw numbers: [`results.txt`](results.txt). Scripts: `run.sh` times the runs, and `count.sh` counts process starts and
file opens. `scale.sh` builds the scaled load, and `scan.sh` is the emulated start scan. `reftask/` is the
provisional reference task, and `vale/` holds the Vale settings used.

## Claim

The Q2 push budget holds for `go test` and Vale at the size of iteration 2. It holds with a cold and a warm cache,
on the reference machine and on a managed machine (Q21.a). The budget is 300 s; Checks has 173 s of it, and the test
run 120 s ([`ch5/i2/fit/budgets.md`](../../fit/budgets.md)).

## Verdict

- **Reference machine: held.** At 240 packages the worst run, the whole suite with a cold cache, takes 65 s. That
  is 54 % of the 120 s test share. A typical one-file push takes 8 s.
- **Managed machine, warm cache: held (estimate).** A one-file push takes 26 s to 37 s.
- **Managed machine, cold cache: failed for the test share.** The whole suite with a cold cache takes an
  estimated 130 s to 165 s. That is more than the 120 s test share. It is less than the 173 s
  Checks share, and less than the scaled limit if the reference task slows as well (finding 1).
- The R22 tripwire did not fire on the reference machine. On a managed machine the first push after an install
  is at risk. The lever is the Go build cache, not the selection of tests.

## The machine

This container is the reference machine of the Methods page, the cloud box: 4 cores, 15 GB, Go 1.24.7. It is
managed by others, but no scanner runs in it, so it shows none of the slowdown of Q21.a. A process start costs
1.5 ms and an open and read of a small file costs 4.2 µs.

The spike therefore emulates the managed machine in two parts:

1. **Process starts, timed.** With `go test -toolexec scan.sh -exec scan.sh`, each compiler, linker and test
   binary start waits 100 ms first. Go runs these in parallel, as a scanner would see them.
2. **File opens, modelled.** `strace` counts the file opens of one run. Each open costs 0.4 ms more, 100 times
   the measured cost (Q21.a). The range is all opens one after the other (high) or spread over 4 cores (low).

For the estimates, a process start costs 150 ms, 100 times the measured 1.5 ms. The timed 100 ms wait is scaled
up by 1.5. These costs are guesses after Q21.a. A real scanner keeps the verdict of an unchanged file, so a warm
run likely costs less than the model says.

## The load and how it was scaled

- **se24:** the module `se/` as it is now. 24 Go packages, 140 Go files, 28,829 lines, 59 test files.
- **se240:** `scale.sh` copies the module 10 times into one module and rewrites the import paths. This gives 240
  packages, against 237 work packages in [`ch6/i2/packages.md`](../../../../ch6/i2/packages.md). The cards name only
  98 distinct Go directories, so 240 packages is a worst case. Each copy keeps its real compile and test work.
  The copies do not import each other. So a one-file change reaches its own copy only, as in a real module where
  one change reaches its dependents, not the whole tree.
- **The one-file change:** a new exported function in `internal/api/api.go`, the package with the most dependents
  (13 of 24). A comment is not a change: Go makes the same output and nothing reruns.

## The numbers (seconds, the mean of two runs)

| Run | se24 | se240 | se240, emulated managed |
|---|---|---|---|
| Reference task | 2.0 | 2.0 | 3.8 (model) |
| `go test ./...`, cold build cache | 14.3 | 65.2 | 99 timed with 100 ms per start; 130 to 165 (model) |
| `go test ./...`, warm, all results cached | 0.5 | 4.1 | not timed; 5 to 10 (rough model) |
| `go test -count=1 ./...`, warm, the whole suite reruns | 4.8 | 21.7 | 30 to 45 (rough model: test binary starts only) |
| `go test ./...` after the one-file change | 4.3 | 8.3 | 17.7 timed with 100 ms per start; 26 to 37 (model) |
| `go vet ./...` after the one-file change | 1.7 | 5.9 | not timed |
| Process starts, cold run / one-file run | 530 / 104 | 2,520 / 320 | |
| File opens, cold run / one-file run | 22,446 / 9,339 | 114,493 / 35,485 | |

After the one-file change, Go reran the tests of 2 packages. The other 198 test results came from the cache, since
their test binaries did not change. A change in a function body that tests call reruns more; the whole suite with
a warm cache (21.7 s) bounds that case.

Vale 3.9.1 (built from its source tag, the built-in Vale style and SE's word rules). Vale keeps no cache, so its
cold run and its warm run take the same time. Its own start, with the dictionary load, is about 0.25 s.

| Vale run | Seconds | Process starts | File opens |
|---|---|---|---|
| One small file (6 KB) | 0.3 | 1 | 14 |
| One large file (`board-export/work.md`, 185 KB) | 2.2 | 1 | about 14 |
| All 309 Markdown files of this repository (4.2 MB) | 10.8 | 1 | |

On a managed machine, Vale costs one process start (0.15 s) and a few file opens more. Vale is not at risk. Its
time grows with the size of the file, not with the machine.

## The Q2 split per element (R22)

Q2.push, 300 s on the reference machine. The 5.6 split stays in total. The spike breaks the "other checks" (28 s)
into Vale, `go vet` and the rest, and gives each part the measured worst case. Model and network waits are not budgeted.

| Element | Share (s) | For | Measured worst, reference | Estimated worst, managed | Holds on managed |
|---|---|---|---|---|---|
| Checks: select tests | 5 | the test selection (in process) | not timed | no process start | yes |
| Checks: run the affected tests | 120 | worst: the whole suite (Q11.a) | 65 cold, 22 warm | 130 to 165 cold, 30 to 45 warm | warm yes; cold no |
| Checks: `go vet` | 8 | static checks of the changed packages | 6 | 10 to 15 | yes |
| Checks: Vale | 3 | the changed prose files | 2.2 (185 KB file) | 2.5 | yes |
| Checks: other checks on the warm model | 17 | SE's own checks, in process | not timed | no process start | yes |
| Checks: retest after dev moved | 20 | retest under 3 workers | like the one-file run, 8 | 26 to 37 | at risk; see R22 fallback |
| Version control | 10 | commit and merge (SP10 decides library or Git process) | not timed | each Git process 0.15 s more | yes |
| Agent binding | 1 | the request in, the verdict out | not timed | in process | yes |
| Process steps | 5 | the pre-push guard's verdict | not timed | in process | yes |
| Work queue | 5 | the merge rule | not timed | in process | yes |
| Items | 5 | reconcile the index with the merged tree | not timed | file reads, see Q21.a | yes |
| Log | 1 | record the push and its verdict | not timed | in process | yes |
| Margin | 100 | | | | |

Two elements start outside processes. Checks starts the Go command, the compiler, the linker, a test binary per
package and Vale. Version control starts Git, unless SP10 picks a library. Only those two meet R22. The other elements
run inside SE's process and meet only the file part of Q21.a.

The other Q2 budgets:

- **Q2.install** (300 s). The first push after an install pays the cold cache. That is about 43 s of compile at 240
  packages (cold minus warm whole suite), and up to 3 times that on a managed machine. The install line can warm
  the cache with `go test -run '^$' ./...`, which compiles each test binary and runs nothing. Then the cost moves
  to Installation's 200 s share. That is a choice for the person, see Open.
- **Q2.next** (30 s). No `go test` and no Vale on this path. The file part of Q21.a adds about 0.8 s to a cold
  index of 2,000 items (2,000 opens at 0.4 ms). Items keeps its 13 s.

## Findings for later packages

1. **The reference task decides Q21.a.** The provisional task is mostly CPU work. On a managed machine it slows
   from 2.0 s to about 3.8 s, so the scaled limit grows by 1.9 times. A task with no file work would not grow, and
   the cold managed push would then fail the test share. The reference task must contain process starts and file
   opens in the mix of a push, or Q21.a cannot hold through scaling alone. Owner: Learn (the bench), with the
   person's choice of the task.
2. **Keep the Go build cache warm.** Cold to warm is 65 s to 8 s for a one-file push. Each new worker or machine
   starts cold. CK packages that run tests should keep `GOCACHE` per machine, never per session, and warm it at
   install or session start.
3. **Go's test cache does the selection.** A one-file change reruns only the tests whose binaries changed (2 of
   200). SE's own test selection adds value only where Go's cache cannot see a change, such as test data files.
4. **`-exec` turns the test cache off.** Go caches no test result run with `-exec`. A door that wraps test
   binaries (for a sandbox or a timer) must not use `-exec`, or each push reruns the whole suite.
5. **The R22 fallback helps.** The pre-push hook reuses the merge step's verdict for the same tree. This removes
   the second run of the same tests, so the retest share is no longer at risk. It does not help the first, cold run.

## Answers

- Time `go test` with a cold and a warm cache: done, on 24 and 240 packages, two runs each.
- Time Vale: done, Vale 3.9.1 installed; no cache exists, so cold equals warm.
- Each element's share of Q2: the table above.
- On a real managed machine: not timed. The numbers there are an emulation and a model. See Open.

## Open

- No real managed machine was used. Question for the person: run `run.sh` and `count.sh` once on a managed
  machine? They need Go, `strace` (for the counts) and the scaled load from `scale.sh`.
- The reference task is provisional (finding 1). Question for the person: which task, and should it hold process
  starts and file opens?
- Old SE dropped Vale (CR-13 #829), but R22 and the iteration 2 cards still name it. The spike timed it anyway.
