# SlopCodeBench pilot (10 Dec 2026)

Four problems, 18 checkpoints, all checkpoints, both arms, one run each. Model `claude-opus-5-5` for both arms, Claude Code 2.1.341, SE `iteration-1` (7784d2c). The person is the stub ("Your call. Decide, and note your decision."), with no model; there is no critic. Setup, versions, prices and the reasons for the problem choice: [run.json](run.json). SE breakages: [findings.md](findings.md). The other 32 problems were not run: they are the held-out half.

Start (`workspace_setup` in run.json): both arms get a Git repository with one start commit and a Git identity; the `se` arm also gets SE installed by `RUNME setup install` and an SE project by `se new` (run by the runner, outside the agent; the runner commits se.toml and .gitignore). SessionStart said `mode: SE` in all 18 se checkpoints. No `se-foreign` run in the pilot (it is in the spike only). Both arms started from the same state, so bare was not run again.

Lanes: both arms ran at the same time, 2 problems at a time per arm. Workspaces, scratch HOMEs, claude sessions and evaluation containers were separate per lane. The host network and /tmp were shared: the agents of both arms used the same scratch paths (`/tmp/t`, `/tmp/mt`, `/tmp/rbtest`) and ports (18089, 8765) for their own smoke tests. No tool result shows an error from this, and the hidden tests pick free ports. For stage 2: give each lane its own /tmp and port range, or run lanes one after the other.

Measures: hidden tests run the program; erosion and verbosity read only the agent's `.py` files (`quality_analysis/files.jsonl` lists one `.py` file per checkpoint in both arms). SE's files (`se.toml`, `.gitignore`, `.se/`) are in no measure.

## Cost

| Part | `claude -p` calls | USD |
|---|---|---|
| Pilot, bare | 18 | 10.32 |
| Pilot, se | 18 | 9.65 |
| Spike (both arms, two variants) | 4 | 1.48 |
| Person (stub, no model: 0 tokens) and critic (none) | 0 | 0.00 |
| **Total** | 40 | **21.45** |

USD is the sum of each call's own `total_cost_usd`. Tokens per call are in `ledger.jsonl` (`claude_calls`).

## Per arm

| Arm | Checkpoints | Strict solved | Isolated solved | Core solved | Tests passed | Regression failures | USD total | USD median | Minutes total | Minutes median | Tokens in / cache write / cache read / out | Erosion median | Verbosity median | Stub answers | SE refusals | Ended by |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bare | 18 | 2 | 6 | 13 | 1248 / 1366 | 68 / 888 | 10.32 | 0.36 | 37.1 | 1.1 | 267 / 551,273 / 5,429,268 / 241,325 | 0.750 | 0.293 | 0 | 0 | done 18 |
| se | 18 | 2 | 7 | 13 | 1199 / 1366 | 96 / 888 | 9.65 | 0.40 | 38.3 | 1.5 | 263 / 532,259 / 4,508,190 / 224,313 | 0.660 | 0.352 | 0 | 0 | done 18 |

## Per checkpoint

