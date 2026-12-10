# Index of runs

One row per run. The folders are under `runs/`. Summary of the pilot: [runs/PILOT-SUMMARY.md](runs/PILOT-SUMMARY.md).

| Run id | Benchmark | SE commit | Tested model | Arms | Headline result per arm | Total cost (USD) |
|---|---|---|---|---|---|---|
| [2026-12-10-slopcodebench-spike](runs/2026-12-10-slopcodebench-spike/) | SlopCodeBench (de70a479), file_backup checkpoint 1 | 7784d2c2 | claude-opus-5-5 | bare, se-foreign (no Git); bare, se (Git, `se new`) | tests passed of 32: bare 24, se-foreign 28; bare 28, se 28 | 1.4797 |
| [2026-12-10-slopcodebench-pilot](runs/2026-12-10-slopcodebench-pilot/) | SlopCodeBench (de70a479), 4 problems, 18 checkpoints | 7784d2c2 | claude-opus-5-5 | bare, se (both Git; se with `se new`) | bare: strict 2/18, core 13/18, tests 1248/1366, regression failures 68/888, $10.3236. se: strict 2/18, core 13/18, tests 1199/1366, regression failures 96/888, $9.6470 | 19.9706 |
| [2026-12-10-icae-spike](runs/2026-12-10-icae-spike/) | ICAE-Bench (b33fe657), realcode@015 | 7784d2c2 | claude-opus-5-5 | bare, se-foreign (no Git) | hidden strict: bare 20/20, se-foreign 20/20; enhanced strict: bare 45/50, se-foreign 46/50 | 1.48 (ledger rows 1.371 + critic 0.11 not split by arm) |
| [2026-12-10-icae-pilot](runs/2026-12-10-icae-pilot/) | ICAE-Bench (b33fe657), 6 tasks (2 small, 2 medium, 2 large) | 7784d2c2 | claude-opus-5-5 | bare (Git), se (Git, `se new`), se-foreign (no Git) | hidden strict: bare 140/379, se 241/379, se-foreign 242/379; enhanced strict: 35% / 62% / 60%; median coverage 49.5 / 60.6 / 64.2%; total $8.719 / $9.032 / $9.661 | 27.412 clean runs; plus 26.037 harness-fault runs (`ledger-harness-fault.jsonl`); 55.26 with spike and set-up |
| [2026-12-10-slopcodebench-diag-se-process](runs/2026-12-10-slopcodebench-diag-se-process/) | SlopCodeBench (de70a479), file_backup, 4 checkpoints (diagnostic) | 7784d2c2 | claude-opus-5-5 | se-process only (se arm plus `se` on PATH and one prompt sentence); compared with the pilot's bare and se | tests 192/239 (pilot bare 193, se 152); regression failures 28/150 (bare 28, se 49); SE process ran kickoff to 6.3 in 4/4 checkpoints; $4.5616 (bare $1.34, se $1.51) | 4.5616 |

## Defects of landed runs

