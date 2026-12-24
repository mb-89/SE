# The package state is three packages

**A user notices nothing.**

| Package | What it has | Who needs it |
|---|---|---|
| `se/internal/state/place` | What SE knows of the place of a command: the mode, the flow, the settings in force, the steps of the process, who calls, the push under way | The checks, the tests, the push, the sentinel, the agent, the queue |
| `se/internal/state/hooks` | The hooks of Git that SE brings, with their script | The sentinel, the push, the program |
| `se/internal/state` | What changes with a step: its end, the state, the start of a session, the handover, a new project | The program and the push |

- **The harm** of the one package: a change of the start of a session or of the end of a step reached the checks, the test runner, the sentinel, the agent and
  the queue. They only ask for the mode and for the value of a setting.
- **The one rule:** who only asks where a command runs imports `place`.
- **What is lost:** nothing. The names stay, and only the package before them is another one.
- **One name differs:** `checks` had a function `place` of its own. It is `placeOf` now.
- **The list `between.yaml` grew by four lines, and that is a change of a rule.** It counts packages and says that it only gets shorter. The modules `sentinel` and `shell` name
  `state/place` and `state/hooks` beside `state` now. No module imports a module that it did not import before, and `agent` and `work` import the small package only.
- **`silent_test.go` looks at the two new packages too,** so no dropped error went out of its sight.
- **How it comes back:** move the files of the two folders up, and rename the package in the callers.
- **`pending.yaml` of `app` has the two new packages too,** in the row of the commands that name them.
