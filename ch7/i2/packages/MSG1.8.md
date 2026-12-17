---
id: MSG1.8
title: Review the cue-fix notes of the CUE v0.18 move
group: MSG1
kind: task
serves: [MSG1.7]
in: [MSG1.7]
where: [ch6/i2/contracts/, se/]
estimate_min: 60
---
# MSG1.8 Review the cue-fix notes of the CUE v0.18 move

Outcome: every note that `cue fix` left in the CUE files is resolved: the note goes, and the file says what it
means without it.

Bottom line: all 101 notes are gone: 79 `NOTE(cue-fix)` and 22 `TODO(cue-fix)`, in 8 files. Each marked a spread
(`X...`) that keeps an embedding open. In v0.18.1, `{#X, y: 1}` is closed by `#X` and `{#X..., y: 1}` is not. I
removed every spread. Every check passes with the stricter, closed form, so no place needs to stay open.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | Remove each note with its spread: the embedding then closes as a definition does. Put a spread back, with a comment that says why, only where a check fails. | SE's contracts are closed (MSG1 D1). Most spreads were on scalars (`asks: r.asks...`), where they do nothing. | Keep every spread and remove only the notes: the files would keep 101 places of unclear meaning. |
| N2 | The checks: `cue vet` through contracts63.py, verify65, `go test ./...` (contract examples, process model, agent doors), and `se next` on this repository against the build before. | The card's test, and the live path of the process model. | |

## Red

Before: `grep -rn cue-fix --include=*.cue` gives 101 lines in 8 files (79 `NOTE`, 22 `TODO`). The card counted 65;
the 22 `TODO` notes in comprehensions and the notes MSG1.7 added later make up the rest.

## Design output

### For the person

1. No cue-fix note is left, and no spread was needed: each embedding now closes, as SE's contracts mean.
2. The checks all pass: contracts63.py with 0 errors, verify65 with errors 0, the Go tests, and `se next` on this
   repository, which gives the same answer as before.

### What was built

- 101 notes and their spreads removed in `ch6/i2/contracts/contracts.cue` (36), `se/internal/msg/examples.cue`
  (28), `se/internal/msg/contracts.cue` (8), `se/internal/agent/doors/restate.cue` (11),
  `se/process/model/guidance.cue` (10), `se/internal/pages/review/comments/comments.cue` (4),
  `se/internal/vc/worktree/ready.cue` (3) and `se/process/model/step.cue` (1).
- `se/internal/msg/cue_types_gen.go` generated again: it now has `DocPath` from SET1.1's `#DocPath`, which the last
  generation missed.

### Findings

- `cue_types_gen.go` was stale after SET1.1, and no test noticed. → new card: a test that the generated Go types
  are current
- The card counted 65 notes; there were 101. → no issue: all are resolved

### Decided without a person

- N1: closed everywhere, because no check needs an open struct.

### Time

estimate_min: 60 (my guess). I did not measure the time.
