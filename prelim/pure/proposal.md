# Pure functions: mark, check, and cache where it pays

## Bottom line

Do it, with one change: **the mark and the cache are two decisions.** `@pure` is a promise that the tests check. Caching is an option on the mark, and a measurement decides it. "Pure, so always cached" fails twice: most pure functions are cheaper than their cache, and some that look pure are not.

**For obs's tests the cache is not the answer.** Obs caches 27 functions already, and more caches changed nothing we could measure. The suite needs a fifth less CPU time, but from three other changes: a faster YAML loader, test data built once, and the tests' tiers kept in a file. A cache pays in two places: a second build of a small note with diagrams (0.7 s of CPU instead of 3.0 s), and two slow test packages of SE (64 % and 92 % less). se-flow does not need it.

A review tried to break the spike and did. What it could repair is repaired; the rest is under "What the check does not see".

## What others do

| Who | How | Lesson |
|---|---|---|
| Python `functools.cache` | Decorator; obs uses it 27 times | Checks nothing; all callers share one result |
| joblib, streamlit | By arguments and the function's own source; joblib on disk, streamlit in memory unless told otherwise | A changed helper gives a stale result |
| Haskell, D, Nim | The compiler knows purity | Haskell still does not cache by itself |
| Skip (Facebook research, ended 2018) | Purity is proven, then the developer opts in to the cache | The model for this proposal, but here purity is tested, not proven |
| Bazel, Nix, `go test` | Cache big steps by their inputs | Few, large, declared |
| Go, JavaScript | No decorator for functions; a wrapper, `var f = pure.Keep(g)` | Go needs its own analyzer |

## The rule

1. A function marked pure rests on its arguments and the installed package alone, and the tests refuse one that does not.
2. Its answers are kept in the process only where a measured test run saves more than 0.1 s, and in files only where one call costs more than 50 ms.
3. An argument of a kept function is a plain value that `==` compares whole. A method of an object that changes is refused: its kept answer goes stale.
4. Callers get a copy of a kept answer, or the tests compare the shared one. **This fails for 18 of the 26 shared answers in obs:** they are compiled validators, a parser and a unit registry, which cannot be compared. Each is an object that needs one owner, not a pure answer.

The two limits are my choice. The package's own files count as code; else 18 of the 27 functions obs caches today would be refused.

## What we measured

CPU time on a busy Linux machine; nothing on a slow laptop.

| obs, CPU, mean of 3 rounds | before | after |
|---|---|---|
| Suite, 4 workers | 33.8 s | 29.5 s first run, 27.1 s later |
| The same without the new caches | 33.8 s | 29.2 s first run, 28.0 s later |
| The same with diagrams and equations kept over runs | 33.8 s | 26.5 s |
| Only the faster YAML loader (2 rounds) | 34.4 s | 30.9 s |
| Note with 2 diagrams and 1 equation, second build | 3.0 s | 0.7 s |
| The same: program starts / files opened | 15 / 2,718 | 1 / 1,257 |

- Rounds differ by up to 2.8 s, so a difference below about 2 s says nothing. The note's starts and files are from `strace`, which also counts Chromium's own processes.
- In one process, the suite's 151 program starts fell to 145 and its 38,353 opened files to 26,447. The review did not repeat this count, nor the build of obs's own spec (1.7 s and 1.5 s, noise).
- **Over runs** I keep diagrams and solved equations. The key is the arguments, the modules the function reaches by import, and the installed package versions. Of the last 45 commits, 24 changed obs's code, but only 11 the code behind equations and 3 the code behind diagrams.
- **Too cheap to keep** is measured: `OBS_PURE=measure` writes notes, and `report.py` reads from them what each mark should say. Of the 27 functions cached today, about half save more than 0.1 s per suite run (13 in one run, 15 in another). A mark without a cache costs nothing per call.
- **The check** adds about 3 s CPU. It refused 9 of 14 planted impure functions, and a source scan finds 2 more. The review planted 20 harder ones: the check refused none of them, and 8 after the repair. All 1539 tests pass under the repaired check.

| SE, CPU, one run each | before | 2 functions kept | plus 1 shared contract checker in the tests | review: before and all three |
|---|---|---|---|---|
| guard, tests A-H | 250 s | 99 s | 85 s | 269 s, 97 s |
| testsel, tests A-F | 47 s | 5.3 s | 3.8 s | 43 s, 3.5 s |
| `se help` (5 runs) | 0.77 s | 0.36 s | | 0.73 s, 0.33 s |

