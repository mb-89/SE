---
kind: story
id: Story 1
title: "first run"
traces: [Efficiency, Guidance]
---

# Story 1: first run

**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

| You do | SE does |
|---|---|
| Copy the line for your system from SE's README on GitHub |  |
| Run it; it needs only the system's shell and package manager | Fetches itself, installs what is missing, and starts a session with your agent. The status bar shows that SE is there, says what comes next, and has a link to the help |
| Later: run RUNME again, or name a version | Skips what is installed and starts the session. A newer version exists: the agent takes it between two pieces of work and tells you, or moves to the version you named |

Assumes: bash and a package manager on Linux.

Changed on 29 December 2026. Before: "PowerShell and winget on Windows; bash and a package manager on Linux".

Changed on 28 December 2026, the row of a newer version. Before: "tells you, and updates only on your yes, or moves to the version you named".

## Usage

### Run it; it needs only the system's shell and package manager
```shell
git clone --branch release https://github.com/<owner>/<repository>.git se && se/RUNME showcase
# expect: installs what is missing, one progress line each
# expect: says "showcase project: <folder>"
# expect: starts your agent with SE on the showcase prompt
```
The line runs in sh. Only the README writes the repository's real address; SE reads it from the clone's remote everywhere else.

Changed on 29 December 2026. Before: "The same line runs in sh, cmd and PowerShell 7. `RUNME` is one file for all three (C14)".

### Later: run RUNME again, or name a version
```shell
se/RUNME setup install
# expect: no output for what is installed; one progress line per missing part
# expect: when older parts are found: lists the upgrades and asks "Upgrade? [y/N]"
se/RUNME setup install --version 0.2.0
# expect: says "SE 0.2.0 installed"
se/RUNME setup -h
# expect: prints the help of setup and its commands
```
When a newer version exists:
```session
# expect: the status bar shows "SE 0*"; a click lists what is new
> please update SE
# expect: SE builds and installs the new version, and this session works with it; the star goes
```
SE tells, and the agent takes it by itself; you can ask for it, too. The agent runs `se update`, which calls the RUNME that installed SE. In a shell,
`se/RUNME update` does the same, and `se/RUNME update --dry-run` only says what is new. New is what the clone's branch has:
the clone of a release looks at the releases. In a cloud session SE has a clone of its own for this, on main.

Changed on 28 December 2026. Before: "SE only tells, until the person asks. Then the agent runs `se update`".
