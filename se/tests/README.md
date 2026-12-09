# SE tests

Chapter 7 made these tests before the build. Each test is a case in a table in `cases/`: one file per contract
(`C04.json`), element (`E2.json`) and use case (`UC5.json`). `ch7/scaffold.py` writes the drafts; an agent fills them.
The Go runner (`go test ./tests/`) runs every case with status `ready`.

## Two modes

| Mode | Command | Runs |
|---|---|---|
| in memory (default) | `go test ./tests/` | Calls SE's main function (`internal/app.Run`) directly with the fakes of the I/O modules (`internal/io/*`): files in a map, git in memory, a table of taught programs, the recorded harness events, a clock that moves only when told. No spawned binary, no disk, no git. |
| real | `SE_MODE=real go test ./tests/` | Builds `se`, runs each case in a new temp folder with real git and the spawned binary. Each wave runs it once, as its integration test. |

Both modes read the same tables. Filters: `SE_CASES=C04,E2` (case files), `SE_WAVE=1` (waves up to 1).
Add `-v` to see the counts.

In the default run, a case passes, or answers "not implemented" (skipped and counted: not built yet), or fails.
`SE_RED=1` is red mode (7.4): every case must fail, and only with "not implemented" (exit 3, or `ErrNotImplemented`
from an api call). A setup that fails is the wrong reason. A case that passes before the build is a finding. Red mode is for cases written before their code: once the code exists, a passing case shows up as an early pass, and that is expected. For a new case against built code, check that it fails for the reason its note names.

A setup step the fakes cannot build (an `sh` line with no fake) makes the case real-mode only. In memory it is
skipped and listed, never passed. The `sh` lines with a fake: `git checkout [-b] <branch>`, `mkdir -p <dir>`,
`git init --bare <path>`, `git remote add <name> <url>`, and a `pre-receive` hook that refuses (`printf ... >`,
`chmod +x`), joined by `&&`.

## A case

