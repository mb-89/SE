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

- **The file's name is open.** One file, no link: which name lets every shell run it? See "The name question".
  The probe on Windows answers it. The working name is `RUNME.cmd`; the rename is a one-line change.
- **One file:** the bootstrap is one polyglot file that cmd, PowerShell and sh all run. No symbolic link.
  `RUNME` and `RUNME.ps1` go.
- **You run it once on Windows 11:** the line in cmd and in PowerShell 7, on a machine with only winget (Q12 is a
  demonstration). Until then, Windows is "not run" in the output.

## Changes at bless

The person blessed the design input with one change: no symbolic link. "Can't we have just one file that's executed
by everybody? That was the idea, not having a symlink." Applied:

- R2 (`RUNME` as a tracked link to `RUNME.cmd`) is withdrawn, and so is its test R-2.
- The file's name, and the line each shell types, is now an open question for the person. A probe on Windows
  (cmd, PowerShell 5 and 7, Git Bash) answers it. The build uses the working name `RUNME.cmd`.

## What the package does

It makes RUNME one file for cmd, PowerShell and sh (C14), with the behaviour of today's `RUNME` and `RUNME.ps1`:
install Git and Go through the package manager when missing, build SE from `se/` when the copy has no build, then
hand every word to the `runme` program. All logic after the bootstrap stays in Go.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | One polyglot file `RUNME.cmd`: its first lines are read by sh as a no-op and by cmd as a jump to the batch part; the sh part ends with `exec`, the batch part with `exit /b`. | cmd runs only files with an extension in `PATHEXT`; sh runs any file. One file holds both parts (C14). | A `.ps1` part: PowerShell runs `.cmd` files itself, so a third part adds nothing. Two files with copies: they drift. |
| R2 | Withdrawn at bless: no symbolic link. The one file is the only RUNME. Its name is the open question below. | The person: one file that everybody runs. | A link `RUNME` to `RUNME.cmd`. |
| R3 | The batch part does what `RUNME.ps1` does, in batch only: winget for Git and Go, the PATH read again after an install (`reg query` of the user and machine Path), `go build` of `runme` and `se`, then `runme.exe %*` and its exit code. | No PowerShell inside cmd: one shell per run (DEC-U28 applies to SE's own scripts too). | Call `powershell -Command` from the batch part: a nested shell. |
| R4 | The sh part is today's `RUNME`, unchanged in behaviour (apt, `GOTOOLCHAIN=auto`, `-buildvcs=false`). | It works on Ubuntu today. | |
| R5 | The polyglot's lines are plain ASCII with LF line ends, and `.gitattributes` marks `RUNME.cmd` as `eol=lf`. cmd reads LF-only batch files when no label crosses a 512-byte block; the batch part keeps its labels in the first block. | sh breaks on CR; a CRLF file breaks the sh part. | CRLF: the sh part fails on Linux. |
| R6 | `RUNME.ps1` is removed. Its one use in the documents (`powershell -ExecutionPolicy Bypass -File ...`) becomes `se\RUNME`. | One file; no execution-policy step for the person. | Keep it as an alias: two entry points to keep. |
| R7 | Tests: a Go test in `se/` reads `RUNME.cmd` and checks the polyglot's structure (the header, both parts, no CR, the labels in the first 512 bytes). The real suite (`SE_REAL=1`) runs the polyglot with sh in a fresh temporary copy on Linux. cmd and PowerShell are the person's run on Windows (Q12, F1.d). | No Windows in the container; the structure test catches the faults that break one shell. | Wine: not Windows 11, and not on the host list. |
| R8 | Open since the bless: the line of story 1 depends on the file's name. Without the link, `se/RUNME showcase` reaches no file in sh while the file is `RUNME.cmd`. | See "The name question". | |

## Ports and message types

None. RUNME runs before SE exists. No contract row for IN1.1.

## Tests

- R-1 `TestRunmeIsOnePolyglot` (`se/internal/runme/`): the file has the sh header, the batch jump, both endings,
  LF only, and no label after byte 512.
- R-2 withdrawn at bless (it tested the link). In its place, R-3 checks that the polyglot is the only RUNME file.
- R-3 `TestOneRunmeFile`: the polyglot is the only RUNME file at the root, and the README names no other.
- R-4 (`SE_REAL=1`, Linux) `TestRunmeBuildsAndHandsOver`: a copy without `bin/` builds and runs `runme --version`
  through `sh RUNME`.
- Windows 11, cmd and PowerShell 7: the person's demonstration (above).

