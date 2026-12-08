# SE tests

Chapter 7 made these tests before the build. Each test is a case in a table in `cases/`: one file per contract
(`C04.json`), element (`E2.json`) and use case (`UC5.json`). `ch7/scaffold.py` writes the drafts; an agent fills them.
The Go runner (`go test ./tests/`) runs every case with status `ready`.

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

## Setup steps

Each step is an object with one key:

| Step | Does |
|---|---|
| `{"repo": "main"}` | `git init -b main`, one empty commit |
| `{"se_project": {}}` | `repo`, then `se.toml` with no keys (a project SE knows) |
| `{"file": {"path": "p", "text": "..."}}` | Writes a file |
| `{"commit": "message"}` | `git add -A`, `git commit` |
| `{"env": {"K": "V"}}` | Sets environment variables for the run |
| `{"chat": "id"}` | Sets the chat (session) id the run sees, as the harness does (`SE_CHAT_ID`) |
| `{"fake": "claude"}` | Puts the harness stand-in on `PATH` (`claude` or `copilot`); it records each call in `.fake/<name>.log` |
| `{"sh": "command"}` | Any other setup command (git, mkdir). Use it only where the steps above do not fit. |

A setup step never calls `se`. A case that needs an earlier SE action as its start writes the files that action
leaves (for example the chat settings file), so the case tests one thing.

## Run

| Kind | Run |
|---|---|
| `cli` | `{"cmd": "se config get finding.level", "stdin": "...", "by": "agent"}`. `by`: `person` (default) or `agent` (the call comes from an agent's tool call: `SE_CALLER=agent`) |
| `prompt` | `{"prompt": "/se-config set finding.level warn"}`. The runner sends the harness event for a typed command (UserPromptExpansion) to `se hook prompt` |
| `hook` | `{"hook": "PreToolUse", "event": {...}}`. The runner sends the event as JSON to `se hook <hook>` |
| `api` | `{"call": "E2.setting", "args": {...}}` |
| more than one | `{"steps": [run, run, ...]}`; `want` applies to the last one, `files` and `git` to the end state |

## Want

| Key | Must be true |
|---|---|
| `exit` | The exit code |
| `stdout_contains`, `stderr_contains` | Each text is in the output |
| `stdout_not_contains` | No text is in the output |
| `files` | `{"path": "text"}`: the file exists and contains the text; `{"path": null}`: the file does not exist |
| `git_log_contains` | Each text is in `git log --format=%B` |
| `result` | For `api`: these fields are in the answer |
| `error` | For `api`: the error contains this text |

## Stand-ins (7.2)

- `cmd/se`: the `se` binary. Each command answers `se: not implemented: <args>` with exit code 3.
- `internal/api`: the call registry. Each call answers `not implemented`.
- `tests/fake`: the harness stand-in (`claude`, `copilot`). Hook events come from `tests/events/`, recorded from the
  real harnesses in wave 0.

Before the build every `ready` case must fail with "not implemented", and with nothing else (7.4: red for the right reason).
