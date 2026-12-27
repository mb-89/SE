# Which tests a change selects now, and what the selector can miss

State of 27 Dec 2026, provisional. It stands on the branch provisional/selection-repair. The person decided for E with A.
B, C and D are off.

## The count

Counted over the last 25 commits on main. No test ran for it. SE has about 2450 tests.

| Way | What it is | Sum | Median | MOD1.12 | A change of comments |
|---|---|---|---|---|---|
| Before | a changed file selects each test whose program holds it | 28447 | 1080 | 2358 | 817 |
| A | a module whose contract tests pass stops the change | 27792 | 1080 | 2358 | 733 |
| B, off | A, and contract tests for five more packages | 25017 | 1053 | 2254 | |
| C, off | B, and a stop for a changed `module.yaml` | 23560 | 1053 | 1650 | |
| D, off | contract tests for every folder | 6445 | 117 | 941 | |
| **E with A, built** | a test runs when something that it uses changed | **11394** | **201** | **1542** | **0** |
| the same, and the tests that walk whole folders after each change | see `tests-that-walk-folders.md` | 14561 | 337 | 1641 | 143 |

The median is the middle commit. MOD1.12 is commit 07a00f95b, and the comments are commit 253f7fed8. A selection takes about
3 seconds here, at most 4.2. It took about 1 second before.

## The six most costly places

| Place | What a typical change selected before | Now |
|---|---|---|
| each `module.yaml`, bound in one file by `se/modules.go` | one more error: 2169 | 243; a changed line of an old entry: 1431 |
| the message fixtures in `msg/kit` | a copy of all manifests changed with each manifest: about 1820 | gone since commit a9caebd |
| `errid`, all error numbers in one file | one more error: about 2370 | 50; a changed number: 416 |
| `work/state`, the state of the work | about 1570 | the function that reads the state: 181 |
| `io`, the interfaces of all doors | a new interface that nobody uses: 2358 | 0 |
| `io/files`, the files on the disk | about 2180 | the function that reads a file: 437 |

The rest of the cost is real use. Most of it comes from old entries of a `module.yaml` that change: nobody can see from the
code which test needs which entry.

## What the selector can miss

The release run runs every test, so it catches each of these.

- **A door behind the usual way.** Reflection, a plugin or another process calls the code. Example: a test starts the built
  program, and the program calls the changed function.
- **A test that walks a folder.** Example: a rule on SE's own code finds a fault in a new file. 143 tests are of this kind.
- **A path that a test puts together itself.** Example: it reads `name + ".json"`. A path that stands in the test counts.
- **A new entry in a data file.** A test misses it when it gets all entries through a function with an argument, or in a field.
- **A new value.** An `if` that compares with one value has to know the new one, or a switch with few of the values.
- **The first value of a variable.** It stops the program, and the test does not use the variable.
- **Another machine.** Example: a new version of Go, or another environment variable.
- **A contract that does not show the fault.** See the next list. This one happened in the planted faults.

## Which contracts show real output

A contract stops a change only when a test of it uses what changed, ran and passed. A test that skipped itself proves nothing. Nor
does a contract stop anything when it changed too, or when a file with its expected results did.

| Module | Does its contract compare real output? |
|---|---|
| help, checks, process, settings, work | yes, a few examples of the answers; not each text |
| osdoor, files, programs, vcs, clock, harness, statedir, watch, hub | the fake one always. The real one only with SE_REAL=1; without it a change of the real one goes on to its users |
| forge | none: its file `contract_test.go` holds no test, so it stops nothing |

In the 25 commits a contract stopped one change: that of the module work in 2173ba9, before 30 tests.

## The planted faults

FAULTS

## Should a change of comments select anything?

Built: no. Lines such as `//go:build` count as code. So does a comment in a file that a test reads by its name.
