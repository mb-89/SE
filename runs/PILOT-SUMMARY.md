# Pilot summary: bare against SE as it is (10 Dec 2026)

Stage 1 of `ch8/benchmark-proposal.md` (branch `concept-research`). SE commit `7784d2c2a24bb14e7546f91351e6f79bf581726e` (end of iteration 1). Tested model `claude-opus-5-5` in all arms, Claude Code 2.1.341. One run per task and arm. Details per run: `index.md`; causes and examples: `learnings.md` in each pilot folder.

Adapter code stays on the pilot branches: `bench/scb-pilot` (`se/bench/scb`) and `bench/icae-pilot` (`se/bench/icae`).

## Headline numbers

SlopCodeBench, 4 problems, 18 checkpoints ([folder](2026-12-10-slopcodebench-pilot/)):

| Arm | Strict solved | Core solved | Tests passed | Regression failures | Erosion median | Verbosity median | USD |
|---|---|---|---|---|---|---|---|
| bare | 2/18 | 13/18 | 1248/1366 | 68/888 | 0.750 | 0.293 | 10.32 |
| se | 2/18 | 13/18 | 1199/1366 | 96/888 | 0.660 | 0.352 | 9.65 |

ICAE-Bench, 6 tasks, 2 per size bin, clean runs only ([folder](2026-12-10-icae-pilot/)):

| Arm | Hidden strict | Enhanced strict | Median coverage | Median questions | Median design score | USD (agent + person + critic) |
|---|---|---|---|---|---|---|
| bare | 140/379 | 35% | 49.5% | 16 | 0.50 | 8.72 |
| se | 241/379 | 62% | 60.6% | 15 | 0.55 | 9.03 |
| se-foreign | 242/379 | 60% | 64.2% | 15.5 | 0.55 | 9.66 |

What the numbers say, at n = 1:
- SE's process ran in no run. The agent skipped kickoff in 24 of 24 se runs and checkpoints. So both pilots compare bare with SE's persona and hooks, not with SE's process.
- SlopCodeBench: no difference beyond noise. The regression gap is two early misses counted again; verbosity flips between problems.
- ICAE-Bench: one task, realcode@284, gives 91 of the 101-case gap between bare and se, and 101 of the 102-case gap between bare and se-foreign. All 4 samples with SE's persona (2 clean, 2 faulted) score 105 to 151 of 154 there; both bare samples score 0 and 50. Weak evidence, one task.
- Cost: no difference between arms beyond noise.

## Exact costs (USD)

| Part | Cost |
|---|---|
| SlopCodeBench pilot | 19.9706 |
| SlopCodeBench spike | 1.4797 |
| SlopCodeBench probes | 0.07 |
| ICAE-Bench pilot, clean runs | 27.412 |
| ICAE-Bench pilot, harness-fault runs | 26.037 |
| ICAE-Bench spike | 1.48 |
| ICAE-Bench set-up and test calls | about 0.33 |
| **Sum of benchmark runs** | **about 76.78** |

The two pilot sessions' own cost and this session's cost cannot be read (`get_session` gives no cost field).

## SE breakages (from both findings.md)

1. The agent skips kickoff when the request looks complete (24 of 24). Agent file `agents/se.md`: "do it now" wins over "name the next step".
2. `se` is not on the PATH; every `se` call failed (exit 127). The installer adds `~/.se/bin` to no PATH, and the shell door keeps the bare name.
3. `RUNME setup install` exits 1 headless: it ends by starting an interactive session.
4. The installer asks for a Git identity on stdin; headless it gets none.
5. A folder without Git or `se.toml` is a foreign project: SE writes nothing. In the first ICAE round, foreign-mode SessionStart gave no version, documentation path or next step.
6. The se agent ended a turn with a question after the work was done (2 ICAE runs).
7. The agent committed with plain Git; SE's guard warned 9 times and SE's commit path was not used.
8. SessionStart logs `harness_version=unknown`.

## What the pilot says about stage 2

- **Real cost per step.** SlopCodeBench: $0.55 per checkpoint (bare $0.57, se $0.54). ICAE-Bench: $1.52 per task with person and critic (bare $1.45, se $1.51, se-foreign $1.61). Stage 2 as proposed (12 SCB problems at about 5 checkpoints, 24 ICAE tasks, 2 arms, 3 runs) is about 360 checkpoints × $0.55 + 144 tasks × $1.52 ≈ $420, far below the proposal's $1,500 to $2,000. This holds only while SE's process does not run; with kickoff and design input it costs more.
- **What must change first, in SE.** Stage 2 is not worth running against `7784d2c2`: it would measure SE's persona again. First: (1) kickoff on a build request, (2) `se` on the PATH, (3) a headless install that exits 0. Then a new SE commit to test.
- **What must change first, in the bench.**
  - One run id, one /tmp, one port range and one HOME per lane; no shared state between arms.
  - The agent in a sandbox limited to its workspace (an ICAE agent found SE's build folder on the host).
  - No harness venv on the agent's PATH.
  - A Git workspace with a start commit for every arm; `se new` for the se arm.
  - Report new regressions per checkpoint, not carried ones.
  - Report strict and lenient where a trailing newline decides (realcode@281), or drop the task.
  - At least 3 runs per cell; realcode@284 first, because it carries the ICAE gap.
- **Kept as they are.** The stub person for SlopCodeBench; the Oracle and critic through the `claude -p` shim, as long as direct API calls return 401.
