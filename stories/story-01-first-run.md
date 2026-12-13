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
| Later: run the same line again, or name a version | Skips what is installed and starts the session. A newer version exists: tells you, and updates only on your yes, or moves to the version you named |
| Start SE on an operating system its release was not tested on | Tests itself there in the background and reports the result, without stopping you |

Assumes: PowerShell and winget on Windows; bash and a package manager on Linux.

## Usage

### Run it
```sh
curl -fsSL https://raw.githubusercontent.com/mb-89/SE/main/install.sh | sh
# expect: exit 0
# expect: says "SE 0.3.0 installed"
# expect: says "Starting Claude Code with SE"
```
On Windows: `irm https://raw.githubusercontent.com/mb-89/SE/main/install.ps1 | iex`.
The session's start report names SE, its version and the documentation link, and asks what to do next.

### Later: run the same line again, or name a version
```sh
curl -fsSL https://raw.githubusercontent.com/mb-89/SE/main/install.sh | sh
# expect: says "SE 0.3.0 is up to date"
curl -fsSL https://raw.githubusercontent.com/mb-89/SE/main/install.sh | sh -s -- --version 0.2.0
# expect: says "SE 0.2.0 installed"
```
When a newer version exists, the line asks first:
```sh
curl -fsSL https://raw.githubusercontent.com/mb-89/SE/main/install.sh | sh
# expect: asks "SE 0.4.0 exists. Update? [y/N]"
```

### Start SE on an operating system its release was not tested on
```sh
se
# expect: says "SE 0.3.0 was not tested on <system>; a self-test runs in the background"
```
