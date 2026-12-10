# Index of runs

One row per run. The folders are under `runs/`.

| Run id | Benchmark | SE commit | Tested model | Arms | Headline result per arm | Total cost (USD) |
|---|---|---|---|---|---|---|

## Decisions

- **D1 (10 Dec 2026): SE arm in an SE project.** At SE commit 7784d2c2, a folder without `se.toml` is a foreign project (UC6, F13, Q3). There, SE's process stays off. The person's decision: the pilot runs already going finish as they are; their se arm is the variant `se-foreign`. Then the se arm runs again on the same tasks in a Git repository with the start files committed, and `se new` (no name) runs before the first turn, outside the agent. That is arm `se`. `se new` writes only `se.toml` and `.gitignore`; this is setup, not a fix of SE. Bare does not run again. Each `run.json` states the setup of each arm in `workspace_setup`.
- **D2 (10 Dec 2026): tested model and SE state.** Both arms use `claude-opus-5-5`. The SE state under test is commit `7784d2c2a24bb14e7546f91351e6f79bf581726e`, with no tag.

## Overhead

The cost of the sessions that ran the pilots, apart from the runs.

| Session | Role | Cost (USD) |
|---|---|---|
