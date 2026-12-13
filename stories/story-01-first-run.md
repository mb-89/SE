---
kind: story
id: Story 1
title: "first run"
---

# Story 1: first run

**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

| You do | SE does |
|---|---|
| Copy the line for your system from SE's README on GitHub |  |
| Run it; it needs only the system's shell and package manager | Fetches itself, installs what is missing, and starts a session with your agent. The agent identifies itself as an SE agent, shows where the documentation is, and asks what to do next |
| Later: run RUNME again, or name a version | Skips what is installed and starts the session. A newer version exists: tells you, and updates only on your yes, or moves to the version you named |
| Start SE on an operating system its release was not tested on | Tests itself there in the background and reports the result, without stopping you |

Assumes: PowerShell and winget on Windows; bash and a package manager on Linux.

## Usage

### Run it
```sh
git clone --branch release https://github.com/<owner>/<repository>.git se && se/RUNME showcase
# expect: installs what is missing, one progress line each
# expect: says "showcase project: <folder>"
# expect: starts your agent with SE on the showcase prompt
```
The same line runs in sh, cmd and PowerShell 7. `RUNME` is one file for all three (C14). Only the README writes the
repository's real address; SE reads it from the clone's remote everywhere else.

### Later: run RUNME again, or name a version
```sh
se/RUNME setup install
# expect: no output for what is installed; one progress line per missing part
# expect: when older parts are found: lists the upgrades and asks "Upgrade? [y/N]"
se/RUNME setup install --version 0.2.0
# expect: says "SE 0.2.0 installed"
```
At a session start, when a newer release exists:
```sh
claude
# expect: the start report says "SE 0.4.0 exists; to move: se/RUNME setup upgrade"
```
SE only tells. The upgrade runs when the person runs it, never the agent.

### Start SE on an operating system its release was not tested on
```sh
se
# expect: says "SE 0.3.0 was not tested on <system>; a self-test runs in the background"
```
