# Index of runs

One row per run. The folders are under `runs/`.

| Run id | Benchmark | SE commit | Tested model | Arms | Headline result per arm | Total cost (USD) |
|---|---|---|---|---|---|---|

## Decisions

- **D1 (10 Dec 2026): SE arm in an SE project.** At SE commit 7784d2c2, a folder without `se.toml` is a foreign project (UC6, F13, Q3). There, SE's process stays off. So from now on, both arms start in a Git repository with the start files committed. The `se` arm also gets `se new` (no name) before the first turn, outside the agent. It writes only `se.toml` and `.gitignore`. This is setup, not a fix of SE. Earlier se runs in foreign mode stay as the variant `se-foreign`. Each `run.json` states this in `workspace_setup`.
- **D2 (10 Dec 2026): tested model and SE state.** Both arms use `claude-opus-5-5`. The SE state under test is commit `7784d2c2a24bb14e7546f91351e6f79bf581726e`, with no tag.

## Overhead

The cost of the sessions that ran the pilots, apart from the runs.

| Session | Role | Cost (USD) |
|---|---|---|
