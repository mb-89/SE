# The package state is three packages

**A user notices nothing.**

| Package | What it has | Who needs it |
|---|---|---|
| `se/internal/state` | The mode, the steps of the process, the settings in force, who acts, the record of a push under way | The checks, the test runner, the work, the agent, the sentinel, the push, the program |
| `se/internal/state/session` | The start, the state, the end of a step, the handover, a new project, the settings that come back after a restart | The push and the program |
| `se/internal/state/githook` | The hooks of Git and their script | The push, the sentinel, the program |

- **For whom it is different:** a developer. `state.CommitStep`, `ReadStatus`, `New`, `Start`, `Places` and their kin are in `session`; `StartHooks`, `MissingHooks`
  and `GitHooks` in `githook`.
- **The harm** of the one package: a change of the end of a step, or of a hook of Git, reached the checks and all that stands on them, 27 % of SE. Now it reaches about 8 %.
- **The one rule:** who only asks what the project is imports `state`, and not what a session does with it.
- **Lists that follow:** `between.yaml` has three lines more (`sentinel` and `shell` name `state/githook`, `shell` names `state/session`): each was one line `internal/state`
  before, and no module needs another one that it did not need. `silent_test.go` looks into the two new packages too, so the check of dropped errors sees as much as before.
- **What is lost:** nothing. Each test moved with its code.
- **How it comes back:** move the files of the two folders up, and rename the package in the callers.
