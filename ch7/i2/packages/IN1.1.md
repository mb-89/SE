---
id: IN1.1
title: RUNME for every shell
group: IN1
serves: [C14, F1.a, Q12]
in: []
where: [RUNME]
---
# IN1.1 RUNME for every shell

For the person:

- SE's installer becomes one file, `RUNME.cmd`, in place of `RUNME` and `RUNME.ps1`. The same file runs from cmd
  and PowerShell on Windows and from a shell on Linux. What it does stays the same.
- Install lines: on Windows `se\RUNME setup install` in cmd or PowerShell. On Linux `se/RUNME setup install` works
  as before, through a link named `RUNME` that points to the one file. The README's lines change with DOC1.1.
- Choice: one file in three parts, where each shell skips the parts of the others. The Windows part is the
  PowerShell code of today's `RUNME.ps1`. Rejected: a file with no extension, which cmd cannot run.
- Risk taken: I have no Windows machine. The Linux part and the PowerShell part run in the tests here; the cmd part
  is only checked line by line. Your choice: a Windows runner for the first real run, or one run by you.
- Risk taken: a machine whose policy blocks PowerShell scripts may refuse the Windows part. The file then says
  which policy blocks it.

## What the package does

It ports today's two bootstrap scripts into one file, as C14 asks. The file has three parts. The first part is a
cmd section that sh reads as an empty here-document and skips. It starts PowerShell on the same file and stops. The
second part is today's sh script, which ends with `exec`. The third part is today's `RUNME.ps1`, after a marker.
PowerShell reads that part from the file and runs it. Each part installs Git when it is missing, builds SE with Go
when the copy has no build, and runs `runme` with the same arguments. A Git link `RUNME` keeps the Linux line.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | One file `RUNME.cmd`. cmd and PowerShell find it as `RUNME` through their extension search (`PATHEXT`). | cmd runs only a file with an extension it knows. `.cmd` is the one both Windows shells run with no flag. | An extensionless `RUNME`: cmd cannot run it. `RUNME.ps1`: cmd cannot run it, and the execution policy blocks it by default. |
| R2 | The first line is `:<<"::CMD"`. sh reads the cmd section as a here-document to the no-op `:`, up to the line `::CMD`. cmd reads the first line as a label and runs the section. The section ends with `exit /b %errorlevel%`, so cmd never reads further. | A known polyglot form. Each shell ignores what the other runs. The cmd section uses no other label, because cmd mis-reads labels in a file with only LF line ends. | Lines that start with `:;` for sh: every sh line would need the prefix, and the code becomes hard to read. |
| R3 | The cmd section is one call: `powershell -NoProfile -ExecutionPolicy Bypass -Command` with a short expression. The expression reads `%~f0`, takes the text after the marker `#PS-PART`, and runs it with the arguments. | All logic stays shell code (C14), and Windows PowerShell 5.1 ships with Windows 11. `-Command` with text needs no script file, so the default policy does not block it. | Logic in cmd: weak error handling, and it would be a fourth copy. `pwsh`: PowerShell 7 is not on a bare Windows 11; IN1.2 installs it later. |
| R4 | The sh part is today's `RUNME`, unchanged, ending with `exec`. Every line that sh reads ends in LF. `.gitattributes` sets `RUNME.cmd text eol=lf`. | sh fails on a CR at a line end. Git on Windows would write CRLF without the rule. cmd and PowerShell read LF-only files. | Lines that end in ` #` to hide a CR from sh: it works, but every edit must keep it. |
| R5 | The PowerShell part is today's `RUNME.ps1`, with `$here` from the file's path that the cmd part passes in. | Port, not rewrite: the logic is the same. | |
| R6 | `RUNME` becomes a Git link to `RUNME.cmd`. `RUNME.ps1` is removed. | The Linux line stays `se/RUNME …`, and one file holds the logic (C14). On Windows with no link support, Git writes a tiny text file that nothing runs. | No link: the Linux line becomes `sh se/RUNME.cmd …`, and every document must change. |
| R7 | A refusal by an execution policy or by constrained language mode is caught in the cmd part. It prints `RUNME: refused: …; remedy: …` in the form of the other refusals. | Q5 form; a managed machine must get a reason, not a red PowerShell trace. | Let PowerShell print its own error. |
| R8 | Windows 11 itself is not run here. The PowerShell part runs under `pwsh` on Linux with stand-ins. The cmd part is checked line by line against an allowed list. A real Windows run is a finding for the person (Open). | No Windows machine or runner is attached; Windows is debt D1. | Mark the card's test held from the Linux runs. |

## Ports and message types

None. RUNME runs before SE exists, so it uses no hub, no port and no message. It calls the `runme` program with
its arguments.

## Tests

In `se/internal/runme/script_test.go`, on stand-in programs (a fake `apt-get`, `winget`, `git`, `go`, `runme`) on a
PATH of their own; no real install runs. Each can fail:

- U1 The seven sh tests of today (`TestScriptNothingMissing` to `TestScriptAptFails`) run against `RUNME.cmd`,
  both through `sh RUNME.cmd` and through the `RUNME` link.
- U2 `TestShSkipsTheCmdPart`: sh runs no line of the cmd section; the stand-in log has no `powershell` call.
- U3 `TestCmdPartIsAllowed`: the cmd section has only allowed lines and no label but the first line. Allowed are
  `@echo off`, `setlocal`, the PowerShell call, the refusal lines and `exit /b`.
- U4 `TestPowerShellPartBareHost` (needs `pwsh` on PATH): the test reads the PowerShell part as the cmd part
  does. It installs Git and Go through the stand-in `winget`, then runs `runme setup install`.
- U5 `TestPowerShellPartHasBuild` (needs `pwsh`): with `bin/runme.exe` present, it runs it and installs nothing.
- U6 `TestOneFile`: there is no `RUNME.ps1`; `RUNME` is a link to `RUNME.cmd`; `.gitattributes` holds the LF rule.
- U7 `TestArgsPass`: `setup install --x "a b"` reaches `runme` as three arguments in the sh part and in the
  PowerShell part.
- U4 and U5 are skipped when `pwsh` is missing, and the skip names the remedy. The overhaul tier installs `pwsh`
  and fails if it is missing.

## Open

1. **The first real Windows 11 run.** Question for the person: is a GitHub Actions Windows runner for this one
   test acceptable? Else the run waits until you run `se\RUNME setup install` once on a Windows 11 machine.
