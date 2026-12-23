# The baseline of the overhaul

**In one line:** SE has 289,529 lines that a contest can cut, and more than half are tests. One full run of the tests takes 18
minutes here and 39 on GitHub. All features that are not the core are only 30 % of the lines.

**The goals stand in `debt.md`.** Its lines of code (128,979) and of tests (122,064) are counted as the tab Statistics does. This file
counts more: data, settings and texts too, and where all of it lies.

Measured at `provisional/dev` 406f75125 of SE and d571d7b of the flow tool, on 23 December. The numbers
move with the branch. The scripts here make them again.

## Lines (`count.py`, `lines.yaml`)

| Kind | SE | Flow tool |
|---|---|---|
| Tests | 151,798 | 23,525 |
| Program | 117,452 | 22,989 |
| Process, templates, manifests | 11,416 | 2,173 |
| Settings | 8,863 | 769 |
| **All four together** | **289,529** | **49,456** |
| Texts | 21,305 | 992 |
| Written by a program | 46,321 | 0 |

- For each line of program SE has 1.3 lines of tests.
- 24,203 of the written lines are the copy of the flow tool in `.flow/`.
- One test table of 9,725 lines compares with a program that is gone. Nobody would miss it.

## Time of the tests (`times.py`, `times.yaml`)

| Where | Time | What it is |
|---|---|---|
| Here, 4 cores, nothing kept | 18 min | `se test --all`: 2,739 pass, none fails, 270 do not run here |
| GitHub, job `work` | 16 min | all tests with no real program |
| GitHub, job `real` on Linux | 39 min | 42 packages, one after the other |
| GitHub, job `real` on Windows | 38 min | the same 42 packages |
| Flow tool on GitHub | 5 min | tests and pages side by side |

The requirement Q11.a asks for 2 minutes. So half of today's time is a first step, not the goal.

Where it goes, in the run 51381127341. That run was red: some tests failed, and the times are of all that ran.

- **The same thing twice.** The job `real` runs whole packages, so it repeats tests that need no real program. On Linux their times
  add up to 1,474 s, against 976 s for the tests that do need one. On Windows it is 995 s against 972 s.
- **One after the other.** The job `real` runs one package at a time. In `work` four run at once.
- **A few packages.** Ten of 105 take 81 % of the time of `work`. In `real` ten of 42 take 89 %. The first are `cmd/se`,
  `internal/land`, `internal/guard`, `internal/app` and `tests`.
- **One test of 194 s**, `TestRealProgramStarts`, on both systems.
- **Building** and waiting take about 200 s of the 887 s in `work`. That is worked out from the sum of the packages, not measured.
- **Not measured:** how much of the time starts programs, and which two tests prove the same sentence. Step 7 looks for the second.

Causes that another session found and did not repair (measured with 4 cores, alone on the machine, where the run took 675 s):

- `TestCases` takes 109 s: it runs its cases one after the other. `TestRedRun` takes 29 s, `TestSizeOfAReview` 24 s.
- Only 12 test files let their tests run side by side. So the longest package sets the end.
- Tests that sleep are few. Waiting is not where the time goes.
- 15 places count instructions, each with a copy of the test program. Nobody measured them.
- The kept results hold no times. With them the next run could begin with the longest test.
- The check of all requirements takes 3.2 s at each push: 1.2 s of it read old texts again that never change, and 0.7 s list the
  packages once more.
- One named test takes 1.55 s: 0.35 s list the packages, and Git is asked for its state 13 to 14 times.

## Where work was done again

Another session counted 2,625 commits of 6 to 23 December. The three days of the first build bend the numbers, so these are from
11 December on.

- **Many must touch one file:** `cmd/se/main.go` 93 commits, `io/io.go` 85, `msg/contracts.cue` 80, `app/app.go` 80,
  `checks/module.yaml` 73, `checks/check.go` 62.
- **Why `app.go`:** a module names its command in its own manifest, but `app.go` names by hand which function answers. A table for
  each module, joined in one loop, would have spared up to 26 of 58 commits. The issues #2863 and #2760 move the commands anyway.
- **Two commands for settings:** `se config` and `se cfg` do the same thing, so a rule on settings is made twice. That is one way in
  place of two, for step B of the contest on code. First every setting must stand in a manifest, and `reset` needs a counterpart.

