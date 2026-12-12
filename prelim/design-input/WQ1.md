---
id: WQ1
title: Step states and what next
status: preliminary
element: Work queue
serves: [F7, F4.f, DEC-6c, DEC-6d]
in: [PS1, VC2, IT1]
review: person
---
# WQ1 Step states and what next

## Bottom line

The project state stays derived: each step is green, unknown or out of date from the input hashes in its last
checkpoint against its inputs now (today's `SE-Inputs` trailer). This package moves the derivation into the Work
queue, serves it from memory (the warm index), answers "what next" per role, and fixes the pilot finding that new
input in a done project left SE green.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | States are computed on read from the process model, the checkpoints' `SE-Inputs` and the warm index; nothing is stored; a `state` message is published when a state changes | F4.f (derived); DEC-6c; the person's rule that state is never stored on disk | A status file |
| D2 | A step's inputs include the project's intake: a new request recorded by the change intake (F37.a) is an input of the first step it touches, so the steps after it go out of date | Pilot finding: a new task in a done project left SE green | Treat a done project as done until a person reopens it |
| D3 | "What next" answers per role (F7.c): the person sees what waits for the person (reviews, blesses, reserved acts), an agent sees the earliest out-of-date step it may work; the answer changes no state | F7.a to F7.c, DEC-6d (worklist per role) | One list for everyone |
| D4 | The step graph and owned paths come from Process steps through a `request` (MSG1), never by reading the model files | Depend on the shared record, not the producer | Read `model.toml` or CUE directly |

## Open points

1. **Speed with 2,000 items** (Q18). Problem: hashing every input of every step on each read. Risk: medium.
   Confidence: medium. Proposal: the warm index keeps a content hash per file, so a step's input hash is a hash of
   hashes; measured in the test with 2,000 items against the Q2 budget.
2. **F7.d to F7.f** (from the flow, the one thing, lost). Proposal: F7.d and F7.e follow from the plan (WQ2) and the
   queue (WQ5); this package answers them only for steps, and says "no plan yet" otherwise.

## What this package covers

Declared: `State()` and `Next(role)`, the `state` message. Reused: Process steps (step graph, owned paths), Version
control (checkpoints), Items (content hashes).

## Settled inputs

F7 (a to c), F4.f, DEC-6c, DEC-6d, today's `se/internal/state/status.go` (green, unknown, out of date from trailers)
and `inputs.go` (input hash).

## Story

A project is done. The person says "also export to PDF". The intake records the request as an input of step 3.1; the
next `se next` shows 3.1 out of date and every step after it unknown, and proposes 3.1.

## Example

```
$ se next
3.1 requirements: out of date (new input: request "export to PDF", 14 Dec)
then: 3.2, 3.3 unknown until 3.1 is green
for you: nothing waits for you
```

## Goals and non-goals

- G1: the states of F7.b on a sample project match a hand-made table.
- G2: a new request in a done project makes the first step it touches out of date.
- G3: `se next` answers per role and changes no file, commit or setting.
- G4: with 2,000 items, a state read stays within the Q2 budget.
- Non-goals: the plan (WQ2), the person's queue (WQ5).

## How

`se/internal/work/state/` takes `status.go` and `inputs.go`; hashes come from the warm index.

## Test plan

G1: table test over a fake repository. G2: done project plus one intake record. G3: snapshot files and refs before
and after. G4: generated project with 2,000 items, timed against the budget (a suite-only timed test, C6).

## Builds on

- **quack5 src/modules/queue, work, waits, holds; seold queue.** The queue as an outline, holds per box, the wait tool, rows per ticket.

## Sources

F7, F4.f, F37.a, Q2, Q18, DEC-6c, DEC-6d, HANDOVER pilot findings, `se/internal/state/status.go`, `inputs.go`.
