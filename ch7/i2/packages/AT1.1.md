---
id: AT1.1
title: Case runner
group: AT1
kind: port
serves: [F57.b]
in: [MSG1.2, SB1]
where: [se/tests/runner/]
---
# AT1.1 Case runner

## What the package does

It ports the case runner of iteration 1 (`se/tests/runner_test.go`) into a library, `se/tests/runner`. A case is a
setup, a run and a want (`se/tests/README.md`). The library reads the cases, judges each run against its want, and
keeps the counts. It has two guard modes. `SE_RED=1` requires that every case fails, and only for its red reason:
"not implemented" or "no responder" (DEC-U36). `SE_WRONG=1` checks each passing case twice more against a wrong
answer: a want that still holds is the finding "want cannot fail". AT1.2 and AT1.4 add their cases to this runner;
AT1.3 runs it red.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | Move the code that does not depend on a world into `se/tests/runner`: the case types, the state, the want check, the can-fail check, the red reasons, the tiers, the loader and the tally. The iteration 1 suite in `se/tests` uses it through type aliases. | Port, do not reinvent. One copy of the want check. The 220 iteration 1 cases prove the port: the same counts before and after. | A second runner beside the old one: two want checks that drift apart. |
| A2 | The verdict of a case is a pure function, `Judge(mode, case, before, after, result)`. `Run` maps a verdict onto `testing.T`. | The runner's own tests must see the runner fail a case without failing themselves (as the kit's `T`, MSG1.2 B7). | Tests that run `go test` as a child process: slow, and they read the disk. |
| A3 | Two red reasons. "not implemented": exit 3 with `se: not implemented`, `api.ErrNotImplemented`, or a refusal whose cause starts with `not built yet`. "no responder": a refusal or output with `no responder answers` (the hub's text). Any other failure in red mode is "red for the wrong reason". | DEC-U36 and `ch6/i2/red68.py` name both reasons for the red run. | Only iteration 1's exit 3: every hub case would be red for the wrong reason. |
| A4 | The runner reads no wall clock. The world gives the run's elapsed time; the memory world gives none. | Brief rule: no wall-clock time in a normal test. Only the overhaul tier (real mode) measures time. | `time.Now` in the loop, as in iteration 1. |
| A5 | A new setup step `{"sandbox": {}}`: the case folder is a clone of the SB1 sandbox at its seed, on `main`, with `origin` at the sandbox URL. In memory it is `sandbox.Reset` on the git fake. | The integration tests run against the sandbox (`integration.yaml`, header); AT1.2 needs the step. SB1 is an input of the card. | A copy of the seed in the runner: two seeds. |
| A6 | The case loader takes a small reader (`List`, `Read`); `files.Real` fits it. | The files door stays the only way to the disk; the runner's tests read from a map. | `os.ReadFile` in the runner. |
| A7 | The contract kit (MSG1.2) is not called yet. A contract test case is AT1.4's; it gives the want that checks a sent message. | Build a port only when the package calls it. | A `sends` want now, with no case that uses it. |

## Ports and message types

No port of its own. In tests the runner calls `sio.HubPort` (`Call`) of a static hub with no responder, to see the
real "no responder" refusal. The `sandbox` step uses `sio.VersionControl` and `sio.Files` through `sandbox.Reset`.

## Tests

In `se/tests/runner/runner_test.go` (pure, no disk, no clock):

- T1 `TestRedRightReason`: in red mode a failing case that answers "not implemented" (exit 3, `api.ErrNotImplemented`,
  a "not built yet" refusal) or "no responder" (the hub's own refusal) is red for the right reason.
- T2 `TestRedWrongReason`: in red mode a case that fails with another error is red for the wrong reason.
- T3 `TestRedEarlyPass` (the card): in red mode a case that passes is an error: it checks nothing the stand-in lacks.
- T4 `TestWrongFindsAWantThatCannotFail` (the card): in can-fail mode a passing case whose want holds when SE does
  nothing, or holds with the wrong exit, is the finding; a case with a positive want is not.
- T5 `TestWrongSkipsASilentWant`: a want that asks for nothing to change skips "SE did nothing".
- T6 `TestNormalMode`: pass, fail, and "not built yet" (a skip, counted).
- T7 `TestEveryWantKeyCanFail`: each want key fails on a wrong answer and holds on a right one.
- T8 `TestLoad`: a status other than ready or judged is an error; `SE_CASES` and `SE_WAVE` filter.
- T9 `TestModeFromEnv` and `TestTiers`: the variables give the mode; each tier runs alone.
- T10 `TestTallyNamesEverySkip`: the report lists each kind of skip by name.

In `se/tests` (the iteration 1 suite on the ported library):

- T11 `TestSandboxStep`: the `sandbox` step gives the seed on `main` and `origin` at the sandbox.
- T12 the 220 iteration 1 cases: the same counts in normal, red and can-fail mode as before the port.

## Red

The runner's tests ran first against stubs: `Judge` gave a pass to every case, `Check` and `CannotFail` gave
nothing, `RedReason` gave "", `Load`, `ModeFrom`, `Skip` and the tally were empty. Each test failed for its own
reason:

- T1 `TestRedRightReason`: `exit 3: pass ([]); want red for the right reason`, the same for the api error, the
  "not built yet" refusal and the two "no responder" answers; `the hub's refusal: reason ""; want "no responder"`.
  The hub's real refusal reads `refused: no responder answers log/append. Expected: log answers log/append while
  se runs.`
- T2 `TestRedWrongReason`: `a crash: pass; want red for the wrong reason`, and one line per other wrong reason.
- T3 `TestRedEarlyPass`: `a case that passes in red mode: pass; want early pass`; `an early pass does not fail the run`.
- T4 `TestWrongFindsAWantThatCannotFail`: `only a negation: cannot fail []; want ["holds when SE does nothing"]`;
  `the tally of a want that cannot fail: failed false, report []`.
- T5 `TestWrongSkipsASilentWant`: `silent: pass, cannot fail [], not checked 0; want a pass, no finding, 1 not checked`.
- T6 `TestNormalMode`: `{Exit:0 Stdout:nope ...}: pass; want fail`; `{Exit:3 ... se: not implemented: x ...}: pass;
  want not built yet`; `a case with no want: pass; want a fail`.
- T7 `TestEveryWantKeyCanFail`: `<key>: holds on a wrong answer` for each of the 22 want keys; `an unknown want
  key holds`.
- T8 `TestLoad`: `all: ""; want the ready and judged cases in order`; `errors []; want one for the status of UC1.f1`.
- T9 `TestModeFromEnv`: `all set: {Red:false Wrong:false ...}`; `TestSkip`: `skipped under ""; want "todo"`, and
  one line per list.
- T10 `TestTallyNamesEverySkip`: `the report lacks "todo (not written yet): 1 [C.todo]"`, and one line per list.
- T11 `TestSandboxStep`: `sandbox: unknown setup step "sandbox"`. The first build then failed with `se.toml is
  owned by E2 Session and state`, as SB1 S11 found (see Output).

Mutation check after green, one change at a time in `judge.go`: with the "no responder" branch off, T1 and T6
fail; with the "SE did nothing" check off, T4 fails; with the early pass off, T3 fails; with the wrong exit equal
to the right exit, T4 fails.

## Design output

**Built.**

- `se/tests/runner/`: `case.go` (`Case`, `Run`, the tiers), `state.go` (`Result`, `State`, `Ref`, `Changed`,
  `Allowed`), `check.go` (`Check`, `DefaultExit`, `Strs`: the want check of iteration 1), `judge.go` (`Mode`,
  `ModeFrom`, `RedReason`, `CannotFail`, `Silent`, `Judge`, `Skip`), `tally.go` (`Tally`, `Report`), `load.go`
  (`Load`). Tests: `runner_test.go` (T1 to T10).
- `se/tests/runner_test.go`: the suite now uses the library through type aliases. Its loop maps each verdict onto
  `testing.T`. Only real mode reads the clock, for the want `within`.
- `se/tests/memory_test.go`, `real_test.go`: the field names of the library; the `sandbox` setup step (A5); T11
  `TestSandboxStep` and `TestRealSandboxStep` (`SE_REAL=1`).
- `se/tests/README.md`: the library, the two red reasons and the `sandbox` step.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, before and after the merge of the night branch.
`SE_REAL=1 go test ./tests/ ./tests/sandbox/ ./tests/runner/` passes.

**The port changes no count (T12).** The 220 iteration 1 cases give the same numbers before and after:

| Mode | Before and after |
|---|---|
| normal | 153 pass, 0 fail, 3 not built yet; 40 todo, 20 release tier, 4 overhaul tier |
| `SE_WRONG=1` | 0 wants that cannot fail; 5 wrong answers not checked |
| `SE_RED=1` | 3 red for the right reason, 0 for the wrong reason, 153 early passes |

**Differences from the design input.** The `sandbox` step in memory writes the seed through a small adapter
(`seeder`) that writes as the case's author, as the `file` step does. The memory world's files fake has SE's owner
table, which refused the seed's `se.toml` (SB1 S11). The red reason "no responder" also matches the text in the
output of a command (exit not 0, no error), for a command line that prints the hub's refusal.

**What the can-fail mode can judge now, and what only after AT1.4.**

- Now: the runner cases only. These are the 220 iteration 1 tables in `se/tests/cases/`; 153 run and pass, and
  none has a want that cannot fail. Some of them run through the night's command line (RG1.x) and the programs
  door (PR1), so they judge that behaviour from the outside.
- Not now: none of the night's own Go tests is a runner case. The can-fail mode cannot judge them.
- After AT1.4: the generated contract tests, once they are runner cases. That covers the ports with tests that
  cannot fail (SH1.1, ST1.1, PC1, EX1.1) and the hub tests of CL1 and CK1.1: with no responder, "SE did nothing"
  must fail each want.
- Never by this mode: the wall-clock asserts of AB1.2, IT1.1, IT1.2 and IT1.4. They are a time matter, for the
  time guard of DEC-U38, not a want matter. Plain package tests stay with red first and the mutation check.

**Findings for later packages.**

- **AT1.3 (the red run).** `SE_RED=1` over the iteration 1 tables gives 153 early passes: those cases pass on code
  ported from iteration 1. The red run must take only the cases of AT1.2 and AT1.4 (for example by `SE_CASES`, or
  a field that marks the iteration 2 cases), or every early pass fails it.
- **AT1.2.** Use the `sandbox` step for the integration tests that name the sandbox. `ch7/lint.py` does not check
  setup steps, so a wrong step name shows only when the case runs.
- **AT1.4.** A contract test case is `kind: api`. The world's `run` for `api` calls `internal/api`, not the hub;
  a contract test needs a run that calls a hub request (a fake hub with scripted answers, MSG1.2 B9). Add it to
  the memory world, and a want that checks a sent message with the kit's `Sends`.
- **The red reasons are text matches** on the hub's cause (`no responder answers `) and the command line's
  (`not built yet`). T1 checks the hub's real refusal, so a change of the hub's text fails T1, not silently.

## Open

None. DEC-U36 answers the red reasons and the two modes.