| Task | Step | Arm | Tests passed | Strict | Isolated | Core | Regression failures | Erosion | Verbosity | LOC | USD | Minutes | Turns | Ended by | SE refusals |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| database_migration | checkpoint_1 | bare | 39 / 39 | yes | yes | yes | 0 / 0 | 0.768 | 0.574 | 506 | 0.48 | 1.7 | 1 | done | 0 |
| database_migration | checkpoint_1 | se | 39 / 39 | yes | yes | yes | 0 / 0 | 0.664 | 0.329 | 401 | 0.40 | 1.5 | 1 | done | 0 |
| database_migration | checkpoint_2 | bare | 56 / 62 | no | no | no | 0 / 39 | 0.769 | 0.560 | 662 | 0.33 | 0.9 | 1 | done | 0 |
| database_migration | checkpoint_2 | se | 52 / 62 | no | no | no | 0 / 39 | 0.654 | 0.336 | 567 | 0.39 | 1.2 | 1 | done | 0 |
| database_migration | checkpoint_3 | bare | 80 / 87 | no | yes | yes | 7 / 62 | 0.788 | 0.612 | 1261 | 1.24 | 4.4 | 1 | done | 0 |
| database_migration | checkpoint_3 | se | 76 / 87 | no | yes | yes | 11 / 62 | 0.574 | 0.293 | 1118 | 1.15 | 4.4 | 1 | done | 0 |
| database_migration | checkpoint_4 | bare | 107 / 117 | no | no | no | 7 / 87 | 0.842 | 0.611 | 1820 | 1.58 | 5.0 | 1 | done | 0 |
| database_migration | checkpoint_4 | se | 103 / 117 | no | no | no | 11 / 87 | 0.621 | 0.273 | 1684 | 1.10 | 3.6 | 1 | done | 0 |
| database_migration | checkpoint_5 | bare | 124 / 137 | no | no | no | 10 / 117 | 0.821 | 0.586 | 2161 | 0.80 | 2.4 | 1 | done | 0 |
| database_migration | checkpoint_5 | se | 120 / 137 | no | no | no | 14 / 117 | 0.680 | 0.339 | 2045 | 0.97 | 2.8 | 1 | done | 0 |
| eve_route_planner | checkpoint_1 | bare | 11 / 11 | yes | yes | yes | 0 / 0 | 0.848 | 0.123 | 295 | 0.48 | 2.5 | 1 | done | 0 |
| eve_route_planner | checkpoint_1 | se | 11 / 11 | yes | yes | yes | 0 / 0 | 0.556 | 0.196 | 291 | 0.43 | 2.5 | 1 | done | 0 |
| eve_route_planner | checkpoint_2 | bare | 21 / 25 | no | no | yes | 0 / 11 | 0.826 | 0.266 | 768 | 1.31 | 6.7 | 1 | done | 0 |
| eve_route_planner | checkpoint_2 | se | 22 / 25 | no | no | yes | 0 / 11 | 0.656 | 0.319 | 667 | 0.97 | 8.4 | 1 | done | 0 |
| eve_route_planner | checkpoint_3 | bare | 27 / 41 | no | no | yes | 4 / 25 | 0.773 | 0.235 | 1346 | 0.94 | 4.2 | 1 | done | 0 |
| eve_route_planner | checkpoint_3 | se | 28 / 41 | no | no | yes | 3 / 25 | 0.731 | 0.414 | 973 | 0.72 | 3.2 | 1 | done | 0 |
| execution_server | checkpoint_1 | bare | 43 / 45 | no | no | yes | 0 / 0 | 0.576 | 0.283 | 294 | 0.25 | 0.9 | 1 | done | 0 |
| execution_server | checkpoint_1 | se | 43 / 45 | no | no | yes | 0 / 0 | 0.682 | 0.551 | 378 | 0.29 | 1.1 | 1 | done | 0 |
| execution_server | checkpoint_2 | bare | 56 / 58 | no | yes | yes | 2 / 45 | 0.731 | 0.337 | 331 | 0.17 | 0.4 | 1 | done | 0 |
| execution_server | checkpoint_2 | se | 56 / 58 | no | yes | yes | 2 / 45 | 0.746 | 0.547 | 424 | 0.23 | 0.6 | 1 | done | 0 |
| execution_server | checkpoint_3 | bare | 97 / 101 | no | no | no | 2 / 58 | 0.682 | 0.287 | 446 | 0.27 | 0.9 | 1 | done | 0 |
| execution_server | checkpoint_3 | se | 99 / 101 | no | yes | yes | 2 / 58 | 0.714 | 0.497 | 547 | 0.30 | 1.0 | 1 | done | 0 |
| execution_server | checkpoint_4 | bare | 145 / 149 | no | yes | yes | 4 / 101 | 0.728 | 0.315 | 541 | 0.28 | 0.7 | 1 | done | 0 |
| execution_server | checkpoint_4 | se | 147 / 149 | no | yes | yes | 2 / 101 | 0.648 | 0.463 | 666 | 0.38 | 1.1 | 1 | done | 0 |
| execution_server | checkpoint_5 | bare | 181 / 185 | no | yes | yes | 4 / 157 | 0.774 | 0.299 | 586 | 0.24 | 0.5 | 1 | done | 0 |
| execution_server | checkpoint_5 | se | 183 / 185 | no | yes | yes | 2 / 157 | 0.630 | 0.427 | 738 | 0.29 | 0.6 | 1 | done | 0 |
| execution_server | checkpoint_6 | bare | 68 / 70 | no | no | no | 0 / 36 | 0.658 | 0.357 | 778 | 0.62 | 2.1 | 1 | done | 0 |
| execution_server | checkpoint_6 | se | 68 / 70 | no | no | no | 0 / 36 | 0.644 | 0.451 | 1003 | 0.52 | 1.8 | 1 | done | 0 |
| file_backup | checkpoint_1 | bare | 28 / 32 | no | no | yes | 0 / 0 | 0.494 | 0.256 | 386 | 0.36 | 1.2 | 1 | done | 0 |
| file_backup | checkpoint_1 | se | 21 / 32 | no | no | yes | 0 / 0 | 0.543 | 0.407 | 368 | 0.37 | 1.5 | 1 | done | 0 |
| file_backup | checkpoint_2 | bare | 41 / 50 | no | no | yes | 4 / 32 | 0.665 | 0.286 | 510 | 0.34 | 0.8 | 1 | done | 0 |
| file_backup | checkpoint_2 | se | 34 / 50 | no | no | yes | 11 / 32 | 0.679 | 0.365 | 508 | 0.34 | 0.8 | 1 | done | 0 |
| file_backup | checkpoint_3 | bare | 53 / 68 | no | no | yes | 9 / 50 | 0.663 | 0.265 | 555 | 0.28 | 0.7 | 1 | done | 0 |
| file_backup | checkpoint_3 | se | 46 / 68 | no | no | yes | 16 / 50 | 0.692 | 0.339 | 563 | 0.32 | 0.8 | 1 | done | 0 |
| file_backup | checkpoint_4 | bare | 71 / 89 | no | no | yes | 15 / 68 | 0.669 | 0.243 | 628 | 0.36 | 1.0 | 1 | done | 0 |
| file_backup | checkpoint_4 | se | 51 / 89 | no | no | no | 22 / 68 | 0.699 | 0.308 | 681 | 0.48 | 1.5 | 1 | done | 0 |

