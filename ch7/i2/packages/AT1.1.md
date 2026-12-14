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