These are places to look at, and no verdict.

## Features (`features.py`, `features.yaml`)

43 features, each with its lines, its tests' time, what it serves, whether somebody was seen using it, and what is lost without it.

| Level | Features | Lines | Share |
|---|---|---|---|
| 1: nobody would miss it | 4 | 20,725 | 7 % |
| 2: a few would | 12 | 23,225 | 8 % |
| 3: some would | 10 | 43,144 | 15 % |
| 4: most would | 3 | 18,290 | 6 % |
| 5: the core | 14 | 184,145 | 64 % |

**What it means for the contest on code:** half cannot come from features alone. Levels 1 to 3 together give 30 %. The rest must come from
the core: fewer lines for the same thing, and fewer tests for the same proof.

How far to trust it:

- The level is my judgement. Nobody checked it yet.
- "Seen" rests on one session's transcript, the commits, and the comments on 97 issues. A second session looked at its own log. It
  found no run of `bench`, `form`, `mode`, `services`, `showcase`, `trust` and `cfg renew`, and no text that names them. Both logs are
  of people who build SE, not of its users. The transcripts of the other sessions were not read. Step 5 reads them, and then "not seen" gets its real meaning.
- Several features were built on 23 December. Nobody could use them yet.
- The time of a package is shared among its features by the lines of their tests. It is a guess, not a measurement.
- For the flow tool the time of each feature's tests is not known. All its tests take 5 minutes.

## The flow tool (`features-flow.yaml`)

21 features in 49,456 lines. It holds no foreign library.

| Level | Features | Lines | Share |
|---|---|---|---|
| 2: a few would miss it | 6 | 2,215 | 4 % |
| 3: some would | 5 | 9,102 | 18 % |
| 4: most would | 1 | 583 | 1 % |
| 5: the core | 9 | 37,556 | 76 % |

- The runs on API credits are the one big piece outside the core: 6,427 lines. They ran 20 times, with 7 sweeps.
- `src/page/cockpit.js` alone has 3,070 lines. It counts here by its parts.
- The tests of the page in a browser have 6,747 lines.

## Commands and rules (`reach.go.txt`, `entries.py`, `entries.yaml`)

A graph of the calls gives two numbers for each: the lines that it uses, and the lines that nothing else uses.

- **45 commands** have 14,447 lines of their own, of about 70,000 lines outside the I/O modules. The biggest are `retro` with 3,816,
  `release` with 1,404, `push` with 1,322, `test` with 1,306, `next` with 1,254 and `form` with 1,049.
- **19 rules of `se check`** have 723 lines of their own. The biggest has 176.
- **34 rules of the guard** are entries in manifests, 220 lines together. The program behind them is shared: `guard/check` has 1,373
  lines of its own.
- **No sign of use:** 16 commands. Five are of the call listener, three make or change documents for the agent, and the others are
  `retro answer`, `pre-push`, `services`, `note list`, `showcase`, `mode`, `trust` and `cfg renew`. A Git hook can run `pre-push`.

**What it means:** a command or a rule that goes takes few lines along. The lines are in what they share.

The graph follows no call through the hub, so each request of the hub is counted for itself. Where one service answers several
commands, such as `doc`, there is no number.

## Pure functions (`reach.go.txt`)

The owner wants every function outside the I/O modules to be pure. Counted without tests and kits:

| Outside the I/O modules | Functions | Lines |
|---|---|---|
| Pure | 3,072 | 42,919 |
| Not pure, for it calls one that is not | 611 | 10,421 |
| Not pure by itself | 652 | 17,479 |

- So 29 % of the functions and 39 % of the lines are not pure. The I/O modules themselves have 8,950 lines.
- **Why:** 241 functions use the files, 136 Git, 138 the hub, 63 the clock; some use several. About 16 go around a door to Go's own
  library.
- **Where most of it is:** `testsel` 2,216 lines, `learn` 1,619, `checks` 1,524, `state` 1,392, `land` 1,374, `hub` 1,235.
- "Not pure by itself" means that it calls a door, asks Go for the clock, chance or the system, or writes a variable of its package.
  A function that only hands a door on is in the middle row.
