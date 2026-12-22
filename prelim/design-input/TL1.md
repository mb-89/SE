---
id: TL1
title: Side tools callable as se tool
status: preliminary
element: Installation (serves the side tools)
serves: [F62, Q17]
in: []
review: SE agent
---
# TL1 Side tools callable as `se tool`

## Bottom line

`se tool <name>` runs a side tool from any folder. On the first call it builds the tool from its source.
It caches the binary in the installation, and runs it without an SE session or agent. It says plainly where a tool does
not run. A side tool does one thing, is called directly, and nothing depends on it (5.5).

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Each side tool is a folder `tools/<name>/` with its own Go module and a `tool.yaml`: name, one-line purpose, systems (`windows`, `linux`), entry package | Source only, one folder per tool (F62.c); one data language (C10) | One shared module for all tools: a tool's dependencies would reach SE |
| D2 | First call: `go build -trimpath` into the installation's tool cache, keyed by the hash of the tool's folder; a changed source rebuilds once | Built on its first call (F62.c); Go is already installed by RUNME | Ship binaries: the repository holds no binary |
| D3 | `se tool` with no name lists the tools with their purpose and systems. On a system the tool does not declare, it says which systems it runs on and why (Q5) | F62.d | Fail with a build error |
| D4 | `se tool` needs no hub, no project and no session: it is a thin launcher in the `se` binary | Standalone (F62.b); side tools depend only on infrastructure | Route through the daemon |

## Open points

1. **The Python board scripts in `tools/`.** Problem: `tools/` holds today's board scripts, which go when the board
   goes (HANDOVER). Risk: low. Confidence: high. Proposal: side tools take `tools/<name>/` folders with a
   `tool.yaml`; `se tool` ignores folders without one; the scripts leave as they are ported or dropped.
2. **Build time on first call.** Proposal: report progress (Q15) when a build takes over a second.

## What this package covers

Declared: `se tool [<name>] [args]`, `tool.yaml` (template `tool/1`). Reused: the files port (cache inside the
installation), the programs port (to run `go build` and the tool).

## Settled inputs

F62 (a to d), Q17, C10, 5.5 side-tool definition; RUNME already installs Go (`RUNME` line 33).

## Story

On a Windows laptop the person types `se tool call-listener start` in a terminal outside any project. The first call
builds the tool in a few seconds and starts it. On Linux the same command says the call listener runs on Windows only,
because it uses Windows audio devices.

## Example

```
$ se tool
call-listener  Windows  carry both sides of a call into one recording device for dictation
undo           Windows, Linux  go one step back in this repository (local only, never pushes)

$ se tool call-listener start      # on Linux
call-listener runs on Windows only.
  why: it records Windows audio endpoints (WASAPI); Linux has no such devices for it.
```

## Goals and non-goals

- G1: a tool runs from a folder outside any project, with no hub running.
- G2: a second call does not rebuild; a changed source rebuilds once.
- G3: on an undeclared system the tool is not built and the answer names its systems and why.
- Non-goals: any one tool (TL2, UN1); tool updates beyond rebuild on change.

## How

`se/internal/tools/` (launcher, cache, `tool.yaml` reader); `se/cmd/se` routes `se tool`.

## Test plan

G1 to G3 with a tiny sample tool in the test data, the fake programs port answering `go build`, and the fake OS door
naming the system.

## Builds on

- Nothing in the earlier code; new work.

## Sources

F62, Q15, Q17, C10, 5.5 black boxes (side tools), `RUNME`.
