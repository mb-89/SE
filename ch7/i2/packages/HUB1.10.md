---
id: HUB1.10
title: The hub daemon follows a new install
group: HUB1
serves: [MS1]
in: [HUB1.4, AB1.5, MS1.4]
where: [se/internal/hub/program.go, se/internal/hub/daemon.go, se/cmd/se/main.go, se/internal/io/programs/process.go]
estimate_min: 45
---
# HUB1.10 The hub daemon follows a new install

Outcome: after `se setup install` or `se setup remove --all`, no hub daemon of the old program keeps running.

Bottom line: the daemon checks its own program file each tick (at most each second). A new file stops it, and it
starts the new build in its place. A removed file stops it. Seen live: a reinstall gave a new daemon of the new build
within 3 s, and the next hook reached it.

## For the person

- After `RUNME setup install` of another build, you do nothing: the old daemon hands over to the new one by itself.
  The `pkill` step from MS1.4 is no longer needed.
- After `RUNME setup remove --all`, the daemon stops within a second.
- Choice: the daemon watches its program file. Rejected: the installer stops the daemon, because it would need the
  daemon's process ID and a stop request, and a build copied by hand would still keep the old daemon.
- Risk: none seen on Linux. On Windows a running program file cannot be replaced, so the install there may fail while
  the daemon runs (finding 1).

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Program stamp | the daemon, each tick | Go: `hub.Doors.Program func() string` (real: `programs.Process.Stamp`) | - | "size change-time" of the program file; "" when it is gone |
| End of the daemon | `hub.Serve` | return value | - | `hub.ErrReplaced` for a new file; `nil` for a removed one |
| Hand-over | `se hub` (`cmd/se` `serveHub`) | `programs.Process.Detached(<program>, ["hub"], env)` | - | the new build's daemon, started after the old one freed its lock |

No new NATS subject, no MCP tool, no HTTP route. The local door keeps the port of `hook.json`, so the plugin's HTTP
hooks reach the new daemon.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The stamp is the file's size and change time, checked at each tick of the idle loop. | Cheap (one `stat`); every install writes a new file. | A hash of the file: 40 MB read each second. A file watcher: one more door and goroutine. |
| D2 | A changed stamp ends `Serve` with `ErrReplaced`; `se hub` then starts the same path again, detached. | `Serve` frees the lock and the port before it returns, so the new daemon can take them. The path now holds the new build. | The new daemon kills the old one: a process kill across builds. |
| D3 | A missing file ends `Serve` with no error and starts nothing. | `remove --all` removed SE; nothing should run. | Keep running until idle: the MS1.4 finding. |
| D4 | No stamp at the start (no file, or no door) means the daemon does not follow its program. | A test daemon or an odd start must not stop at once. | Stop at once: a daemon that never runs. |

## Tests

- P1 `TestTheDaemonFollowsItsProgram` (hub): same stamp goes on; a new stamp stops with `ErrReplaced`; an empty stamp
  stops with no error; no door and no first stamp go on.
- P2 `TestStampOfTheRunningProgram` (programs): the stamp of the test program is not empty and stays the same.

## Red

- P1: `replaced program: stop false, <nil>; want a stop with ErrReplaced` and `removed program: stop false, <nil>;
  want a stop with no error` (the watch was a stub that never stops).

## Design output

### For the person

- **Outcome reached on the live path.** Daemon A (pid 32765) ran from `~/.se/bin/se`. A build B (`-ldflags=-s`)
  installed with `runme setup install` ("replaced bin/se, bin/se-hook"). 3 s later the daemon was pid 510, its program
  file not deleted, and `~/.se/bin/se` equal to build B. A hook through `se-hook` got its answer. After
  `setup remove --all`, no daemon ran 3 s later.
- Built as designed (D1 to D4).

### What was built

- `se/internal/hub/program.go`: `ErrReplaced`, `programWatch` (`newProgramWatch`, `check`).
- `se/internal/hub/daemon.go`: the idle loop calls `check` each tick. `real.go`: `Doors.Program`.
- `se/internal/io/programs/process.go`: `Process.Stamp`.
- `se/cmd/se/main.go`: `hubDoors` sets `Program`; `serveHub` starts the new build on `ErrReplaced`; `self`.

### Differences from the design input

- No design input was written before the build (the card was clear); this file holds both.

### Findings

1. Windows locks a running program file, so `setup install` cannot replace `se.exe` while the daemon runs.
   → new card: Install on Windows while the hub runs
2. The MCP server `se mcp` of a running session is still the old build after an install. It ends with the session.
   → no issue: a new session starts the new build; the hooks already reach the new daemon.

### Decided without a person

- D1 to D4. Sure: high. They are the smallest change that meets the card's test.

### Time

- **Work:** 25 min (watch, door, hand-over, tests, live check).
- **Overhead:** 10 min (reading the daemon, full test run, this file).
- **Lost:** 3 min (an empty test file from a slip in the shell).