| Field | Meaning |
|---|---|
| `id` | `C04.u2` (contract use 2), `C04.e1` (contract error 1), `E2.b7` (design behaviour 7), `UC5.f1` (use case failure 1) |
| `source`, `text` | The line in chapter 6 or the use case this case checks. Do not change them. |
| `level` | `contract`, `element` or `system` (7.1) |
| `reqs` | The requirements this case checks. Keep only those the `want` really shows. |
| `needs` | The elements that must exist before the case can pass (7.3 uses it for the waves) |
| `kind` | `cli` (runs `se ...`), `prompt` (a typed slash command), `hook` (a harness event), `api` (a call between elements) |
| `wave` | Set in 7.3 |
| `setup` | A list of steps, run in order in a new empty directory (below) |
| `run` | What the case does (below) |
| `want` | What must be true after the run (below) |
| `status` | `draft` (not filled), `ready` (the runner runs it), `manual` (a person or a real harness must do it: demonstration, clean machine, timing on the reference machine), `eval` (needs a model's answer; runs with a real harness, suite-only, C6) |
| `added` | `true` for a case that no source line made (for a requirement no draft names) |
| `note` | Optional. Why the case is manual or eval, or what it assumes |
| `real_only` | Optional. `true`: the case needs what only the real world has (such as the real `go` program). It runs in real mode only; in memory it is skipped with the reason "real-only" and counted with the real-mode only cases, never passed |

## Setup steps

Each step is an object with one key:

| Step | Does |
|---|---|
| `{"repo": "main"}` | `git init -b main`, one empty commit |
| `{"se_project": {}}` | `repo`, then `se.toml` with no keys (a project SE knows) |
| `{"file": {"path": "p", "text": "..."}}` | Writes a file |
| `{"commit": "message"}` | `git add -A` but the machine-local paths of C41 (as the `.gitignore` of `se new` leaves them out), `git commit` |
| `{"env": {"K": "V"}}` | Sets environment variables for the run |
| `{"chat": "id"}` | Starts the chat as the harness does: sends the session start event (`session_id` = the id) to `se hook SessionStart` with `CLAUDE_ENV_FILE` naming a file outside the repository. The variables SE leaves in that file go to the agent's runs only (C39 caller); a prompt step's `session_id` is the id |
| `{"chat": {"id": "c1", "set": {"rule.tst-002.level": "warning"}}}` | Also sets chat settings, as `/se-config set` leaves them: the chat file `.se/sessions/c1.toml` and one line per setting in `.se/op.log` with the file's hash (C04, C06) |
| `{"transcript": {"chat": "c1", "lines": ["{...}"]}}` | Writes the chat's Claude Code transcript where the product finds it (C39 transcripts): in real mode `<home>/.claude/projects/<the folder name of the repository path>/c1.jsonl`, with `HOME` of every run set to `<home>`, a folder outside the repository; in memory the harness fake's chats |
| `{"fake": "claude"}` | Puts the harness stand-in on `PATH` (`claude` or `copilot`); it records each call in `.fake/<name>.log` |
| `{"sh": "command"}` | Any other setup command (git, mkdir). Use it only where the steps above do not fit. |

A setup step never calls `se`, but the `chat` step, which makes this one call: the session start. A case that needs an earlier SE action as its start builds what that action leaves,
so the case tests one thing. A chat setting is set through the `chat` step, never with a `file` step: C04 makes a
chat file that `se config` did not log a critical finding. The `chat` step builds the file and the log line as if
`/se-config` wrote them. A case may also run the typed command itself (`{"prompt": "/se-config set ..."}`) as a run
step. A `file` step that writes a chat file is right only in a case that checks that finding (E2.b9).

## Run

| Kind | Run |
|---|---|
| `cli` | `{"cmd": "se config get finding.level", "stdin": "...", "by": "agent"}`. `by`: `person` (default) or `agent` (the call comes from an agent's tool call: it has the variables the chat's session start left) |
| `prompt` | `{"prompt": "/se-config set finding.level warn"}`. The runner sends the harness event for a typed command (UserPromptExpansion) to `se hook prompt` |
| `hook` | `{"hook": "PreToolUse", "event": {...}}`. The runner sends the event as JSON to `se hook <hook>`. `{root}` in the event stands for the folder the case runs in (the event's `cwd`), as in an absolute `file_path` |
| `api` | `{"call": "E2.setting", "args": {...}}`. Made as the agent (an element's call inside an agent's `se` call), unless `"by": "person"` |
| more than one | `{"steps": [run, run, ...]}`; `want` applies to the last one, `files` and `git` to the end state |

## Want

| Key | Must be true |
|---|---|
| `exit` | The exit code |
| `stdout_contains`, `stderr_contains` | Each text is in the output |
| `stdout_not_contains` | No text is in the output |
| `files` | `{"path": "text"}`: the file exists and contains the text; `{"path": null}`: the file does not exist |
| `git_log_contains` | Each text is in `git log --format=%B` |
| `result` | For `api`: an object -> these fields are in the answer; a list -> the answer is this list, in this order |
| `error` | For `api`: the error contains this text |

## Stand-ins (7.2)

- `internal/app`: SE's main function, `Run(args, stdin, stdout, stderr, io)`. Each command answers
  `se: not implemented: <args>` and exit code 3. `cmd/se` builds the real I/O modules and calls it.
- `internal/api`: the call registry. Each call answers `not implemented`. A call gets the I/O modules of its caller.
- `internal/io/*`: the I/O modules (E10), each with its real module, its fake and one contract suite. The suite runs
  against the fake always, and against the real module with `SE_REAL=1`.
- `tests/fake`: the harness program stand-in for real mode (`claude`, `copilot`). In memory, the `fake` step teaches
  the programs fake the same behaviour: every call answers exit 0 and is recorded in `.fake/<name>.log`.
- `tests/events/`: hook events recorded from the real harnesses in wave 0. Both modes build a hook's input from
  the recorded event of that kind, with the case's fields over it.

Before the build every `ready` case must fail with "not implemented", and with nothing else (7.4: red for the right reason).
