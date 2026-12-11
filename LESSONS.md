# Lessons from the benchmarks (register)

One line of claim, then the evidence and how sure we are. Cite a lesson by its id (L1, L2, ...). Add new lessons at the end; when a later run contradicts one, mark it "contradicted by <run>" and do not delete it. All runs are under `runs/`; numbers are from their ledgers.

## SE's effect

**L1. SE's process, as installed at `e82b02f`, does not change correctness.**
ICAE-Bench dev, hidden pass macro, bare / se: 68 / 70% (12 tasks × 3 runs). SlopCodeBench dev, tests passed: 6888 / 6939 of 8046 (6 problems × 3 runs); new regressions 3 / 3. Run spread is larger than both gaps. Sure: two benchmarks, 3 runs each. Limit: see L5 and L6.
Runs: `2026-12-10-icae-stage2`, `2026-12-11-slopcodebench-stage2`.

**L2. SE costs more, but does not explode: 1.2× to 1.9× bare.** Judge it by cost against quality, not cost alone (L16).
ICAE-Bench: +24% total ($160 against $129). SlopCodeBench dev: 1.9× ($88 against $46), 1.5× to 2.7× per problem. The earlier 10× to 20× factors did not appear, because only four short design steps ran and no person was asked (L5). Expect more cost when the full process runs.
Runs: as L1; the diagnostic was 3.4× at n = 1 (`2026-12-10-slopcodebench-diag-se-process`).

**L3. What decides a run is getting exact examples from the person, and both arms do it.**
ICAE-Bench dev: runs that asked the person for the full test cases scored about 71%; the 5 bare runs that did not scored 47%. Both complete failures (0 of N) were bare agents that guessed the input format. Asked: bare 31 of 36, se 33 of 36. Same pattern in the pilot on realcode@284.
Runs: `2026-12-10-icae-stage2/learnings.md` section 3; `2026-12-10-icae-pilot/learnings.md` section 3.

**L4. An open point decided alone can go wrong; asking is better.**
SlopCodeBench pilot, `file_backup` checkpoint 1: the se agent saw that the spec left "one run per window or per trigger" open, decided it alone, and lost 7 tests. In the diagnostic, the kickoff wrote the same point as assumption A1 and got it right. bare got it right without a process. Sure: n = 1 each; it shows the risk, not a rate.
Runs: `2026-12-10-slopcodebench-pilot/analysis/misses.md`; diagnostic `learnings.md` section 2.

## Why SE did not help

**L5. The installed process model is only four design steps.**
`se/internal/state/model.toml` at `e82b02f`: kickoff, 6.1 Interfaces, 6.2 Designs, 6.3 Design summary, then "the work is done". Each uses the step before it. No step after 6.3 checks the code against them. Stories, requirements, trace gates and verification are in SE's own repository process, not in what `se new` installs. So the benchmarks tested four design steps, not SE's whole method.

**L6. The benchmarks give SE little to add.**
SlopCodeBench gives a full spec per checkpoint, and its stub person has no facts. In ICAE-Bench both arms use all 16 questions anyway. Work is small: ICAE runs take 3 to 11 minutes. The claim "SE wins on big, long-lived work with a person who holds facts" is not tested. Loop Tuner is designed for it (`designs/loop-tuner.md`).

**L7. A new change does not enter SE's steps.**
SlopCodeBench stage 2: from checkpoint 2 on, SessionStart said "green ... the work is done", and the agent walked all steps again, 156 of 156 times. This is the largest single SE cost on that benchmark: SE's steps took 329 of 1215 se minutes.

**L8. Kickoff asked the person nothing.**
Every se run in stage 2 wrote its goals from the prompt alone. SlopCodeBench se: 2 real questions in 192 checkpoints. The person's direction: a step's review, not kickoff alone, asks the person where it finds a gap.

## Measurement

**L9. Count the agent's own tests as cost, not as code quality.**
Only the se arm wrote test files (all 6 SlopCodeBench dev problems; bare none). scb-check scores every `.py` file, so se's erosion and verbosity look better. On program files only (stage 2 dev), the gap shrinks to a weak edge: erosion 0.758 / 0.705 with se lower in 46 of 84 pairs (no claim), verbosity 0.426 / 0.387 with se lower in 53 of 84 (weak). About two thirds of SlopCodeBench's own quality gap came from test files. Runs: `2026-12-11-slopcodebench-stage2/analysis/quality-program-only.md`.

**L10. Run noise is large; 3 runs per cell is the minimum.**
One ICAE task swung from 35 to 784 of 813 cases between two runs of the same arm. Single runs collapsed to 0 in both arms. Report macro rates beside micro, and outliers apart.

**L11. SE's step log cannot split effort in a one-turn headless session.**
`.se/step.log` has one line per turn. Per-step minutes and tokens come from the transcript.

## Harness

**L12. Isolate every lane: run id, /tmp, ports, HOME, process group, and the file system.**
ICAE pilot: one shared run id let the harness's clean-up remove other lanes' containers (14 of 18 runs, $26). SlopCodeBench: agents ran `find /` and could read SE's own repository, Docker's storage and the session's logs, until a mount namespace hid them (two fixes during stage 2). A shared process group killed two jobs at once.

**L13. Headless agents start background tasks; the adapter must wait for them.**
SlopCodeBench stage 2, adapter 1: killing claude after each turn also killed its background tests, and the agent looped. Adapter 2 waits for open tasks; claude -p then continues by itself in one turn.

**L14. Budget long runs against the weekly limit, not only in dollars.**
Stage 2 took about $976 at list price, which is about 45 to 50 points of the person's weekly limit. Plan stages so that one fits next to normal work: dev half only, fewer runs where noise allows, small spikes first.

**L15. scb-check 0.1.3 fails on U+2028 and U+2029 in string literals.**
It splits files with `str.splitlines()` before tokenizing. SlopCodeBench stage 2 has no stored erosion or verbosity for 18 bare checkpoints for that reason; the headline medians leave them out. The program-only analysis escapes these characters and flags each row.

## Rules for later benchmarks (gate 1, iteration 2, 11 Dec 2026)

**L16. Measure cost against quality over a build and a few changes, and read the result as a zone.**
Quality = errors left plus correction rounds; a correction round is one time the person sends delivered work back. The person's answers to questions are their effort, counted apart. Three zones, not pass marks: clear failure (far more cost, no clear gain in quality); clear win (same quality at clearly lower cost, or much better quality at a cost in proportion); the middle (not clear). SE is expected to start in the middle; iterations move it toward the win. 25% cheaper, half the errors for about 5×, and about 20× are rough markers of scale only, because quality is hard to measure. Source: `gate-reviews/i2-gate1/answers.md` on `concept-research` (31510702).

**L17. Always run the cheap steelman arm.**
A plain agent plus one line, "ask the person for exact examples", tests whether L3's one behaviour gives SE's gain at almost no cost. If it matches SE, SE's process adds nothing beyond that line. Source: gate 1 steelman.

**L18. Check prior art before building a benchmark.**
ColBench (March 2025) and MINT (September 2023) both hide facts behind a simulated person, but neither chains changes on the agent's own code. Loop Tuner is built; their simulator pattern, per-round reporting and human check are reused, and ColBench's backend set is a cheap test bed for the steelman arm. Details: `designs/loop-tuner.md` section 7.
