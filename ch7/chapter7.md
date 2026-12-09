# Chapter 7 Tests: outputs and gate preparation (second pass, 9 Dec 2026)

Method: [method7.md](method7.md), reworked after the first gate 7 review ([gate7-first-pass.md](../gate-reviews/gate7-first-pass.md), the person's rules in [gate7-answers.md](../gate-reviews/gate7-answers.md)). Changes that ran through this chapter: [CR-11](../changes/CR-11.md), [CR-12](../changes/CR-12.md), [CR-13](../changes/CR-13.md) (the gaps the case writers and the look-back found), [CR-14](../changes/CR-14.md) (lean cases).

## Outputs
- 7.1 Verification plan: [matrix.md](matrix.md) from `python3 ch7/matrix.py --tests ch7/tests.json`. 68 requirements; 55 need a test, each has a ready or judged case; 2 findings (C9 and F7 name two methods; 7.1 step 2 says which part each checks).
- 7.2 Tests and stand-ins: 197 cases in `se/tests/cases/` (27 files): 189 ready, 8 judged; no person, no `manual` status. Each case serves a story row, a use case path or a requirement's verification sentence (CR-14). Contract lines and design behaviours are checked by Go tests next to the code, written test-first in chapter 8; the I/O modules keep their fake-against-real suites (`SE_REAL=1 go test ./internal/io/...`). Claim check: `python3 ch7/claims.py`, 130 units, 0 gaps ([claims.md](claims.md)). Form check: `python3 ch7/lint.py`, 0 errors. "Want can fail": `SE_WRONG=1 go test ./tests/`, 0 cases whose wants cannot fail. Runner and want keys: [se/tests/README.md](../se/tests/README.md).
- Look-back (7.2 step 7): three readers who did not write the cases, [lookback-1.md](lookback-1.md) (stories, use cases, verification), [lookback-2.md](lookback-2.md) (C01 to C22, E1 to E10), [lookback-3.md](lookback-3.md) (C23 to C44, I/O suites). 113 findings, 29 blocking. Findings on cases that CR-14 deleted are closed by it; the others were fixed (commits `450a6d7`, `0c94457`, `c65a5fc`) or are stated open below.
- 7.3 Waves: [waves.md](waves.md) from `python3 ch7/waves.py`: wave 1 (walking skeleton) 30, wave 2 (stories and use cases) 64, wave 3 (requirements, judged) 103; wave 1 crosses every element; 0 findings. Wave 0: [wave0.md](wave0.md), the Claude halves held (A7 to A9, A12 to A15).
- 7.4 Red run against the code that exists from the first round:

| Mode | Right reason (not built) | Wrong reason | Early pass | Skipped |
|---|---|---|---|---|
| memory (`SE_RED=1 go test ./tests/`) | 72 | 46 | 37 | 42: real-only, agent runs, judged |
| real (`SE_MODE=real SE_RED=1 ...`) | 62 | 49 | 40 | 46: faked OS or release source, release suite |

  This is a rebuild, not a first build: "wrong reason" means the code of round 1 answers against words that changed since (`se land` instead of `se push dev`, the `CLAUDE_ENV_FILE` route instead of the shell door, a retro that warns "does not do these parts yet", the old start text). "Early pass" means round 1 already built the behaviour. Both are chapter 8's input, not test defects: each wrong-reason case was read against its words in the look-back.

## 7.5 Gate preparation (the author's pass)
- Every step has its inputs and its outputs: above. Ok.
- Each requirement verified by test has a ready or judged case: `matrix.py`, 55 of 55. Ok.
- Each story row has an acceptance case; each use case path and each clause of a verification sentence maps to a case: `claims.py`, 0 gaps. Ok.
- Each case checks its exit code, its places and its remedy: `lint.py` 0 errors; every step before the last must exit 0 or the exit it states (runner). Ok.
- No case needs a person; only the OS door's cases depend on the operating system (faked in memory, CR-12). Ok.
- Each judged test has a fixture, a run, a rubric and a pass rule, says why no mechanical test can substitute, and runs in the release suite: 8 judged, `lint.py`. Ok.
- No case is underspecified: the gaps are in CR-13 (parts 1 to 6A). Ok.
- The look-back finds no case that checks less than its words: done, fixed, open points below. Ok with the open points.
- Every case is in one wave; wave 1 crosses every element: `waves.py`, 0 findings. Ok.
- Every case is red for the right reason: no, 46 and 49 wrong reason, 37 and 40 early pass, explained in 7.4. Accepted for a rebuild.
- Wave 0 has run: the Claude halves hold; Copilot is paused until January (CR-11 K6). Ok.
- An outside review proposes a pass: [gate7-second-pass.md](../gate-reviews/gate7-second-pass.md).

## Open points
1. Left from the look-back: lookback-1 #27 (the release source per OS is not fixed), #33 (which gates a change "crosses" is not defined), lookback-2 M7 (the two-upgrade fixture: versions not fixed), M15 (C03 does not say how the next-step proposal offers a due retro), F32.vb criterion 8 stays judged (where findings go is not fixed for the prose run). None lets a wrong build pass a story.
2. CR-13 #602 (the retro removes a branch only when all its commits are on the dev branch) and the other rows marked "the person" were taken as proposed, provisionally, for the person to review.
3. CR-14 deleted 423 contract and design cases (readable at `0b9bbe4`). Their error paths and remedy texts come back as Go tests when chapter 8 builds each package.
4. The architecture is not a hub yet (CR-15): the next iteration.
5. Gate 7 second pass ([gate7-second-pass.md](../gate-reviews/gate7-second-pass.md)): pass with conditions. Done here: the hand push of the release branch has cases again (F28.vd, F28.ve, item i1-push); `method_parts` for C9 and F7, and the check and time for each inspection and analysis requirement (`plan71.json` "inspections", mostly chapter 9); `scaffold.py` and `board7.py md` retired; the runner README follows CR-14; the empty files E1, E3, E5 removed; the package tests green again (`a5e6648`). For chapter 8: `SE_WRONG=1` over every case at each item's landing and at gate 8, when the cases pass (it mutates only passing cases); F19.v and the agent runs of wave 1 belong to the release suite (item i9-suite), where F19.v times only the answer.

Gate 7 tag: the commit that holds this file is the gate 7 state; chapter 8 compares cases, contracts and designs against it.

**Gate 7 verdict:** the outside review proposes a pass with conditions (0 blocking). The person is away tonight; the integrator takes the pass provisionally at `df30e86` so that chapter 8 can run, with the conditions above. The person confirms or reopens it.
