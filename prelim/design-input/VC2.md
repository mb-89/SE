---
id: VC2
title: Checkpoints on the work branch
status: preliminary
element: Version control
serves: [F4.b, F4.c, Q19, DEC-4b, DEC-4c]
in: [VC1]
review: SE agent
---
# VC2 Checkpoints on the work branch

## Bottom line

A checkpoint is one commit on the work branch with the step's trailers and the handover inside it, made through the
version control port. Unlike today, it commits only its own paths and leaves other changes in the tree, so agents
stop looping on `git stash` (pilot finding); resume reads the last checkpoint.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | A checkpoint commits only the step's owned paths that changed; other changes stay in the tree and are listed as a warning with their owner | The pilots looped on `git stash` because a checkpoint refused while other changes were in the tree | Refuse while anything else changed (today) |
| D2 | The handover goes into the checkpoint commit's message body (open step, done, next), and `docs/handover.md` is dropped | One record (4c: "the checkpoint commit carrying the handover"); no file to fall out of date | Keep a handover file committed on its own |
| D3 | Trailers: `SE-Step`, `SE-Inputs` (hash of the step's inputs, read by WQ1), `SE-Version`; a handover-only checkpoint (before a compaction or clear) has no `SE-Step` | Kept from iteration 1; WQ1 derives the step states from them | A state file: state is derived, never stored (the person's rule) |
| D4 | The checkpoint of a gate is pushed; others stay local until a push | F4.b: push at every gate | Push every checkpoint: noise on the remote |

## Open points

1. **Where the step's owned paths come from.** Problem: today they come from `model.toml`; PS1 moves the model to
   CUE. Risk: medium. Confidence: high. Proposal: VC2 asks the Process steps element for a step's owned paths with
   a `request` (MSG1), so it does not read the model itself.
2. **New files SE itself writes** (the pilot finding that `se new` never committed its own files). Proposal: those
   files are owned by the first step, so the first checkpoint commits them.

## What this package covers

Declared: the checkpoint call (`se checkpoint --step <id>`, and `Handover()` for compaction and clear).
Reused: the version control port (VC1), the step's owned paths (Process steps), the state for the handover text
(Work queue, WQ1).

## Settled inputs

DEC-4b, DEC-4c, F4.b, F4.c, Q19, today's `se/internal/state/checkpoint.go` and `handover.go`, the person's rule that
project state is derived and never stored on disk.

## Story

An agent finishes step 3.2 while a note file of another step is half-written. `se checkpoint --step 3.2` commits the
requirements file with its trailers and the handover, and warns that `docs/notes.md` belongs to step 3.4 and was left
alone. After a crash, the next session reads the last checkpoint and reports "3.2 done, 3.3 next".

## Example

```
3.2 requirements

open: 3.3 (changed: docs/requirements.md)
done: 1.1, 1.2, 2.1, 2.2, 3.1, 3.2
next: 3.3 qualities

SE-Step: 3.2
SE-Inputs: 9f2c4e1a
SE-Version: 0.9.0
```

## Goals and non-goals

- G1: a checkpoint with changes outside the step commits only the step's paths and warns with each owner.
- G2: the commit message holds the handover; resume after a crash reports the last checkpoint and what follows it.
- G3: a handover before a compaction is a commit without `SE-Step`, and the step stays open.
- Non-goals: step states (WQ1); the push to dev (WQ4).

## How

Move checkpoint and handover out of `se/internal/state` into the Version control element
(`se/internal/vc/checkpoint.go`); remove the `Stash` caller in `land`.

## Test plan

- G1: fake repository with two changed files of two steps; one checkpoint; one file committed; one warning.
- G2: a test kills the session after a checkpoint (fake clock and files), restarts, and reads the report.
- G3: a compaction event writes a commit without `SE-Step`; `se status` still shows the step open.

## Builds on

- **se1 internal/state (checkpoint refuses changes outside the step's paths).** The refusal rule and its tests.
- **quack5 src/branches (branch take, done, review).** Work branch verbs and the record a done branch writes.

## Sources

DEC-4b, DEC-4c, F4.b, F4.c, Q19, HANDOVER "Open, for the walk" (checkpoint refuses while other changes are in the
tree; `se new` never commits its own files), `se/internal/state/checkpoint.go`, `handover.go`.
