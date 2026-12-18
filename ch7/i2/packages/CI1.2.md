---
id: CI1.2
title: Windows program names in the installation
group: CI1
kind: fix
in: [CI1.1]
where: [se/internal/io/programs/, se/internal/install/, se/internal/agent/plugin/]
estimate_min: 60
---
# CI1.2 Windows program names in the installation

Outcome: on Windows, the installation holds `bin/se.exe` and `bin/se-hook.exe`, and the hub starts from the
installation.

Bottom line: the programs door gives a program's file name (`File`: `se.exe` on Windows). The installation, the
lock, the plugin's MCP command and its hook commands take the names from it. The Windows job now starts the hub
from the installation.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `sio.Programs.File(name)` gives the file name; `programs.Exe(goos)` the suffix. The real door reads the system; the fake has `GOOS`. | The card: "through the programs door", one function. | The OS door's `Name()`: the programs door already knows the program files (`OnPath` tries `.exe`). |
| D2 | `install.Program(x, name)` gives `bin/<file>`; the lock, the files and the release source use it. | Each place that names an installed program gets the name from one function. | |
| D3 | The plugin gets `Exe`; `Hooks` adds it to each `{install}/bin/<name>` of a hook command, and the MCP command gets it too. | Claude Code then starts the exact file on Windows. | New `{exe}` words in each module.yaml: more places to keep in step. |

## Red

- The CI1.1 Windows job before: `TestExecutable` found no `bin/se`, and `TestRealInstallOverRunningHub` gave "no hub
  after se status".

## Design output

### For the person

- On Windows, SE installs `se.exe` and `se-hook.exe`, and the plugin starts them by those names.

### What was built

- `se/internal/io/io.go`, `se/internal/io/programs/programs.go`: `File`, `Exe`, and the fake's `GOOS`.
- `se/internal/install/install.go`: `Program`, `programNames`, and `binaries(x)` as a map of path to name.
- `se/internal/install/harness.go`, `se/internal/agent/plugin/plugin.go`: the plugin's `Exe`.
- Tests: `TestWindowsProgramNames` (the fake on Windows: files, lock, MCP command, hook commands);
  `TestExecutable` checks on Windows that each program is there under its name, because Windows has no mode bits.

### Differences from the design input

- None.

### Findings

- None.

### Decided without a person

- D1 to D3.

### Live check

- The CI1.1 Windows job on 79bf1cfe: `se/internal/install` ok, and `TestRealInstallOverRunningHub` ok (the hub
  starts from the installation and hands over). The job stays red only for `TestFakeTool` (CI1.4).

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
