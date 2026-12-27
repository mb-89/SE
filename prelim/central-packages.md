# Which tests a change selects now, and what the selector can miss

State of 27 Dec 2026, provisional. It stands on the branch provisional/selection-repair-2. The person decided for E with A.
B, C and D are off.

## The count

Counted over the last 25 commits on main, before the last repair of the rule for new constants (S3d). No test ran for it. SE has about 2450 tests.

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
- **A contract that does not show the fault.** Example: the clock below. See also the next list.

## Which contracts show real output

A contract stops a change only when a test of it uses what changed, ran and passed. A test that skipped itself proves nothing. Nor
does a contract stop anything when it changed too, or when a file with its expected results did.

| Module | Does its contract compare real output? |
|---|---|
| help, checks, process, settings, work | yes, a few examples of the answers; not each text |
| osdoor, files, programs, vcs, harness, statedir, watch, hub | the fake one always. The real one only with SE_REAL=1; without it a change of the real one goes on to its users |
| clock | the fake one exactly, since the planted fault. The real one only with SE_REAL=1. A clock may run at any speed, so no test states one |
| forge | none: its file `contract_test.go` holds no test, so it stops nothing |

In the 25 commits a contract stopped one change: that of the module work in 2173ba9, before 30 tests.

## The planted faults

Each fault went alone into a scratch copy, never into a commit. "Behind a contract" counts the tests that did not run because a
contract passed. "Found" means that a selected test failed.

| Kind | Place of the fault | Selected | Behind a contract | Found |
|---|---|---|---|---|
| changed body | a guard no longer sees a write to `/dev/null` | 128 | 0 | yes |
| changed body | Git's list of changed files loses its end | 31 | 166 | yes |
| constant | the form of the time in the log | 32 | 0 | yes |
| constant | how far back SE looks for a broken state | 43 | 22 | yes |
| type or field | the name of a field in the kept results of tests | 297 | 0 | no. No test finds it, of 305 that ran, and it breaks no promise |
| type or field | the type of a field of a help entry | 28 | 30 | yes, the package does not build |
| new value | one more level of a rule | 460 | 0 | yes |
| through an interface | the real files are listed in reverse | 340 | 0 | yes, with SE_REAL=1 |
| through an interface | the fake Git gives a wrong branch | 1 | 644 | yes, by the contract itself; then the 644 run too |
| through an interface | the harness gives no working folder | 47 | 0 | yes, with SE_REAL=1 |
| through an interface | the port of the hub says that nothing was written | 125 | 358 | yes |
| through an interface | the fake clock moves twice as far | 301 | 674 | **missed at first**: `TestProgress` of the installer finds it. Yes with the new example |
| data in the program | the remedy of an error | 1434 | 0 | no. It breaks Q17.a, so branch provisional/test-gaps has a new test, which finds it |
| data in the program | a field of an item template needs more | 66 | 0 | yes |
| start of the program | a new `init` that stops the program | 1631 | 0 | yes |
| changed output | the words of a push about its tests | 123 | 0 | yes |
| changed output | the line of a refusal | 128 | 0 | yes |
| code and contract together | a line of `se next`, with its example gone from the contract | 70 | 0 | yes |
| code alone | the same line, the contract as it was | 48 | 22 | yes, by the contract too |

So 16 of 19 were found at first. No test found two of them:

- **The renamed field** breaks no promise. SE writes and reads the field under one name, and no other part reads it. After such
  a change SE does not know its old passes any more, so tests run once more. SE keeps no old formats (DEC-U66).
- **The changed remedy** said "run nothing" where an install is needed. By Q17.a such a remedy names the setup command. The
  about 240 selected tests that had not run did not find it either. One of them needs the real Claude Code and did not run.

One was missed behind the contract of `io/clock`. That contract asked only whether the clock moves far enough. It says now that
the fake moves exactly as far as it is told. The same fault and one more of its kind are caught. The contract says nothing of the
speed of a clock: a clock may run at any speed.

## Should a change of comments select anything?

Built: no. Lines such as `//go:build` count as code. So does a comment in a file that a test reads by its name.
