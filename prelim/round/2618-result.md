---
id: IN1.2
template: work-item
template_version: 2
kind: port
element: Install
serves: ["IF2.a", "IF2.b", "Q7", "Q2", "IF10"]
where: ["se/internal/install/deps.go (new)", se/internal/install/install.go, se/internal/install/install_test.go, se/internal/install/module.yaml, ".github/workflows/battery.yml (new)"]
refs: ["ch6/i2/packages.yaml: the source of this card", "#2619 IN1.3: later runs, waits for this one", "RUNME.cmd: it brings Git and Go already", "branch provisional/check-noop: the battery of a release"]
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 120
---

# IN1.2 Dependencies from official sources

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-20 | Sweep |  | Moved into the new template |
| v2 | 2026-12-21 | Design |  | The design is written |
| v3 | 2026-12-21 | Fix |  | Each check names its requirement |
| v4 | 2026-12-21 | Fix |  | Serves IF2.b too |
| v5 | 2026-12-27 | Design | agent | Only PowerShell 7 and versions left |
| v6 | 2026-12-27 | Fix | | The opening is written anew. |
| v7 | 2026-12-27 | Build | agent | Built ahead of the yes, on a branch of its own. |

## Overview

**What it is.** The install of SE brings the programs that SE needs, from their official sources.

**What changes for you.**

- On Windows it also brings PowerShell 7, without a question. If that cannot come, SE is installed all the same and says how you get it.
- If yours is too old, SE asks before an update.
- Claude Code stays yours to install; SE says how.

**What you decide.** It is built, but only against an imitated Windows; nobody has tried a real one. Your yes puts it in and closes this issue. Want a try on Windows first? Say so.

Outcome: a clean computer gets every program that SE needs from its official source, and SE names what is left for you.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| O1 | Is it one thing? | yes | | "Install every dependency through winget or apt." |
| O2 | Which checks show it is done? | yes | | a clean machine with your agent gets a session within 5 minutes: `TestCleanUbuntuSession` runs `RUNME setup install` in a fresh `ubuntu:24.04` container with only apt within 5 minutes (Q2, IF2.a), in the battery of a release; `TestCleanWindowsInstallsGitAndPwsh` (IF2.a); `TestCleanLinuxInstallsGitOnly` (IF2.a); `TestDepsAreOfficial` (Q7); `TestReadsOnlySystemName` (IF10); `TestPwshBelowMinimum`: an installed `pwsh` below the minimum gets the upgrade offered, and the upgrade installs only on the person's yes (IF2.b); `TestProbeMissesPathAfterWinget`: when the probe fails after a winget install, the row's fixed path gives the installed version (IF2.a); `TestNoManagerRefuses`: with no winget or apt, setup refuses with its cause and remedy (IF2.a) |
| O3 | Do the run flags follow the criteria? | yes | | Both phases run without a session: OP1 is answered with the yes. Neither is trivial: a new program comes onto the computer of a person, and a real Windows has to show it. |

Bottom line: SE installs Git, Go and PowerShell 7, each from winget or apt, and Claude Code stays yours.

## Design

**What is there already.** `RUNME.cmd` installs what the line `need: git go` in `se.yaml` names, through winget or the package manager of the system. `packages()` in `install.go` lists Git alone. `Package` in `se/internal/io/releases/releases.go` knows the lowest version of Git, 2.43. With no agent on the computer, SE is installed all the same and says so. The table and PowerShell 7 are not built.

**The dependencies.** `deps.go` (new) holds the one table of SE's dependencies, one row per dependency: its name, its winget id, its apt package, its probe, its minimum version and what uses it.

- `git`: winget `Git.Git`, apt `git`; probe `git --version`; minimum 2.43. Every element uses it (SE keeps its state in Git).
- `pwsh`: winget `Microsoft.PowerShell`, no apt package; probe `pwsh --version`; minimum 7.3. The agent's shell on Windows uses it (DEC-U28: PowerShell 7.3 or later).

