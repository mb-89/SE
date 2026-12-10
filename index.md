# Index of runs

One row per run. The folders are under `runs/`.

| Run id | Benchmark | SE commit | Tested model | Arms | Headline result per arm | Total cost (USD) |
|---|---|---|---|---|---|---|
| [2026-12-10-slopcodebench-spike](runs/2026-12-10-slopcodebench-spike/) | SlopCodeBench (de70a479), file_backup checkpoint 1 | 7784d2c2 | claude-opus-5-5 | bare, se-foreign (no Git); bare, se (Git, `se new`) | tests passed of 32: bare 24, se-foreign 28; bare 28, se 28 | 1.4797 |
| [2026-12-10-slopcodebench-pilot](runs/2026-12-10-slopcodebench-pilot/) | SlopCodeBench (de70a479), 4 problems, 18 checkpoints | 7784d2c2 | claude-opus-5-5 | bare, se (both Git; se with `se new`) | bare: strict 2/18, core 13/18, tests 1248/1366, regression failures 68/888, $10.3236. se: strict 2/18, core 13/18, tests 1199/1366, regression failures 96/888, $9.6470 | 19.9706 |

## Defects of landed runs

- **2026-12-10-slopcodebench-pilot:** (1) Both arms ran at the same time and shared /tmp and the host network. Agents of both arms used the same scratch paths (/tmp/t, /tmp/mt, /tmp/rbtest) and ports (18089, 8765). No error from this shows in the tool results, but a silent mix-up between arms is not excluded. (2) The agent's PATH began with the harness's own virtual environment, in both arms. (3) The agent ran on the host, not in SlopCodeBench's container; evaluation ran in the container. (4) In the se arm, the agent skipped SE's kickoff in all 18 checkpoints, and `se` was not on its PATH. So the se arm measures SE's persona and hooks, not SE's process. (5) Not counted in the total: $0.07 of probes.
- **2026-12-10-slopcodebench-spike:** the arms `bare` and `se-foreign` had no Git workspace; `bare` and `se` had one.

## Decisions

- **D1 (10 Dec 2026): SE arm in an SE project.** At SE commit 7784d2c2, a folder without `se.toml` is a foreign project (UC6, F13, Q3). There, SE's process stays off. The person's decision: the pilot runs already going finish as they are; their se arm is the variant `se-foreign`. Then the se arm runs again on the same tasks in a Git repository with the start files committed, and `se new` (no name) runs before the first turn, outside the agent. That is arm `se`. `se new` writes only `se.toml` and `.gitignore`; this is setup, not a fix of SE. Bare does not run again. Each `run.json` states the setup of each arm in `workspace_setup`.
- **D2 (10 Dec 2026): tested model and SE state.** Both arms use `claude-opus-5-5`. The SE state under test is commit `7784d2c2a24bb14e7546f91351e6f79bf581726e`, with no tag.

## Overhead

The cost of the sessions that ran the pilots, apart from the runs.

| Session | Role | Cost (USD) |
|---|---|---|
| session_01HPuFoKuoemiTcRqiNdP2m4 | SlopCodeBench pilot | not available (get_session gives no cost) |
