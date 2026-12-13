---
id: SH1.2
title: Shell rules in the build sessions
group: SH1
serves: [F51.a]
in: [SH1.1]
where: [se/internal/guard/shell/]
---
# SH1.2 Shell rules in the build sessions

## What the package does

It runs the shell rules of SH1.1 as a Claude Code PreToolUse hook in today's build sessions. The hook reads the
event on standard input. For a shell call (tool `Bash` or `PowerShell`) it builds an `action` and calls
`Rules.Check`. A refusal stops the call: exit 2, and the guard id, cause, expectation and remedy on standard error.
Every other event, tool or unreadable input passes. The hook is interim: PS3 (the process element's `guard/check`)
and AB4.1 (the pre-tool hook that asks the hub) replace it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | The code goes to the card's `se/internal/guard/shell/`. The program is `se/internal/guard/shell/cmd/se-shell-hook/`, a `main` of four lines. | The card's place. A hook needs a program; the `main` stays under the card's folder. SH1.1 S1 put the rules under `internal/process/`, so this package imports them from there. | A route in `se hook PreToolUse`: that path needs an SE project and runs the old guards of `checks` too. The build sessions of this repository are not an SE project. |
| H2 | No hub. The hook calls `Rules.Check` in its own process. | The card: "until PS3". The `guard/check` responder does not exist yet, and a hub start costs time on every call. | Through AB1.2's client: it needs a responder that no package gives yet. |
| H3 | The event is read with `harness.Real.Event` and the answer written with `harness.Real.Answer`. | Reuse: the adapter already reads Claude Code's PreToolUse and writes its refusal form (exit 2, reason and remedy on standard error). SP12 showed that exit 2 stops the tool under ACP too. | A second parser of the hook JSON. |
| H4 | Tool `Bash` gives the action tool `bash`; tool `PowerShell` gives `pwsh`. Git Bash on Windows is `bash` (SH1.1 finding). Args = `[the command line]`. Actor `agent`, via `hook`. | SH1.1's finding for SH1.2. Claude Code names its shell tools so; the PowerShell tool runs PowerShell 7. | `powershell` for the PowerShell tool: SH1.1 refuses it as the old shell on every call. |
| H5 | The installed pwsh version is not known (`Rules{}`): no refusal for an old pwsh. | SH1.1 S7 default. A `pwsh --version` per call costs a process start in every hook call. | Read it at each call. |
| H6 | Fail open: unreadable input, another event, another tool, or no command gives exit 0 and no output. | C29: a guard that blocks all work is worse. AB1 D2 also allows when SE cannot answer. | Refuse what the hook cannot read. |
| H7 | The person switches rules off with `SE_SHELL_GUARD_OFF` in the hook's environment: a comma list of rule names (`nested,long-text`) or `all`. A switched-off rule lets the call through. | F51.a asks that the person's override applies. The hook's environment comes from the harness settings, which the person writes; the agent's shell call cannot set it. SH1.1 S9 puts the switch outside the rules. | Settings through `settings/effective`: no hub here (H2). |

## Ports and message types

No hub port. It builds an `action` (type `action` of `msg`) and gets a `verdict` from SH1.1's `Rules.Check`.

## Tests

In `se/internal/guard/shell/hook_test.go`, all in memory, each event a Claude Code PreToolUse payload:

- T1 `TestRiskyCallsAreStopped`: one call per SH1.1 rule in `Bash` (and the PowerShell rules in `PowerShell`) gives
  exit 2; standard error names `guard.shell.<rule>` and the file route.
- T2 `TestPlainCallsPass`: plain commands and file runs give exit 0 and no output. The recorded event
  `se/tests/events/claude/PreToolUse.Bash.json` passes.
- T3 `TestTheToolNamesTheShell`: `Write-Output "$x"` is stopped in `PowerShell` and passes in `Bash`.
- T4 `TestOtherEventsPass`: `Edit` and `Write` PreToolUse events, a PostToolUse event, a prompt, empty and broken
  input give exit 0 and no output.
- T5 `TestThePersonSwitchesOff`: with `SE_SHELL_GUARD_OFF=nested`, a nested shell passes and an inline script is
  still stopped; with `all`, both pass.
- T6 `TestTheAction`: the action of a `Bash` event has tool `bash`, args the line, actor `agent`, via `hook`, and
  passes `msg.Action` checks of the kit (`Sends` against the fixture of `action`).
- T7 `TestWindowsCalls` (the card: Windows, PowerShell 7, Git Bash): a `Bash` event with a Windows folder and a
  Git Bash line, and a `PowerShell` event with a here-string, are stopped with the bash and PowerShell rules.

## Red

The hook was a stub: `Hook` gave exit 0 and no output, and `Action` gave no action.

- T1 `TestRiskyCallsAreStopped`: `Bash "bash -c \"echo hi\"": exit 0, stderr ""; want exit 2 naming
  guard.shell.nested and the file route` (one line per case, 9 cases).
- T3 `TestTheToolNamesTheShell`: `PowerShell "Write-Output \"$x\"": exit 0, stderr ""; want exit 2 naming
  guard.shell.ps-expanding and the file route`.
- T5 `TestThePersonSwitchesOff`: `off "nested": python -c "print(1)" gives exit 0; want 2` and `off other rules:
  bash -c gives exit 0; want 2`.
- T6 `TestTheAction`: `Action of a Bash event: no action`.
- T7 `TestWindowsCalls`: `Bash "cd /c/work && bash -c \"go test ./...\"": exit 0, stderr ""; want exit 2 naming
  guard.shell.nested and the file route` (4 stopped cases).
- T2 and T4 passed on the stub: a stub that lets every call through cannot fail them. The mutation checks below
  show that they guard the build.

Mutation checks after green, one at a time:

- The tool map gives `powershell` for the `PowerShell` tool: 11 test lines fail (T1, T2, T3, T7; every PowerShell
  call is refused as the old shell).
- Unreadable input fails closed (exit 2): T4 fails (`empty input: exit 2`, `broken input: exit 2`).

## Output

**Built.** `se/internal/guard/shell/`:

- `hook.go`: `Hook(stdin, env)` gives exit code, standard output and standard error; `Action(ev)` builds the
  `action`; `Off(env)` reads the person's switch.
- `cmd/se-shell-hook/main.go`: the program. It reads standard input and the environment, and calls `Hook`.
- `hook_test.go`: T1 to T7.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `GOOS=windows go build ./...` passes. A built hook took
about 2 ms per call here (the recorded PreToolUse event piped in, 100 calls: 0.20 s).

**The settings lines a person adds** (not installed tonight, as the task says). Build the program once per
session, for example in the environment's setup script or by hand:

```
cd se && go build -o "$HOME/.local/bin/se-shell-hook" ./internal/guard/shell/cmd/se-shell-hook
```

Then add to the project's `.claude/settings.json` (or the person's `~/.claude/settings.json`):

