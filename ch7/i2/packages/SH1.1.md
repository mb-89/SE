---
id: SH1.1
title: Shell rules
group: SH1
serves: [F51.a, Q3.a]
in: [MSG1.2]
where: [se/internal/process/guards/shell/]
---
# SH1.1 Shell rules

## What the package does

It gives the guard rules of DEC-U28 for one shell call. A shell call is an `action` whose `tool` is the shell
(`bash`, `pwsh` and others) and whose `args` hold the command line. The rules refuse the risky forms of
`ch6/i2/shell-research.md`. Each refusal is a `verdict` with Q5 cause, expectation and remedy; the remedy names the
file route. Plain commands and file runs pass. The process element answers `guard/check`; it calls these rules for a
shell call. That responder is not this package.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The code goes to `se/internal/process/guards/shell/`, not `se/process/guards/shell/`. | All Go code of the module is under `cmd/` and `internal/`. `se/process/` holds process content (skills, the brief: IS1.2, IS1.3), not Go. The path keeps the card's name under `internal/`, so SH1.2's hook (`se/internal/guard/shell/`) imports it. | `se/process/...`: a Go package outside `internal/` that any module could import, beside Markdown. |
| S2 | Input: `msg.Action`. `tool` names the shell; `args` is the command line (one entry, or words joined with a space). A tool that is no shell gives no verdict. | `guard/check` asks an `action` (contracts.json). The harness hook knows the shell tool (Bash or PowerShell) and the line. | A new message type: the contract has one. |
| S3 | Two dialects: bash (`bash`, `sh`, `zsh`, `git-bash`) and PowerShell (`pwsh`, `powershell`). `cmd` is refused as a shell tool. | The research names the two shells of the harness. `cmd.exe` gets the old argument passing (rule 3). | One parser for both: quotes and escapes differ (backslash against backtick). |
| S4 | The line is split into simple commands with the quotes kept, ported from `checks/shell.go` (`split`), with a PowerShell mode (backtick escape, `''` in single quotes, here-strings). | Reuse the old parser that already handles quotes, `$( )` and here-documents. | Regular expressions on the raw line: a `bash -c` inside a quoted argument would be refused. |
| S5 | Eight rules, each a guard id `guard.shell.<rule>`: `nested` (a shell with an inline script: `-c`, `-Command`, `-EncodedCommand`, `/c`, `/k`), `inline-code` (`python -c`, `node -e`, `perl -e` and others with a quoted script), `ps-expanding` (a backtick or `$` inside double quotes in PowerShell), `here-string` (`@"` in PowerShell), `long-text` (a quoted argument with a line break, or a backtick in double quotes in bash), `wrong-shell` (PowerShell syntax in bash, bash habits in PowerShell), `old-shell` (Windows PowerShell 5.1 or `cmd.exe`, or an installed pwsh before 7.3), `unparsed` (a line the parser cannot read). | Rules 1, 2, 3 and 5 of DEC-U28 and each failure case of the research. Rules 4 and 6 are not guards (SE's own code; the brief). | One rule "risky": the person could not switch off or count one form. |
| S6 | Every remedy names the file route: write the script to a file in the session's scratch folder and run it by path (`python -I x.py`, `pwsh -NoProfile -File x.ps1`, `bash x.sh`); long text goes in a file or on standard input. | The card. Reminders alone do not hold; a refusal with the route does. | A remedy per tool only: the agent needs the route each time. |
| S7 | `install/record` gives the installed pwsh version (`fields.components.pwsh`). Under 7.3, every PowerShell call is refused. Default (not provided): no version known, no refusal for it. | Rule 3. The setup installs PowerShell 7; the install record holds the components with their versions. | Run `pwsh --version` from the guard: a process start in a guard (PR1). |
| S8 | `items/changed` is read and checked for its type and version only; the rules take nothing from it. | The PC row asks the reader tests. The shell rules have no use for items (Open 1). | A use made up to fit the test. |
| S9 | Switching a guard off is not here. The `guard/check` responder reads `settings/effective` and lets an action through when its guard is off. | `guard/check` "does": guards as settings. One place decides overrides (F11.d). | A settings reader in every rule set. |

## Ports and message types

Instance `process` of `wiring.yaml`: reader of `install/record` (type `item`) and of `items/changed` (type `item`).
The rules take an `action` and give a `verdict` (the types of `guard/check`).

## Tests

In `se/internal/process/guards/shell/shell_test.go`:

- T1 `TestFailureCasesAreRefused` (card): each failure case of the research, and the field report's one-liner, is
  refused with its rule.
- T2 `TestPlainCommandsPass` (card): plain commands, single-quoted text, `@'...'@`, pipes and `&&` pass.
- T3 `TestFileRunsPass` (card): `python -I x.py`, `pwsh -NoProfile -File x.ps1`, `bash x.sh`, `git commit -F msg.txt`,
  `gh issue create --body-file b.md` pass.
- T4 `TestRemedyNamesTheFileRoute`: every refusal has cause, expectation and remedy; the remedy names the file route.
- T5 `TestVerdictMeetsTheType`: a refusal passes `msg.Verdict.Check` and the kit's `Sends` against the fixture.
- T6 `TestQuotedShellWordsPass`: `git commit -F f` with `"bash -c"` inside a quoted argument is not a nested shell.
- T7 `TestOldPowerShell`: pwsh 7.2 in the install record refuses a PowerShell call; 7.4 and no record do not.
- T8 `TestNotAShell`: an action of tool `git` gives no verdict.
- T9 `TestUnparsableLine`: an open quote is refused, with the file route.

Contract tests (`ch6/i2/verification.md`, SH1.1: `install/record` 3, `items/changed` 3), in `contract_test.go`, as
the instance `process`:

- C1 `install/record` reads the default; C2 reads example "an update is out"; C3 refuses a newer major version.
- C4 `items/changed` reads the default; C5 reads example "a hand edit of F12"; C6 refuses a newer major version.

## Red

The rules were stubs: `Check` gave no verdict, the readers read nothing and refused nothing.

- T1 `TestFailureCasesAreRefused`: one line per case, for example `pwsh -c in pwsh (pwsh): "pwsh -c \"Get-Date\"" gives
  no verdict` (26 cases).
- T2 `TestPlainCommandsPass`, T3 `TestFileRunsPass`, T6 `TestQuotedShellWordsPass`: `bash: "git status" is refused:
  <nil>` (one line per command: no verdict is no pass).
- T5 `TestVerdictMeetsTheType`: `no verdict`.
- T4 passed empty (it skips a case that T1 reports). T7, T8 and T9 were not in the first run; T8 passes on a stub
  that gives nil by design.
- C1 `TestContractInstallReadsTheDefault`: `with the default record a plain call is refused: <nil>`.
- C2 `TestContractInstallReadsTheExample`: `FromInstall: {Pwsh:} <nil>; want pwsh 7.4.6`.
- C3, C6: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- C4 and C5 passed on the stub: a reader that only checks the type has nothing to fail before it is built (S8).

A mutation check after green: with the `nested` rule off, 6 test lines fail; with `inline-code` off, 5; with
`ps-expanding` off, 4.

## Design output

**Built.** `se/internal/process/guards/shell/`:

- `shell.go`: `Rules` (`Pwsh`), `Rules.Check` (an `action` to a `verdict`, nil for a tool that is no shell),
  `FileRoute`, `FromInstall` and `ReadInstallRaw` (reader of `install/record`), `Changed` and `ReadChangedRaw`
  (reader of `items/changed`).
- `lex.go`: `lex`, the split of a line into simple commands in bash or PowerShell mode. Ported from `split` and
  `skipBodies` of `se/internal/checks/shell.go`; the PowerShell mode is new.
- `shell_test.go` (T1 to T9 and `TestTheShellDecides`), `contract_test.go` (C1 to C6, as the instance `process`).
- Fixtures: `item/an-update-is-out.yaml` (the `install/record` example) and
  `item/install-record-of-the-running-binary.yaml` (its default, needed by the fake hub).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

**Differences from the design input.** S5 has eight rules: `unparsed` came with T9, and `old-powershell` became
`old-shell`, because `cmd.exe` has the same old argument passing.

**The rules in short.** Order per simple command: `nested`, `old-shell`, `inline-code`, `here-string`,
`wrong-shell`, `long-text`, `ps-expanding`. The prefixes `env`, `sudo`, `timeout`, `nohup`, `nice`, `exec`,
`command`, `time`, `xargs`, `stdbuf`, `wsl`, the call operator `&` and variable assignments are stripped first.
Shell words inside a quoted argument are text. A bash here-document is the file route and passes; its body is not
read.

**Findings for later packages.**

- The `guard/check` responder (process element): call `Rules.Check` for an action whose tool is a shell; a nil
  verdict means "not a shell call". Switch the guard off per rule through `settings/effective`
  (`guard.shell.<rule>`), as S9 says. The rules do not read settings.
- SH1.2 (the hook): build the `action` with `tool` the shell (`bash` or `pwsh`; `powershell` and `cmd` are refused)
  and `args` the command line as one entry. Git Bash on Windows is `bash`.
- The install package: `install/record` should carry `fields.components.pwsh`. The two fixtures here are a proposal
  of the record's shape; the owner may replace them. The tests here need only `components.pwsh` in the example.
- The old door `checks/guard.go` and these rules both parse shell lines. `lex` is a second parser. A later package
  can make `checks` use `lex`, or the reverse.
- The `ps-expanding` rule is strict as DEC-U28 says: `"$env:TEMP\x"` is refused too. If this costs many false
  refusals, the retro counts them through the guard id.

## Open

1. **`items/changed` has no use in the shell rules (S8).** The verification row asks three reader tests of it. The
   reader checks the type and refuses a newer version; the rules take nothing from it. Question for the person: is
   the row meant for the process element as a whole, or should the shell rules read something from items (for
   example a project's own extra rules)?
2. **The path (S1).** Provisional decision: `se/internal/process/guards/shell/`. Question: is `se/process/` meant
   for Go code? If yes, the package moves and SH1.2 imports it from there.
3. **Where the pwsh version comes from (S7).** Provisional decision: `fields.components.pwsh` of `install/record`.
   Question: does the install record hold the shell version, or must the hook pass it in the action?
4. **The fixtures of `install/record` belong to the install package.** Recorded here so the reader tests can run.
   If the install package records other content under the same names, the merge must keep `components.pwsh` in
   the example.