- **2026-12-10-slopcodebench-pilot:** (1) Both arms ran at the same time and shared /tmp and the host network. Agents of both arms used the same scratch paths (/tmp/t, /tmp/mt, /tmp/rbtest) and ports (18089, 8765). No error from this shows in the tool results, but a silent mix-up between arms is not excluded. (2) The agent's PATH began with the harness's own virtual environment, in both arms. (3) The agent ran on the host, not in SlopCodeBench's container; evaluation ran in the container. (4) In the se arm, the agent skipped SE's kickoff in all 18 checkpoints, and `se` was not on its PATH. So the se arm measures SE's persona and hooks, not SE's process. (5) Not counted in the total: $0.07 of probes. (6) Found later (stage 2 gate scan): the agent could read the host file system. In bare `file_backup` checkpoint 2, `find / -name file1` listed paths under the problems' hidden test data (paths only; nothing was read later). In stage 2 the agent runs in a mount namespace that hides /home/user.
- **2026-12-10-slopcodebench-spike:** the arms `bare` and `se-foreign` had no Git workspace; `bare` and `se` had one.
- **2026-12-10-slopcodebench-pilot, added later:** `analysis/` holds the verbosity breakdown by scb-check rule, from bench/scb-pilot 318c948. It is computed from the saved snapshots, with no new run.
- **2026-12-10-icae-pilot:** (1) The first 18 runs lost their containers to ICAE's clean-up (one run id for parallel lanes). They are kept apart in `ledger-harness-fault.jsonl` and `harness-fault.tar.gz`, and cost $26.04. The headline uses only the 18 clean runs. (2) In the se arm, the agent skipped kickoff in all 6 runs, and `se` was not on its PATH (exit 127). In realcode@093 the agent found SE's build at /home/user/bench/se-frozen/.build/se, outside its workspace, and used it. So the agent could read the host file system outside the workspace. No read of hidden test data was found. (3) The Oracle and the critic ran through a local `claude -p` shim, not the API. (4) In realcode@281 every arm prints one extra trailing newline, so all cases fail the strict check; see the lenient columns. (5) Most of the hidden-test gap is one task, realcode@284: bare 50/154, se 141/154, se-foreign 151/154. One run per cell.
- **2026-12-10-icae-spike:** the critic's $0.11 is not split by arm, so the ledger rows sum to $1.371 and the report gives $1.48. Both arms shared the host /tmp.
- **2026-12-10-slopcodebench-diag-se-process:** a diagnostic, not an arm of the benchmark: the prompt asks for SE's process, and the harness puts `se` on the PATH. One run (n = 1). Its own TMPDIR caused 2 of SE's 30 refusals. Two earlier starts failed before any model call ($0).

## Decisions

- **D1 (10 Dec 2026): SE arm in an SE project.** At SE commit 7784d2c2, a folder without `se.toml` is a foreign project (UC6, F13, Q3). There, SE's process stays off. The person's decision: the pilot runs already going finish as they are; their se arm is the variant `se-foreign`. Then the se arm runs again on the same tasks in a Git repository with the start files committed, and `se new` (no name) runs before the first turn, outside the agent. That is arm `se`. `se new` writes only `se.toml` and `.gitignore`; this is setup, not a fix of SE. Bare does not run again; exception: ICAE ran bare again because of a harness fault, in the same start state as se (Git, no `se new`). Each `run.json` states the setup of each arm in `workspace_setup`.
- **D2 (10 Dec 2026): tested model and SE state.** Both arms use `claude-opus-5-5`. The SE state under test is commit `7784d2c2a24bb14e7546f91351e6f79bf581726e`, with no tag.
- **D3 (10 Dec 2026): stage 2 approved by the person.** As the proposal defines it: SlopCodeBench 12 problems, ICAE-Bench 24 tasks over 3 bins, arms bare and se, 3 runs, `claude-opus-5-5`. SE is installed from the commit that fixes the pilot breakages. The person's rule for that fix: on any task, SE walks its whole process unless the person says to skip it. Both arms get the same prompt; the harness gives `se` no help. A gate runs first: one dev task on the se arm, and the rest runs only if `se` and SE's process steps run.
- **D4 (10 Dec 2026): dev and held-out halves.** Each benchmark is split by a seeded random draw before any stage 2 result, with the pilot tasks in dev. Stage 2 runs half dev, half held-out. Learnings and change requests use dev results only; held-out results are reported as numbers only. The splits are in each run folder.

## Overhead

The cost of the sessions that ran the pilots, apart from the runs.

| Session | Role | Cost (USD) |
|---|---|---|
| session_01HPuFoKuoemiTcRqiNdP2m4 | SlopCodeBench pilot | not available (get_session gives no cost) |
| session_01HPuFoFsnkZYHm5bxuCSpEQ | ICAE-Bench pilot | not available (get_session gives no cost) |
