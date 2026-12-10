**Gate 7 (Tests): answers to the first-pass review** (9 Dec 2026)

Review: `gate7-first-pass.md` (an outside reviewer, after the fact: chapter 8 started on the author's pass only). Proposed verdict: fail, 7 blocking findings.

## Verdict (the person, 9 Dec)
**Fail.** Rework chapter 7 and its method, run the gate again with a new outside review, then run again what depends on it (chapter 8) up to green tests and gate 8. The person's words: "stuff like this should have been found during the test design", and every test "has to look back and tell us that it actually serves its purpose".

## The person's rules for the rework (9 Dec)
- R1 Test-driven: no requirement that needs a test reaches the gate without a ready case.
- R2 No human test: everything runs without a person. OS-specific test depth is in one place, the OS door ([CR-12](../changes/CR-12.md)); Windows is accepted test debt, not a blocker.
- R3 Judged tests (a model judges the result against a rubric) are used only where no mechanical test can substitute. They run in the release suite (push to release), never at gates and never during work. The benchmark (Q1) runs at each overhaul. (CR-11 K11.)
- R4 The stories are closed as acceptance tests (the outer loop of double-loop TDD); red, green, refactor is the inner loop.
- R5 Lenient by default (CR-11 K6).
- Each case looks back: it names the requirement or story row it serves, and checks what the words say.

## Answers
| # | Answer |
|---|---|
| 1 | Method 7.1: the matrix counts ready cases only; every other case is a named gap, and a gap fails the gate. Cases written for the open requirements. |
| 2 | Method 7.2: cases come from three sources, each traced: the requirement's verification sentence, each story row, and each claim of a contract line (not only the first). A claim check (tool) maps each clause to a case. |
| 3 | Runner: exit code checked by default; want keys for refs, branches, tags, the remote and a tree snapshot ("nothing else changed"). |
| 4 | Story rows as acceptance cases (R4); a case that contradicts a story is a defect of the design, routed back. |
| 5 | Method 7.2: an underspecified case is a gap in chapter 6; it goes to a change request before the gate, never stays in chapter 7. |
| 6 | R2: demonstrations run headless (real git, a scratch home, `claude -p` for the real harness); OS-specific depth only on the OS door (CR-12). |
| 7 | R3: a judged runner (headless agent, fixture, rubric, pass rule), run only in the release suite; each judged test gets setup, run, rubric and the reason no mechanical test can substitute. |
| 8 | "Red on revert" for cases written after their code: break the feature once and see the case fail; recorded. |
| 9 | Formats the runner fixes go into contracts (C39 caller, C43 streams and exit codes) or out of the cases. |
| 10 to 15 | Fixed in the rework: remedy checked on every refusal; more than one breach and the real process model; `waves.py` checks only what it can; wave 0 A14 and A12 rerun; form. |

Second review: yes (closing needs new cases and a new runner).

## The person's verdict (10 Dec)
Gate 7 is confirmed as passed, because gate 8 is already done, under an obligation: the 46 cases that were red for the wrong reason are fixed now (session "SE ch7: fix the wrong-reason cases"). The person: the provisional pass with non-blocking conditions should not have happened. From now on, gate conditions block by default (HANDOVER, standing rules).

The obligation is met (10 Dec): `ch7/red-fix.md`. Of 57 wrong-reason cases, 1 was a case defect and is fixed (C6.v, CR-13 #840), 55 are proven sound on the built code, 1 is gone (F10.vf). The early passes (37 in memory, 40 real) stay as they are: the person called them fair, because round 1 had already built that behaviour.
