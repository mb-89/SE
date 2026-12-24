# The package state is four packages

**A user notices nothing.**

| Package | What it has | Who needs it |
|---|---|---|
| `se/internal/state` | The mode, the steps of the process, the settings in force, who acts, the record of a push under way | The checks, the test runner, the work, the agent, the sentinel, the push, the program |
| `se/internal/state/session` | The start, the state, the end of a step, the handover, a new project, the settings that come back after a restart | The program |
| `se/internal/state/githook` | The hooks of Git and their script | The sentinel and the program |
| `se/internal/state/machinery` | The look at the installed SE (`state.Machinery`, now `machinery.Check`) | The push and `session` |

- **For whom it is different:** a developer. `state.CommitStep`, `ReadStatus`, `New`, `Start`, `Places` and their kin are in `session`; `StartHooks`, `MissingHooks`
  and `GitHooks` in `githook`.
- **The harm** of the one package: a change of the end of a step, or of a hook of Git, reached the checks and all that stands on them, 27 % of SE. Now the end of a step reaches 5 % and a hook 4 %.
- **The one rule:** who only asks what the project is imports `state`, and not what a session does with it.
- **The push reads less:** for the notes of a release and the files that nobody ended, `land` asks `state.States`, what the Work queue derives. It asked for the whole
  state before, with whether the branch is pushed and whether a push is under way, and used neither. **It still stops where Git cannot say what the remote's default branch
  has more** (`vc.Behind`), as before: the first version of this cut had lost that stop, and nothing later in a release found the failure.
  `TestAReleaseStopsWhereTheRemoteDoesNotRead` holds it now. It is green on the start too.
- **Lists that follow:** `between.yaml` has four lines more: `sentinel` names `state/githook` and `state/machinery`, `shell` names `state/githook` and `state/session`. Before,
  the one line `internal/state` stood for them, and no module needs a part that it did not need. `app/testdata/pending.yaml` names
  the two packages beside `state` for the same commands. **Both lists may only get shorter, so this is a doubt.**
  `silent_test.go` looks into the three new packages too, so the check of dropped errors sees as much as before.
- **What is lost:** nothing. Each test moved with its code.
- **How it comes back:** move the files of the two folders up, and rename the package in the callers.