- Kept are the built-in manifests and the process model. `se help` starts as many programs and opens about as many files as before; most of that is git.
- The analyzer needs about 30 s of CPU for all of SE. Of 15 planted impure functions it refused 2, and 8 after the repair. It refused my first declaration, because the function read its files through an interface. It also refuses the contract checker: an object with a lock needs one owner, not a cache.

**se-flow:** no. In the four test files I profiled, its own code is at most a fifth of the time; the rest is Node itself.

## Faults it brought out

- **obs:** a Mermaid gantt chart draws a line for today. Kept, it went stale within minutes and a test failed, so such drawings are now left out. Even without a cache, the same note gives another document on another day.
- **SE:** `resolve.Items` and `process.Installed` write into data they were given. That is harmless today, and wrong once answers are shared. The comparison in the tests found both; the analyzer's list of suspects missed the first.
- A test that replaces a dependency gets the old answer. One obs test did; it now says `with pure.fresh(...)`.

## The hub

The hub keeps what an owner wrote; `Keep` keeps what can be computed again. So neither needs a second mechanism. `Index.State` and SE's roughly 40 home-made caches could move onto `Keep` one by one; I did not try that.

**Your decision:** `TestNoGlobalState` forbids package variables, so it fails on `var f = pure.Keep(g)`. It already allows compiled regular expressions. I recommend allowing `Keep` too, for functions the analyzer accepts. The other way is to pass the cache through about 20 places. The test also fails on the shared contract checker, which stands twice in the test helpers as a `sync.OnceValues`. That one should stand once, and needs its own exception.

## The number for the statistics

**Share of code lines in functions that touch the outside world themselves and are in no door module.** Smaller is better. **A mark changes nothing in it.** obs: 22.8 % on 17 November, 20.4 % today, **22.1 % with the spike**. So the spike makes this number worse, only because the decorator's own file reads files and the environment; without that file it is 19.2 %.

- The first version said 18.1 % for the spike. That was not honest: it left out every marked function, though 17 of them read the same files as before, and it called the new file a door. Marks alone made 1.2 points of the fall.
- **Cost:** for obs, a script reads any commit from Git in about 0.3 s. For SE, the analyzer needs a checkout and about 30 s. SE stands at 27 %, with its doors counted in, because it has no list of doors yet. The two numbers do not compare.
- **Gaming:** call a module a door, or pass a read in as a function. So review the door list. The plain share of pure functions is worse: splitting a function raises it.
- **It is not your complaint.** "The same thing again and again" is the seconds spent on answers a test run already had. Today only marked functions can count that, so work repeated in unmarked ones stays unseen.

## What the check does not see

- **obs:** only the first 5 different calls of a function per process are checked, and only what the tests call. A setting read when a module loads passes. So do a file's size, a warm thread, a value inside an object that changes, and the machine's locale.
- **SE's analyzer:** a variable set from the environment at the start, the machine's time zone in `time.Unix`, a `String` method that asks the clock, an address, the order of a map.
- **SE's comparison in the tests** looks at hits 1, 2, 4, 8 and so on. A change between two looks is handed out until the next look, or never found. Outside tests nothing looks.
- A function that asks itself for the same argument waits for ever in Go.
- With several threads, Python runs the body once per thread; the answers are the same, the time is not saved.

## What it does not solve

- Program starts and file reads, except where a kept answer replaces a whole tool. They cost most on a slow laptop, so "read once at the edge" stays separate work.
- Kept files are never deleted yet, and another installed browser does not change the key.

## Steps

| | Step | Size |
|---|---|---|
| 1 | obs: faster YAML loader, shared test data, tiers in a file; this is the whole gain of the suite | small |
| 2 | obs: diagrams and equations over runs, with clean-up | medium |
| 3 | obs: `@pure` and its check in CI, on the 8 kept functions whose answers can be compared. It finds faults and saves no time | one file of about 390 lines |
| 4 | SE: fix the two writers, then `Keep`, after your decision | about 220 new lines, 6 files changed |
| 5 | SE: the analyzer in CI | about 1,450 lines, written |
| 6 | Both: the number in the statistics | small |

Start with 1 and 4. The code is in `spike/`, with a README.
