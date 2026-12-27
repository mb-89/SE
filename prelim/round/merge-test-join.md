# The test of a merge joined with the package: the numbers

Bottom line: `provisional/merge-test` (a36dee8f9) stands on `provisional/package-real` (290b488b5), and a choice of tests that breaks ends the line red there. Code: `baf40d578`. This file does not go in with the work.

| What | Result |
| --- | --- |
| `se test` by impact | 378 of 2535 selected: 347 passed, 31 not run, none failed |
| The four test files of the counts | 23 of 23 passed; 5 of them failed before the code |
| `gofmt`, `go vet` of the changed packages | clean |

`se` chose the tests with the whole piece as one change on the package. They ran in one run, with no `claude` on the PATH, on Linux.

## `sh tools/merge-test.sh` on a clone

| Change | The join alone | Now |
| --- | --- | --- |
| A panic planted in the choice of the tests | exit 1, but `ran 0`: se-flow reads "no result" | exit 1, `ran 1, failed 1`, with the panic and its place |
| `se/tests/cases/S4.json` alone | **exit 0, `ran 0`: a pass with nothing run** | exit 0, `ran 4, passed 4`, in 161 s |
| A new table that no test reads, with a tested change of code | not run | exit 5, no counts: "no test says that it reads it: se/tests/cases/new/N1.json" |
| `README.md` alone | not run | exit 0, `ran 0`, with the reason: that is right |

So a changed table runs the tests that say `// se: reads <path>`. When no test says it, there is no result, also beside tests that passed.

## What the join changed

The text joined with no conflict, but the result did not build: the package has a new branch in `testsel.go` for a broken choice, and it needed the field that merge-test added. That repair is in the join.

## Not run

Tests with real modules, the real daemon and real git (they need `SE_REAL=1`); tests that start a paid agent; walks on the installed program; cases of the tables that are not built yet; Windows and macOS. No GitHub workflow ran, and `merge_test` is set nowhere.

## Left as it is

- A changed script or page that no test covers stays hidden when another test of the same change passes. It was so before.
- Some tests read files by a built path, and nothing chooses them for a change of that file alone, for example the JSON of `ch5/i2`. `prelim/tests-that-walk-folders.md` has the list.
- A change of the walks alone gives no result: their tests need `SE_REAL=1`, and the line clears it.
- A plain `se test` after an edit of a table now takes about 160 s.
- The reader did not read `baf40d578`, which repairs the reader's finds.

## Note for #2610

When #2610 is in, `docs/scripts/` stays out of `isProgram` (`se/internal/testsel`). Otherwise a changed script of the docs is code with no test, and the merge gets no result. This is a note only: no code for it is here.
