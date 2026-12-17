---
id: HUB1.12
title: Install on Windows while the hub runs
group: HUB1
serves: [MS1]
in: [HUB1.10]
where: [se/internal/io/files/real.go, se/internal/io/programs/process.go, se/cmd/se/main.go]
estimate_min: 45
---
# HUB1.12 Install on Windows while the hub runs

Outcome: on Windows, `RUNME setup install` succeeds while the hub daemon runs, and the daemon then runs the new build.

Bottom line: the files door now moves a file that is in use aside (`se.exe.old`, then `.old1` …) and puts the new file
in its place. The daemon follows the path it started from, so HUB1.10's hand-over sees the new build on Windows too.
Not checked on a real Windows machine: there is none here.

## For the person

- **Outcome not reached on the live path: no Windows machine or Windows runner here.** The logic is tested in memory,
  and Linux still hands over as before. Please run the card's test once on your Windows machine (below).
- What changes on Windows: an install while the daemon runs leaves `se.exe.old` next to `se.exe`. The old daemon
  stops within a second (HUB1.10) and starts the new build. The next install replaces the `.old` file.
- Choice: move aside in the files door, for every file in use. Rejected: ask the daemon to stop first, which needs a
  stop request and still fails for a running `se mcp` of an open session.
- Risk: `RUNME setup remove --all` on Windows cannot remove a `.old` file whose program still runs; it stays until
  the next install or a restart.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Write | the installer and every writer of the real files door | `files.Real.Write` → `swap(tmp, full, os.Rename)` | the new bytes | the file in place; a file in use moved to `<name>.old[n]` |
| Program stamp | the daemon, each tick | `hub.Doors.Program` = `programs.StampOf(<path at start>)` | - | size and change time of the file at the start path |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | `swap` tries the rename; on a permission error it renames the old file to `.old`, `.old1` … `.old9` and renames again. | Windows refuses to replace a running program but allows its rename. Linux never takes this path. | A check of the OS name: the error says it. |
| W2 | The daemon stamps the path it started from, not the running image's path now. | After a rename on Windows, the image may report its new name; then no change would show. | `os.Executable` at each tick (HUB1.10's first form). |
| W3 | The path is taken in `hubDoors`, not in a package variable. | The repository refuses package-level variables (`cmd/se/main_test.go`). | - |

## Tests

- S1 `TestSwapPastARunningProgram` (files): a disk in memory where a running file cannot be replaced; the first swap
  moves build A to `se.exe.old`, the second moves build B to `se.exe.old1`, as `.old` still runs.
- S2 `TestSwapWithNothingRunning` (files): a file nobody runs is replaced, with nothing moved aside.
- HUB1.10's tests still pass; live on Linux: daemon A (pid 1366) → daemon B (pid 1495) after an install of another build.
- For the person, on Windows: `RUNME setup install`; start a session; build another copy and install it again; the
  install succeeds, `%USERPROFILE%\.se\bin\se.exe.old` exists, and the next hook reaches the new daemon.

## Red

- S1: `swap: rename se.exe: permission denied, files map[.tmp:build B se.exe:build A]; want se.exe build B and
  se.exe.old build A` (the stub only renamed).

## Design output

### For the person

- **Outcome not reached on the live path** (no Windows here; see above). Built as designed (W1 to W3). Linux:
  unchanged behaviour, checked live.

### Findings

1. No Windows runner exists for SE's tests. → new card: A Windows runner for the install tests

### Decided without a person

- W1 to W3. Sure: medium. The Windows rule (rename yes, replace no) is well known, but not tried here.

### Time

- **Work:** 25 min. **Overhead:** 10 min. **Lost:** 5 min (a package-level variable the repository refuses; a cut
  that left two lines).
