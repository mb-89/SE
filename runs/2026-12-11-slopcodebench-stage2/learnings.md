# Learnings: SlopCodeBench stage 2 (11 Dec 2026)

Written by the bench manager. By decision D4, learnings use the **6 dev problems only** (28 checkpoints, 3 runs per arm). Held-out numbers are in `report.md` and are not read here. SE at `e82b02f`, `claude-opus-5-5`.

## 1. SE's process ran in every checkpoint

- All se checkpoints walked SE's steps. From checkpoint 2 on, SessionStart already said "green ... the work is done", and the agent walked the steps again: 156 of 156 times (`findings.md`). SE does not see that a new checkpoint's spec changes its input.
- SE's steps took 329 of 1215 se minutes (all problems). The rest of the se time is close to bare's 955 minutes.
- The stub person was asked 2 real questions in 192 se checkpoints, and 0 in bare.

## 2. Correctness: the same

| Dev, 28 checkpoints × 3 runs | bare | se |
|---|---|---|
| Tests passed (of 8046) | 6888 | 6939 |
| Tests passed per run | 2337, 2253, 2298 | 2308, 2302, 2329 |
| Strict solved | 8 | 6 |
| New regressions | 3 | 3 |
| USD | 45.73 | 87.63 |

- The arm gap (51 tests, 0.6%) is smaller than the spread between bare's own runs (84 tests). Strict solved, 8 against 6, is within the spread. New regressions are equal.
- Per problem, se is ahead on `database_migration` and `file_backup` and behind on `pwd_manager` and `execution_server`, each by less than the run spread of the same problem.

## 3. Code quality on program files: a small edge for se, mostly not significant

SlopCodeBench's own scores counted the agent's test files, which only se wrote. Program files only (`analysis/quality-program-only.md`, scb-check 0.1.3), dev, medians bare / se:

| Dev, 84 checkpoint pairs | bare | se | se lower in | median difference |
|---|---|---|---|---|
| Erosion, program files | 0.758 | 0.705 | 46 of 84 pairs | -0.019 |
| Verbosity, program files | 0.426 | 0.387 | 53 of 84 pairs | -0.020 |
| Program LOC, total | 58,351 | 50,222 | | |

- About two thirds of the gap in SlopCodeBench's own scores came from test files (all problems: erosion difference -0.068 becomes -0.025, verbosity -0.075 becomes -0.022).
- Erosion: 46 of 84 is close to a coin flip. No claim.
- Verbosity: 53 of 84 leans to se, but the pairs are chained checkpoints of 6 problems, not 84 independent cases, and two problems go the other way (`eve_route_planner` 0.123 / 0.364, `etl_pipeline` 0.547 / 0.564). Weak.
- se wrote 14% less program code (50,222 against 58,351 LOC) and, beside it, 12,648 LOC of tests. Those tests are cost, not quality.

## 4. A real behaviour change: se writes tests

- se wrote its own test files in every dev problem; bare wrote none. SE's steps lead the agent to test, and nothing else in this run does.
- It did not change correctness on dev: same tests passed, same new regressions. The agent's tests check what the agent understood, not the hidden behaviour.

## 5. Cost: 1.9 times bare on dev

- Dev: $87.63 against $45.73 (1.9×). Every dev problem cost more in se, from 1.5× (`database_migration`) to 2.7× (`file_backup`).
- Minutes on dev: se more on every problem (for example `etl_pipeline` 47 against 19).
- Equal correctness at 1.9× the cost: on this benchmark, SE's process is a net cost.

## 6. SE friction (all se runs; friction is not a result, so both halves are used)

1. Steps walked again from checkpoint 2 on although SE says the work is done: 156 of 156 checkpoints. SE has no way to take a new requirement into its steps.
2. Ownership refusals: 233.
3. `se trace` refusals: 176.

## Change-request candidates for SE, ranked by impact

1. **A new requirement must enter SE's steps.** At each checkpoint, the new spec is a change; SE says "green, the work is done" and the agent walks every step again anyway. SE needs a change entry (`se change add`) that marks the affected steps out of date, so that only those are redone. This is the largest cost driver here (156 of 156).
2. **The process must change the product.** se writes tests, but its tests come from its own reading. Kickoff and 6.1 should take the spec's examples and expected outputs as the tests, so that the tests check the hidden behaviour, not the agent's guess.
3. **Ownership and trace friction** (233 and 176 refusals): as in the ICAE-Bench learnings.

## Benchmark learnings

- Score code quality on program files only, or count test files apart. Otherwise the arm that writes tests looks better.
- Background tasks in headless `claude -p` need an adapter that waits for them (adapter 2). Adapter 1 killed them.
- Process groups per job, orphan cleanup after each job, and a token refresh plan for runs longer than the session token's life.
