---
id: TL2
title: Call listener as a side tool
status: preliminary
element: Call listener (side tool)
serves: [F60, IF8, F62]
in: [TL1]
review: person
---
# TL2 Call listener as a side tool

## Bottom line

The person's finished call listener (Go, Windows, no admin rights, a Stereo Mix bridge) moves into
`tools/call-listener/` as it is, gets a `tool.yaml`, and is called as `se tool call-listener`. It is the purest side
tool: it tees call audio and does nothing else.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Take the source as it is (`cmd/call-listener`, `internal/{bridge,mixer,route,tray,winaudio}`, `vscode/`); no redesign | It passed a real Teams test and its own tests; F60 describes it | Rewrite inside the `se` module |
| D2 | `tool.yaml` declares `windows` only; its pure parts (mixer, route) keep their unit tests, which run on Linux too | F62.d; tests that need no Windows run everywhere (C6) | Mark the whole tool untestable off Windows |
| D3 | The VS Code extension stays in the tool's folder as `extension.js` (renamed back from the mail-safe `.txt`) and is not installed by SE | A side tool must not depend on SE or an editor; the person installs it if wanted | SE installs the extension |
| D4 | The tool's own `go.mod` stays, with its Go version lowered to the one SE pins if it builds there | One toolchain on the machine | Keep a Go version newer than SE's |

## Open points

1. **Device names in examples.** Problem: the README's examples name the person's headset model. Risk: low.
   Confidence: high. Proposal: keep the README as written; it holds hardware names, no private data.
2. **Privacy line in SE's docs.** Proposal: the tool's README keeps its privacy section (tell colleagues; nothing
   leaves the machine); SE's docs link to it and restate nothing (F32.b).

## What this package covers

Declared: `tools/call-listener/` with `tool.yaml`. Reused: the side-tool launcher (TL1).

## Settled inputs

F60 (a to f), IF8, F62; the source in project files (`tools/call-listener.zip`); its README-FIRST (the no-admin
Stereo Mix route, the default-device restore, the volume handling, the umlaut matching).

## Story

The person joins a call, runs `se tool call-listener start`, and picks the call microphone in VS Code's dictation.
The agent in the chat follows the call as text. `se tool call-listener stop` puts every device back.

## Example

```yaml
# tools/call-listener/tool.yaml
name: call-listener
purpose: carry both sides of a call into one recording device for dictation
systems: [windows]
entry: ./cmd/call-listener
```

## Goals and non-goals

- G1: the tool's unit tests pass on Linux (mixer, route).
- G2: on Windows, `se tool call-listener check` lists each step and what is missing; start offers the call
  microphone; stop restores every device (demonstration, F60).
- G3: on Linux, `se tool call-listener` says it runs on Windows only and why.
- Non-goals: changes to the bridge; the VS Code extension's packaging.

## How

Unpack the source into `tools/call-listener/`, rename the extension file, add `tool.yaml`, adjust `go.mod`.

## Test plan

G1: `go test ./internal/mixer ./internal/route` on Linux. G2: the person's demonstration on Windows (suite-only).
G3: TL1's launcher test with the real `tool.yaml`.

## Builds on

- Nothing in the earlier code; new work.

## Sources

F60, IF8, F62, `tools/call-listener.zip` in project files (README-FIRST.md, 2-source/README.md).
