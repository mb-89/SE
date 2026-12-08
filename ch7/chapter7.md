# Chapter 7 Tests: outputs and gate preparation (8 Dec 2026)

Method: [method7.md](method7.md) (the board is the source). CR-3 and CR-4 ran through this chapter: [CR-3](../changes/CR-3.md), [CR-4](../changes/CR-4.md).

## Outputs
- 7.1 Verification plan: [matrix.md](matrix.md) from `ch7/matrix.py --tests ch7/tests.json`. 67 requirements: 14 at element level, 36 at contract level, 17 at system level; 54 need a test.
- 7.2 Tests and stand-ins: 277 cases in `se/tests/cases/` (63 files): 141 ready, 109 manual, 27 eval. Schema and modes: [se/tests/README.md](../se/tests/README.md). The stand-in `se` answers "not implemented" (exit 3). The fakes of E10 (files, git, programs, harness, clock), each with one contract suite that also runs against the real module (`SE_REAL=1`), all pass. Findings of the run: [7.2-findings.md](7.2-findings.md).
- 7.3 Waves: [waves.md](waves.md) from `ch7/waves.py`. Ready cases per wave: 29, 28, 37, 38, 9; manual and eval cases are in wave 5 and run at the gate. Wave 0: [wave0.md](wave0.md).
- 7.4 Red for the right reason: `cd se && SE_RED=1 go test ./tests/` and `SE_MODE=real SE_RED=1 go test ./tests/`: 141 of 141 red for the right reason in each mode, 0 wrong reason, 0 early pass. In memory: 0.01 s; real mode: 28 s.

## 7.5 Gate preparation (the author's pass)
Passes when, each with its evidence:
- Every step has its inputs and its outputs: above. Ok.
- Each requirement has a method and a level; each one verified by test has a test: `matrix.py`, 1 finding (C9 names two methods: the suites are tested, the block lists inspected). Ok.
- Each contract has a test per usage example and per error; each element has a stand-in: `scaffold.py` makes one case per line, 0 drafts left; the stand-in is `app.Run`. Ok, with the manual cases below.
- Each behaviour in a design has a test: same tool, element level. Ok.
- Every test is in one wave; no test needs a later wave; wave 1 crosses every element: `waves.py`, 0 findings. Ok.
- Every test is red for the right reason: 7.4 above. Ok.
- Wave 0 has run: the Claude halves and the IF2 source chain hold; the Copilot halves (A13, A8, A14, A12, A7, DEP4) wait for the person's machine. Open.
- No gaps, requirement to test: `matrix.py` joins the requirements to the cases (no requirement without a test); `tools/trace.py` still stops at the options (chapter 4). Ok by the matrix.

Open points for the reviewer:
1. 109 manual cases. Most check a real install, a real harness or a person's judgment; 28 are I/O contract lines that only the module's own suite can check (each note names its suite case). Underspecified, so manual for now: E8.b4 (no rule yields a finding that only the merged tree has); E6.b7 (the prose rules are not fixed yet; warnings for now, CR-4); C42.u2 (the runner cannot compare a list result). The others the case writer named (E10.b4, E10.b8, E6.b13, E2.b13, E9.b2) got their missing file in C41 during this pass (`.se/io-suites.toml`, `modules.toml`, `docs/handover.md`, the retro trigger); their cases are still manual.
2. The Copilot dialect is not built or tested: no Copilot events are recorded (wave 0 open points).
3. Code gaps that the build fills (they are E10 items, not test changes): the git module has no worktree removal, branch deletion or merge; the harness module has no settings write.
4. C29.u7 checks only that a refusal is logged: a guard refusal has no rule id yet.
5. In normal mode the runner skips a case that answers "not implemented"; `ch8/build.py` counts a skip as not passing. `SE_RED=1` is the strict check.

Gate 7 tag: the commit that holds this file is the gate 7 state; chapter 8 compares tests, contracts and designs against it.
