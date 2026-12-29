# Draft of a work item: SE holds no code that is made for one system

Decided on 29 December 2026. The code of SE runs on Linux, and holds nothing that is there for another system alone. A side tool may be made for one system. To be built by the next agent, not with the landing.

Counted at `provisional/no-windows` 5bf0118ad, by names and words; nothing was taken out to try it. The lines are of whole files where a file goes, and a guess where only a part goes.

## What stays

- **The call listener** (`tools/call-listener`), a side tool for Windows. The battery builds it for Windows on Linux.
- **The first part of `RUNME.cmd`** (lines 1 to 28), which starts SE from cmd and PowerShell.
- **What SE needs on Linux.** Read so: a call that asks Linux for something is no "code made for one system", for SE cannot run without it. Such are the process above a program (`above_linux.go`, 44 lines: the guard knows by it whose shell this is), the time of a file (`stamp_linux.go`), the lock (`lock_unix.go`), the start of a program that lives on (`detach_unix.go`), the terminal, and the count of the processor for the tests. What goes is the choice: the file for the other system, the stand-in beside it, and the question which system it is. One plain file is left, with no ending `_linux` and no build line.

A side tool is a program below `tools/` with a Go module of its own, which SE does not import and does not need. It says itself on which system it runs. A test holds that: no package of `se/` imports one.

## What goes

| Where | What | Roughly |
| --- | --- | --- |
| `se/internal/io/files` | `long_windows`, `private_windows`, `share_windows`, `stamp_windows`, with `long_other`, `share_other`, `stamp_other`; the branches in `real.go` and `glance.go`; `ModesHold` is always true | 230 lines |
| `se/internal/io/watch` | `real_windows.go`; `real_other.go` becomes the one file | 250 |
| `se/internal/io/programs` | `cmdline_windows`, `detach_windows`, `terminal_windows` and the stand-ins; `WindowsCommandLine` in `cmdline.go`; `.exe` and the search on the PATH in `programs.go` | 250 |
| `se/internal/io/osdoor` | `lock_windows.go`; winget, line ends, drive letters and names in `osdoor.go` and `real.go`; its fake plays one system | 150 |
| `se/internal/io`, `statedir`, `localdoor`, `releases`, `vcs`, `harness`, `browser` | LOCALAPPDATA, `Path` beside `PATH`, `.exe`, the folders for each system | 80 |
| `se/internal/install` | winget and PowerShell 7 in `deps.go`, moving a running program aside in `install.go` | 90 |
| `se/cmd` | the branch for Windows in `se-hub`; the system handed to `statedir.Run` and `ConfigPath` in all three programs | 20 |
| `se/internal/tools`, `testsel`, `work`, `testkit/real` | `.exe` in `launch.go`, `child_windows`, `cpu_windows` and their stand-ins | 90 |
| `RUNME.cmd`, the sh part | the winget and cygpath lines | 15 |
| `tools/prune-branches.ps1` | the PowerShell twin of `prune-branches.sh` | the file |
| Tests | the three `*_windows_test.go` of `osdoor`, `group_windows_test.go`, the cases for Windows in some fifty test files (most in `install/deps_test.go`), and the cases that play Windows in `se/tests/cases` | 700 |

Together about 1,200 lines of code and 700 of tests. `go.mod` loses what only these files use.

**The guard and PowerShell: look before you cut.** `process/guards/shell` and `guards/line` read PowerShell (about 60 places, `pwsh.go`). PowerShell also runs on Linux. So an agent there can start `pwsh -Command "git push --force"`. If the guard forgets how to read it, it must refuse what it cannot read, and never let it pass. First a test that shows this, then take out the rules that are only about writing PowerShell well (`shell.ps-expanding`, `shell.here-string`, `shell.old-shell`). Their ids are never given again.

## The order

1. The requirement and the register say it (`provisional/no-windows-texts`).
2. The call listener starts by its own start file, shown on a Windows machine with no SE. **Until that is shown, nobody removes a part of SE for Windows.**
3. The doors in `se/internal/io`, one package at a time: `watch`, `programs`, `files`, `osdoor`, then the small ones. Each keeps its contract tests; only cases for Windows go.
4. The install, then the three programs.
5. The guard, by itself, with its test first.
6. A check that keeps it so: no file with the ending or the build line of a system, and no question for the system, in `se/`. It names the few places that need one, if any is left.

Each step is a commit that is green by itself.

## Watch out

- **Since 29 December nothing builds SE for Windows,** so the code that goes may be broken already. Do not repair it.
- A comment that tells why something is so because of Windows can belong to code that stays for another reason. The rule against links in tests (chk-101) is one: links stay out of the tests. Keep the rule and write its reason anew.
- Files with CRLF still reach a project on Linux, from other people. What reads them stays (`keep.Cut` and others).
- `release/tested-on` and the warning on a system that nobody tested stay: they are what somebody on another system sees. The comment on the numbers of Windows goes.
- The finding `system.untested` needs the name of the system, so that one question stays.

## Held

1. **What is made for macOS alone goes too:** `terminal_darwin.go` (13 lines), a folder in `localdoor.go` and brew in `RUNME.cmd`. The reason: the decision says no code for one system, except in side tools, and names no system that is spared.
2. **The call listener starts without SE.** It starts on a Windows machine by a start file in its own folder, with no SE installed. How that file works is design work of this item. The hints of the tool, its README and Story 15 now say `se tool call-listener start`, and they change with it.
