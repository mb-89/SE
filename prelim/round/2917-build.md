# The build of #2917: a measurement that did not run is a warning

Built ahead of the yes, on `provisional/2917-now` from the package, joined at `33c1ed365`. A no throws the branch away.

**What a person sees.** `se test` keeps a warning for each cost test that could not count, with the cause and the remedy, such as "valgrind is missing; install valgrind". `se status` counts it. It goes when the test measured. A release of SE runs such a test again and waits for it, unless the rule `test.not-run` is off. On a computer with Valgrind the cost tests now count in each `se test`.

## Commits

- `20749cd57`: the build. It is `2442352cc` of the trial branch on today's package, and the way to Valgrind (CH8), which is new.
- `74eb93ce5`: the finds of the reader, and a test that asked for the operating system.
- `3218c0f61` and `c183353e7`: join the package at `89065d000` and at `33c1ed365`.

## Tests

`se test` by impact against `f4da6f0ae`, in nine parts, on `20749cd57`: chosen 2492, passed 2252, failed 2, not run 238.

- The two red ones are repaired and green now. `TestOnlyTheOSDoorDependsOnTheOS` found a use of `runtime.GOOS` in my new test. `TestNoWallClockInNormalTests` was the fault of the package that `89065d000` repairs.
- After the repairs, the touched parts again: 203 chosen, 194 passed, 0 failed, 9 not run; `se/internal/land` with the tests of the report: 78, 77, 0, 1; the cost tests and the look for the wall clock on the join: 114, 107, 0, 7.
- On the join with `33c1ed365`, `testsel`, `land` and the cost kit: 274 chosen, 263 passed, 0 failed, 11 not run.
- Not run, by kind: nearly all need `SE_REAL=1` (the real git, go, daemon and modules). The rest: the paid agent, the measurements of time (`SE_OVERHAUL=1`), a module that is missing in the cache of this machine. Jest is not installed, so no JavaScript test ran.
- Red first: the new tests did not compile without the build. The case of the reader was red by itself.
- One part chose 746 tests, more than the 400 that one run may have. I had put too many folders into it.

## Choices

- The kit looks for Valgrind on the PATH and then in `/usr/bin` and `/usr/local/bin`. Instead of: the seal of `se test` lets Valgrind through. Why: the seal serves each project, and only SE's own cost tests need the tool.
- A warning closes when the file no longer holds the test. Instead of: when a run did not name it, as the trial did. Why: a run that asks only for another test of the file closed it (the must of the reader).

## Deviations from the Design

- `se test --all` does not run such a test again when its pass is kept. The Design says it does, but `--all` is the same ask as no name today (CK3.1 S9). The warning stays open, and its remedy names the test. The sentence in the Design should go.
- The fixture of the built-in manifests is not changed: the kit makes it today.

## What it costs

The 14 files with cost tests take 66 s in a sealed run here; before, they skipped and took 16 s. A change that touches them pays that once for each change of their inputs.

## Known, and left

- Two such warnings at the same line of one file: the newer one is dropped until the next run. It needs a file with two cost tests and an edit that moves one to the line of the other. A release is not affected.
- Valgrind in another folder, as `/opt` or Nix, is not found in a sealed run. A link in `/usr/local/bin` helps.
- A warning made with `SE_REAL=1` or `SE_OVERHAUL=1` names a plain `se test`, which skips such a test for the other reason and leaves the warning open.
- No test in `se/internal/land` stops a whole release for a missing measurement. The part of `All` is tested.

## Conflicts with the other branches (git merge-tree)

| Branch | File | What to take |
| --- | --- | --- |
| `3030-on-package` | `se/internal/testkit/cost/cost.go` | this branch: its other sentence says that only `SE_REAL=1` counts, which is no longer true |
| `merge-test-on-package` | `se/internal/testsel/testsel.go` | both fields, `skipped` and `met` |

`3030-on-package` also meets the package itself in `se/internal/testsel/golang.go`. None with the other `*-on-package` branches, `settings-by-word` and `main`.
