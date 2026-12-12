---
id: UN1
title: Undo as a side tool
status: preliminary
element: Undo (side tool)
serves: [DEC-4d, Q19.b]
in: [SP3, TL1]
review: SE agent
---
# UN1 Undo as a side tool

## Bottom line

`se tool undo` goes one step back in the repository through jj's operation log. It works locally and never pushes,
so it needs no pre-push hook. Each use is logged, and the next sunset review removes the tool if nobody used it.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | `se tool undo` colocates jj on first use (`jj git init --colocate`, after asking), then runs `jj op undo`; `se tool undo --list` shows the last operations | DEC-4d (operation log, undo only); SP3 checks colocation | Our own reflog walker |
| D2 | The tool never pushes and refuses when the operation to undo was a push | Undo is local (5.5); a pushed change is fixed forward | Undo a push with a force push |
| D3 | Each use writes one log line (who, what was undone); the sunset review reads the count | DEC-4d: uses counted, sunset | No counting |

## Open points

1. **Operations made by plain Git before jj ran.** Problem: jj imports Git's operations when it runs. Risk: medium.
   Confidence: medium. Proposal: SP3 measures how far back undo reaches; the tool says when an operation is out of
   reach.

## What this package covers

Declared: `tools/undo/` with `tool.yaml`. Reused: the side-tool launcher (TL1); the Log (one line per use).

## Settled inputs

DEC-4d, Q19.b, SP3, 5.5 (undo is a side tool of version control and never pushes).

## Story

An agent merges the wrong branch into its work branch. The person runs `se tool undo`; the merge is gone and the
working tree is as before. Nothing reached the remote.

## Example

```
$ se tool undo --list
3  merge feature/x into work      (2 min ago)
2  commit "3.2 requirements"      (10 min ago)
$ se tool undo
undone: merge feature/x into work. Nothing was pushed.
```

## Goals and non-goals

- G1: undo of a commit, a merge and a checkout brings back the earlier state.
- G2: an undo of a push is refused with cause and remedy.
- G3: each use is logged.
- Non-goals: redo; undo across machines.

## How

`tools/undo/` (own Go module, `tool.yaml` with both systems); it calls `jj` through the programs port pattern.

## Test plan

G1, G2 against temporary repositories with jj installed (suite-only where jj is missing); G3 with the log's fake.

## Builds on

- **quack5 src/modules/edits (undo).** Undo of edits through the manifest; jj only if SP3 shows the gap.

## Sources

DEC-4d, Q19.b, SP3.
