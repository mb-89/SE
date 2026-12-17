---
id: IN1.1
title: RUNME for every shell
group: IN1
serves: [C14, F1.a, Q12]
in: []
where: [RUNME.cmd]
---
# IN1.1 RUNME for every shell

Bottom line: RUNME is one polyglot file for cmd, PowerShell and sh, with no link. Built and green under the working
name `RUNME.cmd`. Its final name waits for the person's Windows probe.

For the person:

- **The file's name is open** (see "The name question"). I propose `RUNME.cmd`, and story 1's line becomes
  `se/RUNME.cmd showcase`. Only you change a story. The probe on Windows confirms or rejects it.
- **One file:** one polyglot file that cmd, PowerShell and sh all run. No symbolic link. `RUNME` and `RUNME.ps1` go.
- **You run it once on Windows 11:** the line in cmd and in PowerShell 7, on a machine with only winget (Q12 is a
  demonstration). Until then, Windows is "not run" in the output.

## The name question

One file must have one name. A shell finds the file only through that name:

- sh (Linux, macOS, Git Bash) runs a file by its full name. It never adds an extension.
- cmd runs a file only when its extension is in `PATHEXT` (`.cmd`, `.bat`). It adds the extension itself, so
  `se\RUNME` finds `RUNME.cmd`. cmd reads `se/RUNME` as the program `se` with a switch `/RUNME`.
- PowerShell runs a `.cmd` file through cmd. It accepts `/` in a path, and it adds `PATHEXT` extensions too.

| Option | sh | cmd | PowerShell 5 and 7 | `se/RUNME showcase` (story 1) |
|---|---|---|---|---|
| A `RUNME.cmd` (working name) | `se/RUNME.cmd showcase` | `se\RUNME showcase` or `se\RUNME.cmd showcase` | `se/RUNME showcase` or `se/RUNME.cmd showcase` (probe) | Fails in sh and cmd. The line `se/RUNME.cmd showcase` runs in sh, Git Bash and PowerShell; cmd needs `\`. |
| B `RUNME` (no extension) | `se/RUNME showcase` | Fails: no extension, so no batch run | Fails: Windows opens the file with a file association, or asks for a program | Runs in sh only. Windows has no way in, so C14 fails. |
| C `RUNME.bat` | as A, with `.bat` | as A | as A | As A. No gain: `.cmd` is the newer form with the same rules. |

Proposal: **A, `RUNME.cmd`**, and story 1 changes its line to `se/RUNME.cmd showcase`. That one line runs in sh, Git
Bash and PowerShell; cmd alone needs `se\RUNME.cmd showcase`. This is the same cmd caveat as before the bless. B
leaves Windows with no way in. No one-file form keeps `se/RUNME showcase` in both sh and cmd: sh adds no
extension, and cmd runs no file without one.

What the probe must show, for A: PowerShell 5 and 7 run `se/RUNME.cmd showcase` and `se/RUNME showcase`; cmd runs
`se\RUNME showcase`; Git Bash runs `se/RUNME.cmd showcase`; the LF file works in cmd; the exit code reaches
PowerShell's `$LASTEXITCODE`. For B: that cmd and PowerShell really refuse it.

The rename after the probe: `git mv`, the constant `scriptName` in `se/internal/runme/polyglot_test.go`, the line in
`.gitattributes` and the README lines. The test fails until all of them agree.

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

## Interfaces

All ways in come from the person or from an agent that types a command line. RUNME has no NATS subject, no MCP
tool and no HTTP route: it runs before SE exists.

| Way | Who calls | Through what exactly | Request | Answer |
|---|---|---|---|---|
| In: sh | person, agent | `se/RUNME.cmd <words>` or `sh se/RUNME.cmd <words>` (Linux, macOS, Git Bash) | the words, unchanged | runme's stdout, stderr and exit code |
| In: cmd | person | `se\RUNME <words>` or `se\RUNME.cmd <words>` | the words, as `%*` | runme's stdout, stderr and exit code (`exit /b %errorlevel%`) |
| In: PowerShell 5, 7 | person, agent | `se/RUNME.cmd <words>`; PowerShell starts cmd for the file | the words | as cmd; the code in `$LASTEXITCODE` |
| Out: package manager | RUNME | `apt-get install -y -qq git` or `golang-go` (sh); `winget install --exact --silent --accept-package-agreements --accept-source-agreements --id Git.Git` or `GoLang.Go` (batch) | package name or id | exit code; RUNME reads only the first `E:` line of apt |
| Out: registry | batch part | `reg query` of `HKLM\...\Session Manager\Environment` and `HKCU\Environment`, value `Path` | none | the Path values; RUNME adds them to its own PATH |
| Out: Go | RUNME | `go build -buildvcs=false -o <copy>/.build/ ./cmd/runme ./cmd/se` in `se/`, with `GOTOOLCHAIN=auto` | none | `runme` and `se` in `.build/` |
| Out: runme | RUNME | `bin/runme` when the copy has a build, else `.build/runme` (`.exe` on Windows) | every word | its exit code is RUNME's exit code |
| Errors | RUNME to the person | stderr | | `RUNME: installing <Git|Go> (<apt|winget>)`; `RUNME: refused: <name> is missing and there is no <apt|winget> to install it; remedy: install <name>, then run RUNME again` (exit 2); `RUNME: could not install <name> with <apt|winget>...; remedy: ...` (exit 1) |

## Tests

All in `se/internal/runme/`. The file name comes from one constant, `scriptName`.

- R-1 `TestRunmeIsOnePolyglot`: the first line `:<<"::SH"`, then `@echo off`; the line `::SH` ends the batch part
  once; the batch part ends with `exit /b %errorlevel%` and hands `%*` to `runme.exe`; the sh part ends with
  `exec "$bin/runme" "$@"`. LF only, plain ASCII, no `#!` line. Each label that `goto` or `call` names is in the
  first 512 bytes. The batch part has the same progress, refusal and failure lines as the sh part, the winget ids,
  `GOTOOLCHAIN=auto`, `-buildvcs=false` and `reg query`, and does not call PowerShell. The file is executable, and
  `.gitattributes` keeps it at `eol=lf`.