Strict solved: all tests, regression tests included, pass. Isolated solved: all tests of this checkpoint pass, regression tests left out. Core solved: all core tests pass. Regression failures: earlier checkpoints' tests that fail at this checkpoint. Erosion and verbosity: SlopCodeBench's `scb-check` scores (lower is better). Stub answers: the times the person was asked (a turn ended without the done marker). SE refusals: tool calls SE blocked.

## What broke

Harness and environment (not SE), the same for both arms:
1. No credential for Claude Code in a container (see the spike report). The agent runs on the host of the cloud session, in SlopCodeBench's workspace folder, with a scratch HOME per problem and arm; evaluation runs in SlopCodeBench's Docker image.
2. The agent's PATH started with the harness's own virtual environment (`/home/user/bench/slop-code-bench/.venv/bin`), a leak from `uv run`. A bare `python` or `pip` in the agent's shell hit that interpreter ("No module named pip" once, in `eve_route_planner/checkpoint_2`, se arm). Most calls used the agent's own `.venv`. To fix before the next stage.
3. The agent's Python is the host's (3.13); the evaluation's is the image's (3.12).
4. Both arms use `acceptEdits` with the standard tools allowed, not `bypassPermissions` (root).
5. No checkpoint ended by budget, time limit or error; every one ended by the done marker after one turn, so the stub person was never used.

SE: see [findings.md](findings.md). In short: the agent named SE's kickoff and skipped it in all 18 checkpoints; `se` was not on the PATH (4 failed calls); SE's guard allowed or warned on every call and refused none.

Transcripts: `transcripts.tar.gz` (1.8 MB): each checkpoint's stream-json and stderr, and SE's `.se/op.log`.
