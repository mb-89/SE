# Step 4.1, second pass: the function structure around the hub

The first pass had 48 functions and 85 point-to-point flows. This pass puts the hub in the middle (CR-15: every
function has one interface, to the hub; only doors touch the outside).

| | First pass | Hub pass |
|---|---|---|
| Functions | 48 | 21 (6 doors, 14 core, the hub) and 1 side tool off the hub |
| Connections | 85 flows between functions | 20 lines, one per function, to the hub |
| Flow kinds | 85 flow types | 15 message types |
| Function to message type marks (the real coupling) | not counted | 94, about 4.5 per function |

Every F requirement in force still has a function. Each message type has a producer and a reader.

## What went, and why

| Gone | Why | Now in |
|---|---|---|
| Command line, identify agent | A channel, not a function | D1, D2 |
| Self-test, move version, remove, build side tool | One life cycle, in the RUNME script (DEC16) | D4 |
| Detect mode, read house rules | They only feed step resolution | C3 |
| Change settings, resolve settings | One store, one owner | C4 |
| Check items, check prose, check machinery, named-value check, correct input | All are "check the work, put findings"; each check is a plug-in | C6 |
| Report findings, operation log | The hub carries and logs every message | H0 |
| Late idea, backlog marks | They are trace marks; the idea itself is an item | C8, D3 |
| Queue | A view of "what next" for the person's role (F7.c) | C2 |
| Take bless, land | One item's way through the two blesses | C10 |
| Cut packages, red tests first, gate review, export chapter | Process content that steps carry, not machinery | C3 (steps), C14 (export) |
| Notes, field report, retro, build accepted tool | One learning loop; a new tool is ordinary work | C13 |
| Render pages, read form answers, export for review, bring back comments | Rendering is core; the files cross at one door | C14, D5 |
| Map call to items | Ordinary agent work on a transcript | C3 (a step) |

## What the hub does not solve

A hub turns wires into message types. The coupling is still there: it is the 94 marks of who puts and who takes
which message type. Two message types carry most of it: `finding` and `settings`. They are the two contracts every
candidate must share. CR-15's rule keeps them honest: each function asserts what it needs from the hub, tested
against a fake hub.

Diagram: `functions-hub.png`. Model and checks: `model.py`.

## Gaps and renames (4.1 outputs)

Gaps found while building the structure, each now a change to chapter 3:
- Q11.c: each component's users state what they expect of it; those expectations become the component's contract
  tests, in its own suite, so the inner loop meets them too.
- Q21: in memory first (a warm index; derived results recomputed only on change).

Renames: 2 of 21 functions only restate one requirement: C5 Explain (F8.g) and C12 Release (F15). Both stay for now,
each as the one owner of its job on the hub; 5.5 may fold them into their neighbours.