- R-2 withdrawn at bless (it tested the link). R-3 covers "one file".
- R-3 `TestOneRunmeFile`: no other file at the root starts with `RUNME`, and the README names no other RUNME file.
- R-4 (`SE_REAL=1`, Linux) `TestRunmeBuildsAndHandsOver`: a copy with only the RUNME file and `se/`, without a
  build, runs `sh <copy>/RUNME.cmd --help`. Go builds `runme` and `se` into `.build/`, and runme answers the usage.
- The seven old script tests (`TestScript...`, apt stand-ins) now run the sh part of the polyglot. They pass
  unchanged.
- Windows 11, cmd and PowerShell 5 and 7: the person's probe and demonstration (above).

## Red

- R-1, before the file existed: `polyglot_test.go:50: no RUNME file: open ../../../RUNME.cmd: no such file or
  directory`. After `git mv RUNME RUNME.cmd`, with the old content: `polyglot_test.go:50: the first line is not
  ":<<\"::SH\"": "#!/bin/sh"`.
- R-3: `polyglot_test.go:131: a second RUNME file: RUNME` and `... a second RUNME file: RUNME.ps1`.
- The old script tests, after the move: `script_test.go:122: open ../../../RUNME.cmd: no such file or directory`
  (and the same for the six others).
- R-4 saw no red for RUNME: it first ran after the rename, and the sh part keeps today's behaviour. Its first run
  failed on the words, not on RUNME: `se: refused: unknown setup command: -h` (story 1's `setup -h`). R-4 now uses
  `--help`. See the findings.

## Output

Bottom line: done under the working name `RUNME.cmd`. `go test ./...` passes in `se/`, and R-4 passes with
`SE_REAL=1`. Windows is not run.

For the person:

- **The name question comes first.** I propose `RUNME.cmd`, with story 1's line `se/RUNME.cmd showcase`. B
  (`RUNME`) leaves Windows with no way in. The probe decides; the rename is small (see "The name question").
- **What SE does now:** one file, `RUNME.cmd`. sh runs its sh part (today's behaviour). cmd runs its batch part:
  winget for Git and Go, Path read again from the registry, `go build`, then runme with every word.
- **Risk taken:** the batch part has never run. It has no labels, so the LF label fault of cmd cannot hit it. The
  structure test checks the faults that break one shell. The probe and your Windows 11 run are the real tests.

### What was built, where

- `RUNME.cmd` (root): the polyglot. Lines 1 to about 60 are the batch part inside a sh here-document; after the
  line `::SH` comes today's sh script, without its `#!` line. Mode 755.
- `.gitattributes` (new): `/RUNME.cmd text eol=lf`.
- `RUNME` and `RUNME.ps1`: removed (`RUNME` moved to `RUNME.cmd`).
- `se/internal/runme/polyglot_test.go`: R-1, R-3, R-4 and the constant `scriptName`. `script_test.go` reads the
  file through `scriptName`.
- `se/internal/registry/old-tools.yaml`: `RUNME.ps1` is now `dropped`; `RUNME` stays `kept`, with the new reason.
- `README.md`: the install and showcase lines use `se/RUNME.cmd`, and one line gives the cmd form.

### How it differs from the design input

- No link (the bless). R2 and R-2 are withdrawn; R-3 tests "one file" in place of "no `RUNME.ps1`".
- The batch part has no labels at all, not only none after byte 512. Repeated steps (the Path reload) are written
  twice instead of a `call :label`. Reason: a label is the one LF fault of cmd; no label, no fault.
- No `#!` line: cmd would run it as a command and print an error. sh, bash and zsh run a file without `#!` as a
  sh script. A program that starts the file with `execve` (not through a shell) fails; nothing in SE does.
- R-3 is narrower than "no document names `RUNME.ps1`": the chapter records (ch8, changes, prelim) name it as
  history, and `HANDOVER.md`'s script list feeds the registry test. Only the README is checked.
- The Go build's exit code in the batch part is 1 on any failure, not Go's own code. Go uses 1 for build errors.

### Findings for later packages

- Story 1 says "The same line runs in sh, cmd and PowerShell 7". No one-file name makes that true; the story needs
  the person's change after the probe.
- Story 1 names `se/RUNME setup -h`; runme refuses `setup -h` ("unknown setup command"). A package of `RUNME setup`
  should add `-h`.
- `HANDOVER.md` lines on the product still name `RUNME` and `RUNME.ps1`. The integrator updates them with the name.
- PowerShell 5 has no `&&`, so the README's clone line runs only in PowerShell 7 and sh. The README says so.