PowerShell 7 is a dependency on Windows only. On Linux the agent's shell is sh or bash, and Ubuntu's own sources
carry no `pwsh` (Microsoft's repository would be a third source). Go is not in this table: RUNME installs it before
it builds SE, for SE is built on the computer (IN1.1). Both sources are official
(Q7): winget's community source and the distribution's apt sources, the two package managers of IF2.

**The algorithm.** `install.go` keeps its flow and reads the table through three functions of `deps.go`:

1. `deps(os)` gives the rows for the system that `x.OS.Name()` names. `packages()` and `usedBy()` read it.
2. `have(x, d)` gives the installed version: the version that `x.OS.Packages()` lists, else the first `x.y[.z]` in
   the output of the probe through `x.OS.Start`. On Windows a missed probe tries the row's fixed path once
   (`%ProgramFiles%\PowerShell\7\pwsh.exe`): winget does not change the PATH of the running process.
3. `want(x, d)` gives the version to reach: the answer of `x.Releases.Package(name)`, else the row's minimum when
   the release source does not name the dependency (`sio.ErrNotFound`).

A missing dependency is installed by its package id, with no version pin: `Microsoft.PowerShell` on winget,
`git` on apt. A winget version must match a release exactly, and apt needs the distribution's full version string.
After the install, `have` runs again. A version below the minimum fails with the cause and the remedy
`winget upgrade --id <id>` or `sudo apt install --only-upgrade <package>`. An installed version below `want` is an
upgrade that waits for the person's yes, as today (F1.c, IN1.3). The lock records the version that `have` found,
with the source `winget` or `apt`.

**The checks (O2).** Each check is tied to its 6.5 unit:

- `TestDepsAreOfficial` (Q7): every row names only a winget id or an apt package, and nothing else installs.
- `TestCleanWindowsInstallsGitAndPwsh` (IF2.a, through F1.d): the fake OS `windows` with nothing installed runs
  `winget install --id Git.Git` and `winget install --id Microsoft.PowerShell` in `setup`; the lock holds both, source winget.
- `TestCleanLinuxInstallsGitOnly` (IF2.a): the fake OS `linux` runs `apt install -y git` and never `pwsh`.
- `TestPwshBelowMinimum` (IF2.b, F1.c): `pwsh` answers 7.2; the report offers the upgrade and installs it on yes only.
- `TestProbeMissesPathAfterWinget` (D3 trap 1): the probe fails after the install; the fixed path answers 7.4.
- `TestNoManagerRefuses` (IF2): with no winget or apt, setup refuses with C44's cause and remedy.
- `TestReadsOnlySystemName` (IF10): the fake OS counts its calls; `deps.go` reads only `Name`, the package list and
  the probes.
- `TestCleanUbuntuSession` (Q2, timed, release tier): in a fresh `ubuntu:24.04` container with only apt, `RUNME
  setup install` finishes within 5 minutes. A stand-in named `claude` answers there for the agent. It is a time measurement (RULES: time measurements only at overhauls and
  releases). So `se test` skips it, and the battery of a release runs it: a step in `battery.yml`, which comes with `provisional/check-noop`. Until then an agent runs it by hand before a release.

The harness (Claude Code) is not in the table (OP1). The answer "no harness found" names its install line on Windows, and Anthropic's page for the install on Linux.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| D1 | Are all interfaces named? | yes | | The OS door `sio.OS` (`se/internal/io/io.go`, C44): `Name`, `Packages`, `Start`, `Install`. The release source `sio.Releases.Package` (C22). The port `install/record` (`se/internal/install/module.yaml`): the lock gains a `pwsh` component row. |
| D2 | Does it change a contract? | no | | No. The lock's component rows keep their shape; the OS door and the release source keep their methods. |
| D3 | Which traps could sink the implementation? | yes | | 1. winget does not change the PATH of the running process: the probe tries the row's fixed path. 2. apt and winget pins need exact versions: no pin, a minimum check after the install. 3. The fake OS answers `Start` only for taught programs: `have` reads `Packages` first, so the existing tests keep their meaning. 4. The 5 minutes include the install of Go and the first build of SE. The bound needs a real clean machine: a container for Linux; Windows only through F1.d. 5. RUNME runs before `setup` and brings Git itself: `have` finds it then, and nothing is installed twice. |
| D4 | Will the implementation be trivial? | no | | The PATH trap needs a real Windows check. |
| D5 | Can the implementation run in an API session? | yes | | Nothing is needed from the person but the answer to OP1. |
| D7 | Does the module state only things about itself? | yes | | `deps.go` states its table of dependencies; `install.go` of the same module reads it for the install, the list and the removal. It writes into no other module: the OS door and the release source stay as they are. |

### For the builder

- CH1: `setup` brings PowerShell 7, and only on Windows. Instead of: The line `need:` of `se.yaml` names it for RUNME. Why: RUNME knows no program that only one system needs.
- CH2: A missing program is installed without a question, and an old one is changed only after a yes. Instead of: A question for each. Why: F1.c and IF2.b say so, and RUNME does the same for Git and Go.
- OP1, the detail: does the install of SE also bring Claude Code, when a computer has none? The proposal is no: SE installs all else that it needs, leaves Claude Code to the person, and names the command for it. Claude Code needs the person's account and sign-in, so a person has to act there in any case. Putting an agent on their computer is their choice.
- OP1, the requirement: F1.a says that the install "also starts a session with the person's agent". It is read so: the agent is there already.
- OP1, with a no: the test "a clean machine gets a session" needs an agent, so the timed test starts with one on the machine.
- OP1, with a yes: SE installs Claude Code from its official source when it finds no agent.
- OP1 counts for #2619 (later runs of the install) too. With a no, the agent that builds this says there too that Claude Code is the person's to install.
- Today: the person runs `RUNME` on a new computer. It installs Git and Go when they are missing, without a question; then SE is built and installed. On Windows, SE and the agent need PowerShell 7: nobody installs it, and nothing says that it is missing. SE knows a lowest version only for Git, and none for PowerShell.
- After: on Windows the install brings PowerShell 7 too, from Microsoft through winget. SE looks at the versions of Git and PowerShell 7. One that is too old is named, and it changes only after the person's yes.
- An example of the output on a new Windows computer (the "harness" is the program of the agent): `installing PowerShell 7: winget install --id Microsoft.PowerShell`, then `SE 7.4.0 installed; no harness found: install Claude Code (winget install Anthropic.ClaudeCode), then run RUNME setup install again`.
- Out of the front matter, for the tool reads neither: group IN1, in IN1.1.
- Version v1 (2026-12-20) in full: Moved into the work item template (RUN3).
- Version v2 (2026-12-21) in full: The Design chapter of IN1.2 is written: a table of dependencies in deps.go, with Git everywhere and PowerShell 7 on Windows, from winget or apt.
- Version v3 (2026-12-21) in full: O2 ties each check to its 6.5 verification sentence, or writes a new one.
- Version v4 (2026-12-21) in full: TR1 back-fill: serves IF2.b; O2 ties each test to IF2.a or IF2.b.
- Version v5 (2026-12-27) in full: The one question stands at the top. RUNME brings Git and Go since then, so only PowerShell 7 on Windows and the check of the versions are left. The timed test on a clean machine runs with the battery of a release.
- No check on a real Windows is planned, and Windows is what changes: the tests use a stand-in for the system. O3 and D4 say that a real one has to show it. The builder names who does that, and when.
- The removal of SE reads the same table. PowerShell 7 that the install brought would then go with SE, also when the person uses it for other things by now. Look at `removePackage`, and ask before it goes.

### Choices

None.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
|---|---|---|---|---|---|---|
| OP1 | Does the install also bring Claude Code? | Without an agent, SE is installed but starts no session. | decision | `no`: SE tells you how, you install it, then run the install again; or `yes`: SE installs it, and you only sign in | No: you must sign in yourself anyway. | Built as `no`, ahead of the yes |

Bottom line: one table names Git and PowerShell 7 with their sources and lowest versions, and SE checks the version after the install.

## Implementation

**What it is.** The install of SE brings the programs that SE needs, from their official sources.

**What changes for you.**

- On Windows it also brings PowerShell 7, without a question. If that cannot come, SE is installed all the same and says how you get it.
- If yours is too old, SE asks before an update.
- Claude Code stays yours to install; SE says how.

**What you decide.** It is built, but only against an imitated Windows; nobody has tried a real one. Your yes puts it in and closes this issue. Want a try on Windows first? Say so.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | `RUNME setup install` reaches it, only in tests with a stand-in for the system. |

**What was checked.**

- 84 tests by impact: 82 passed, 2 not run (they need the real system).
- A second agent read the code against the text, Microsoft's pages and the source of winget, and broke the code in 12 places. Four repairs came from it.
- Seen red first: the four repairs after the reader. The first tests came together with the code.
- Not run: a real Windows, a real winget or apt, and the timed test `TestCleanUbuntuSession`, which is not built (DV2).

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | Only a lack of Git stops the install. Without PowerShell 7, SE is installed or updated and warns, with Microsoft's page. The Design lets a missing winget refuse, and a too old version fail. | On a Windows with Git and no winget, such as a server, SE could be installed until now. With the Design as it stands, no install and no update would work there any more. SE itself starts no PowerShell 7. |
| DV2 | `TestCleanUbuntuSession` is not built. | It downloads and installs programs, and this build was not to do that. It needs an issue of its own; the battery of a release exists now. |
| DV3 | PowerShell 7 is also looked for where Windows links the programs of its new packages, and the newest one found counts. The Design has one fixed path, tried when the PATH has none. | winget does not put it into that path any more. And an old one on the PATH would hide the new one after each yes. |
| DV4 | The stand-in for the system has a list of what its package manager offers. | Without a version in the call, the stand-in did not know what comes. |
| DV5 | A removal of all of SE with `--yes` keeps PowerShell 7 and names the command that removes it. | Nobody can be asked then, and other programs can use it. |

**Sentences of the text that the build shows as not quite true.**

- "the row's fixed path (`%ProgramFiles%\PowerShell\7\pwsh.exe`)": out of date. "Beginning with the winget package for PowerShell 7.6.0, winget installs the MSIX package by default", and from 7.7.0 "there is no MSI package available". So says Microsoft's page "Install PowerShell 7 on Windows" (learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows, of 22 September 2026). It does not name the new path. SE looks in `%LOCALAPPDATA%\Microsoft\WindowsApps`, where Windows keeps such links.
- "On Windows, SE and the agent need PowerShell 7": too strong. Claude Code falls back to the old Windows PowerShell, and can use the bash of Git (code.claude.com/docs/en/tools-reference). The rules of SE want 7.3 or later, so the guard refuses the old one.
- "with no winget or apt, setup refuses": true only when Git is missing, see DV1.
- "A version below the minimum fails with the cause and the remedy": true for Git, and for `RUNME setup install pwsh`. Else it is a warning.
- "`sudo apt install --only-upgrade <package>`": it helps only when the distribution has a newer Git. An old distribution has none.
- "changed only after a yes": `RUNME setup install pwsh` updates an old one without a further question, and `RUNME setup remove pwsh` removes it so. The person names it there. For Git it was so before.
- "`deps.go` reads only `Name`, the package list and the probes": and two variables of Windows, for the paths.
- The example of the output: the real line is `SE 7.4.0 installed; no harness found: SE is not registered in an agent (install Claude Code: winget install Anthropic.ClaudeCode, and open a new terminal; or Copilot; then run RUNME setup install again)`.
- "`battery.yml`, which comes with `provisional/check-noop`": the file is there now.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### For the builder

- A try on a real Windows shows four things: winget brings PowerShell 7 in the first run; SE finds it in the same window; an old one is updated after a yes; the removal asks. The person or whoever has a Windows computer does it, before or after the yes. Nobody is named yet.
- When the link of PowerShell 7 is turned off in Windows ("App execution aliases"), SE warns at each install that it does not find it.
- With `SE_HUB_DIR`, a trial SE beside the real one, PowerShell 7 still comes onto the real computer.
- Microsoft advises `--source winget` for the call of winget. RUNME has it, the door to the system in SE has not. It did not have it before, and the Design leaves the door as it is.
- `Package` in `releases.go` still knows Git alone. The lowest version of PowerShell 7 stands in the table.
- The guard can read the version of PowerShell 7 from the record of the installation, once #2678 writes it there. It expects a text, and the record holds a version with its source.
- For #2619: OP1 is built as `no`.

Bottom line: one table names Git and PowerShell 7, both come from winget or apt, and only a lack of Git stops SE.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: the table, the removal, four repairs. Overhead: the vendor's pages, a stand-in that knew no newest version. Lost: a helper with a name that a test had already. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 high. DV3 medium: no real Windows has shown the path. DV4 high. DV5 high. |
| F3 | Was the autonomy right for this package? |  | Yes for the code. A real Windows has to show the rest. |
| F4 | What went badly, each with its moment in the log? |  | The first build followed the Design, and took the update of SE away from a Windows without winget. A second reader found it. |
| F5 | What took the longest, and why? |  | The tests, on a machine that two builds share. |
| F6 | Which tool did you wish for, and where does it belong? |  | A Windows machine in the battery that installs SE from nothing. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The Design wrote down a path from memory. A page of the vendor next to each such fact stops that. |
| F8 | Start, stop, keep, more, less. |  | Keep: a reader who asks what worked before and does not any more. |
| F9 | Anything else? |  | None. |

Bottom line: the table is small; what a real Windows does is still to be seen.