```json
{
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash|PowerShell",
       "hooks": [{"type": "command", "command": "\"$HOME/.local/bin/se-shell-hook\"", "timeout": 5}]}
    ]
  }
}
```

To switch rules off, the person adds `"env": {"SE_SHELL_GUARD_OFF": "long-text"}` to the same settings file. On
Windows, the build is `go build -o "$HOME/.local/bin/se-shell-hook.exe" ...` in Git Bash, and the command names the
`.exe`. Without a build step, the command can be `cd "$CLAUDE_PROJECT_DIR/se" && go run
./internal/guard/shell/cmd/se-shell-hook`, but each call then costs the `go run` start (about 60 ms with a warm build cache; the first call compiles).

**Differences from the design input.** None in the decisions.

**Findings for later packages.**

- AB4.1 and PS3: when the process element answers `guard/check` with the shell rules, remove these settings lines.
  The hook and the responder use the same `Rules.Check`, so the verdicts stay the same.
- The guard ids in standard error (`guard.shell.<rule>`) are the names a retro can count, as SH1.1 says.
- The switch `SE_SHELL_GUARD_OFF` is interim. The settings element (`guard.shell.<rule>` settings) replaces it.

## Open

1. **No Windows run (the card's test).** This container is Linux. T7 checks the Windows forms in memory, and
   `GOOS=windows go build` passes. Question for the person: run the cases once in a Windows build session with
   PowerShell 7 and Git Bash? The tool name of the PowerShell tool (`PowerShell`) is from the Claude Code
   documentation, not from a recorded event.
2. **How the program gets onto the build box.** Provisional: a `go build` once per session (setup script). `go run`
   per call works but adds about 60 ms to each tool call with a warm build cache.
   Question: does the person add the build to the cloud environment's setup script?
3. **The pwsh version (H5).** No refusal for an old pwsh in the build sessions. Question: is PowerShell 7.3 or
   newer a given on the person's Windows machine?
