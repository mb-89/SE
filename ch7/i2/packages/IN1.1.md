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

- **One file:** the bootstrap is one file, `RUNME.cmd`, that cmd, PowerShell and sh all run. `RUNME` is a link to
  it, so `se/RUNME` still works in sh. `RUNME.ps1` goes.
- **The line in cmd is `se\RUNME showcase`.** cmd reads `se/RUNME` as the program `se` with a switch `/RUNME`, so
  story 1's line cannot run in cmd as written. PowerShell 7 and sh take `se/RUNME`. The story stays as it is (only
  you change a story); the README shows the cmd form. Open below.
- **Risk taken:** on a Windows clone without symbolic links, `RUNME` becomes a one-line text file. cmd skips it and
  runs `RUNME.cmd`. PowerShell may try to open the text file instead; then the PowerShell line is `se\RUNME.cmd`.
  Only a run on Windows shows which.
- **You run it once on Windows 11:** the line in cmd and in PowerShell 7, on a machine with only winget (Q12 is a
  demonstration). Until then, Windows is "not run" in the output.

## What the package does

It makes RUNME one file for cmd, PowerShell and sh (C14), with the behaviour of today's `RUNME` and `RUNME.ps1`:
install Git and Go through the package manager when missing, build SE from `se/` when the copy has no build, then
hand every word to the `runme` program. All logic after the bootstrap stays in Go.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | One polyglot file `RUNME.cmd`: its first lines are read by sh as a no-op and by cmd as a jump to the batch part; the sh part ends with `exec`, the batch part with `exit /b`. | cmd runs only files with an extension in `PATHEXT`; sh runs any file. One file holds both parts (C14). | A `.ps1` part: PowerShell runs `.cmd` files itself, so a third part adds nothing. Two files with copies: they drift. |
| R2 | `RUNME` is a tracked symbolic link to `RUNME.cmd`. | Linux, macOS and Git Bash keep `se/RUNME`; cmd and PowerShell find `RUNME.cmd` through `PATHEXT`. | Rename the story's command: only the person changes a story. |
| R3 | The batch part does what `RUNME.ps1` does, in batch only: winget for Git and Go, the PATH read again after an install (`reg query` of the user and machine Path), `go build` of `runme` and `se`, then `runme.exe %*` and its exit code. | No PowerShell inside cmd: one shell per run (DEC-U28 applies to SE's own scripts too). | Call `powershell -Command` from the batch part: a nested shell. |
| R4 | The sh part is today's `RUNME`, unchanged in behaviour (apt, `GOTOOLCHAIN=auto`, `-buildvcs=false`). | It works on Ubuntu today. | |
| R5 | The polyglot's lines are plain ASCII with LF line ends, and `.gitattributes` marks `RUNME.cmd` as `eol=lf`. cmd reads LF-only batch files when no label crosses a 512-byte block; the batch part keeps its labels in the first block. | sh breaks on CR; a CRLF file breaks the sh part. | CRLF: the sh part fails on Linux. |
| R6 | `RUNME.ps1` is removed. Its one use in the documents (`powershell -ExecutionPolicy Bypass -File ...`) becomes `se\RUNME`. | One file; no execution-policy step for the person. | Keep it as an alias: two entry points to keep. |
| R7 | Tests: a Go test in `se/` reads `RUNME.cmd` and checks the polyglot's structure (the header, both parts, no CR, the labels in the first 512 bytes). The real suite (`SE_REAL=1`) runs `sh se/RUNME --version` in a fresh temporary copy on Linux. cmd and PowerShell are the person's run on Windows (Q12, F1.d). | No Windows in the container; the structure test catches the faults that break one shell. | Wine: not Windows 11, and not on the host list. |

## Ports and message types

None. RUNME runs before SE exists. No contract row for IN1.1.

## Tests

- R-1 `TestRunmeIsOnePolyglot` (`se/internal/runme/`): the file has the sh header, the batch jump, both endings,
  LF only, and no label after byte 512.
- R-2 `TestRunmeLinkPointsToCmd`: `RUNME` is a symbolic link in Git's index to `RUNME.cmd`.
- R-3 `TestNoPs1Left`: no `RUNME.ps1`, and no document names it.
- R-4 (`SE_REAL=1`, Linux) `TestRunmeBuildsAndHandsOver`: a copy without `bin/` builds and runs `runme --version`
  through `sh RUNME`.
- Windows 11, cmd and PowerShell 7: the person's demonstration (above).

## Open

1. **Story 1's line in cmd.** `se/RUNME showcase` cannot run in cmd. Question for the person: change the story to
   show `se\RUNME showcase` for cmd, or keep it and let the README carry the cmd form?
