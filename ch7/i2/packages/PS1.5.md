---
id: PS1.5
title: Steps resolved in the hub
group: PS1
kind: port
serves: [DEC-U17, DEC-U52, DEC-U88]
in: [PS1.1, PS1.2, WQ1.2]
where: [se/internal/process/, se/internal/work/module.go, se/internal/app/work.go, se/cmd/se/, ch6/i2/contracts/contracts.cue]
estimate_min: 120
---
# PS1.5 Steps resolved in the hub

Outcome: the process module writes the resolved steps in the hub, a renamed step keeps its state, a repeatable
step does not block its readers, and the command line holds no step code.

Bottom line: today `se/internal/app/work.go` writes `steps/resolved` from `state.Model`, a second parser of the
process model, and hosts `vc/read` for the Work module. The Work module reads `steps/resolved` without
`repeatable` and `renamed_from`, so a renamed step loses its state. The process module's `Resolution.Steps()`
already gives the value. A `process` part of the daemon writes it per SE workspace, and a `vc` part answers
`vc/read`. `msg.Step` gets the two fields (a contract change). The step code in `app` goes.

## For the person

1. **What you see:** after a step is renamed in the process model with `renamed_from`, What next and the band keep
   its state, and an old trailer is not named as broken. A repeatable step no longer blocks the steps that read it.
2. **Contract change (decision P1):** `#Step` gets `repeatable?: bool` and `renamed_from?: [...#Text]`.
3. **Where it runs:** in the daemon, like the sentinel and the band (`hub.Host.Each`). Rejected: inside `se mcp`,
   where `writeSteps` runs today: a session without the MCP server would have no steps.

## What the package does

`state.Model` (in `se/internal/state`) and `process.Resolve` read the same model in two ways; only the first runs
live, through `app/work.go`'s `writeSteps`. This package keeps one: the process module's resolution, which already
knows `repeatable` and `renamed_from` (`process/model.go`). The daemon's `process` part resolves the model of each
SE workspace at open and when `items/changed` names a file of the model, and writes `steps/resolved`. The daemon's
`vc` part answers `vc/read` for the workspace with `vc.Serve`. The Work module maps the two new fields into
`state.Step`. `writeSteps`, the `vc/read` host and `writeSettings`'s step use in `app/work.go` go.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | `#Step` gets `repeatable?: bool` and `renamed_from?: [...#Text]`; `Resolution.Steps` fills them. Contract change. | The card; the Work module needs them from the value. | Read the model file in the Work module: a third parser. |
| S2 | A `process` part (`se/cmd/se/process.go`) writes `steps/resolved` per SE workspace through `Host.Each`: at open, and when the process model's files change. | One writer (DEC-U17); runs with the session. | `se mcp` (today). |
| S3 | A `vc` part answers `vc/read` per workspace with `vc.Serve` over the workspace's Git. | The Work module's reads need an answerer without `app`. | Keep it in `app`: the card removes it. |
| S4 | `work.Module.steps()` maps `Repeatable` and `RenamedFrom`. | The rename and repeat rules of `state` then work live. | |
| S5 | Remove `writeSteps`, the `vc/read` host from `serveWork`, and the step parts of `state.Model` that only fed them (DEC-U52). The other callers of `state.Model` (`app.go`, `checks/rules.go`) move to the process resolution. | One model reader. | Keep `state.Model` for those callers: two parsers again. |

## Interfaces

| Way | Who calls | Through what | Messages |
|---|---|---|---|
| Steps | the `process` part writes; the Work module, What next, the band read | hub value `steps/resolved` | `#Step` with `repeatable`, `renamed_from` |
| Git reads | the Work module | hub request `vc/read`, answered by the `vc` part | as before |
| The model | the `process` part | `process.Resolve(model, fs)` | the project's process model |

## Tests

- T1 `TestRenamedStepKeepsItsState` (card): a step `a` renamed to `b` with `renamed_from: [a]`; a commit with the
  trailer for `a`; `work/state` shows `b` green.
- T2 `TestRenamedTrailerNotBroken` (card): What next does not name the old trailer as broken.
- T3 `TestRepeatableDoesNotBlock`: a reader of a repeatable step that is not green is not blocked.
- T4 `TestAppHasNoStepCode` (card): `se/internal/app` names neither `steps/resolved` nor `vc/read`, and `writeSteps`
  is gone.
- T5 `TestProcessPartWritesSteps`: on a fake hub, the part writes the steps of a sample model at open and again after
  its model file changes.

## Open

- P1: the two fields in `#Step`, a contract change. → mb-89/SE#2723
- MOD1.12 later moves the `process` and `vc` parts into their module programs. → mb-89/SE#2760
