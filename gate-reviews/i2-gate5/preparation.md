# Gate 5, iteration 2: preparation (the author's own pass)

Chapter 5 sits on the main board (chapter 5, RAID register, Methods page). It traces to chapter 3 and chapter 4 on the
same board. `work.md` exports the main board, and `method.md` is the Methods page. `board-export/` holds the two side
boards. The step models are the per-step tables on the board (exported in `work.md`, near chapter 5).

The gate's target is the chosen architecture: the line W, its decision records, its element structure, and the fit of
that structure against every requirement.

## Every step has every output its step model names (F61.i)

| Step | Output the step model names | Where | Ok |
|---|---|---|---|
| 5.1 | Facet matrices: every option marked against the datum's option, with reasons | `ch5/i2/facets/g1` to `g5` `.json` (five fresh facet scorers) | ok |
| 5.1 | The optimal line: best option per facet that fits, close facets, ties, conflicts | `ch5/i2/optimal.md`; `5.1-pugh.md`, "The optimal line" | ok |
| 5.1 | Decision note: line-level matrix, verdict, sensitivity, weak spots, checklist answers | `ch5/i2/5.1-pugh.md` (obs `pugh` fence; totals by `tools/pugh.py`) | ok |
| 5.1 | Each losing option with its reason | `ch5/i2/records.md`, "Rejected" per record; `decisions.md` | ok |
| 5.1 | Close calls and feasibility doubts for 5.2 | `5.1-pugh.md`, "Feasibility doubts" and "One-step marks that flip or tie" | ok |
| 5.2 | One record per spike: claim, prediction, refutation, budget, result, mark changed | `ch5/i2/spikes/acp.md` (spike 1, facet 3c) | ok |
| 5.2 | Changed marks and vetoes in the 5.1 matrix | `acp.md`, "Result"; DEC-3c keeps both paths | ok |
| 5.2 | RAID assumptions confirmed or refuted | R19 (subscription terms), from spike 1 | ok |
| 5.2 | What the spike taught about the technology | `acp.md`, "Result" (permission mode, about 1 s per turn, sign-in bug) | ok |
| 5.3 | The declared winner: its line through the box | `ch5/i2/decisions.md` (line W, facet by facet, with the person's notes) | ok |
| 5.3 | Combinations found, each kept, dropped or flagged, with its reason | `synergies.md`; `synergy-review.json`: 60 kept, 19 dropped, 8 flagged | ok |
| 5.3 | Findings for chapters 3 and 4 | The 8 flags; each disposition is in the table below | ok |
| 5.4 | Decision entries in the RAID register | `ch5/i2/records.md` (47 records), `records.json`; RAID DEC entries | ok |
| 5.5 | Elements with their black boxes and their cases | `ch5/i2/elements/blackboxes.md`; cases: see "Passes when" | see below |
| 5.5 | The allocation (DMM) and the element DSM, derived | `elements/dmm.json`, `elements/decisions-dsm-*.json`, `elements55.py`, `dl55.py` | ok |
| 5.5 | The interfaces: each element pair a flow crosses | Message types on the hub, the design rules per element (`blackboxes.md`) | ok |
| 5.5 | The numbers per element, with each move and its driver | `elements/elements.md`, `moves.json`, `dl-results.md` | ok |
| 5.6 | The trace: every requirement reached, through functions or design rules | `ch5/i2/fit/trace.md`: functions 230, design rule 9, none 0, backlogged 1 | ok |
| 5.6 | Budgets per element | `fit/budgets.md` (5 budgets, each with a margin of at least 15 %) | ok |
| 5.6 | The walk: each scenario with its verdict and its carrying decision | `fit/walk.md`: addressed 10, at risk 10, unaddressed 0 (after CR-16) | ok |
| 5.6 | RAID risks and issues | R5, R6, R10, R12, R14, R15, R20, R21, A19 (CR-16) | ok |
| 5.6 | Fitness test candidates | `fit/walk.md`, "Fitness test candidates for chapter 7" (15) | ok |
| Gate prep | Passes when, each item with a link to its evidence | this file | ok |

## Passes when, with evidence

- **Every step above has its outputs.** The table above.
- **Each guessed mark that can flip the winner, and each feasibility doubt of a candidate that can win, was spiked,
  or the skip has a reason.** The feasibility doubt of facet 3c (ACP) was spiked (`spikes/acp.md`). The guessed marks
  that flip between O and W (`5.1-pugh.md`, line "One-step marks that flip or tie") were not spiked. **No skip reason
  is recorded.** The author's proposed reason: O and W differ only where the person decided against O's pick, with
  the reason in `decisions.md`. Most flipping marks are on Efficiency, which only the benchmark can measure (I1).
  The person confirms or rejects this reason.
- **The matrix computes the winner against what exists today.** `5.1-pugh.md`, "Matrix and sensitivity": A is the
  datum (old SE on the hub), W scores 28 and O scores 30, and the sensitivity is listed. The person declared W in 5.3.
- **The combination search was done in the box, each combination kept, dropped or flagged with its reason.** 87
  combinations in `synergy-review.json`, each with "because". This line replaces "the graft check": in iteration 2,
  5.1 picks per facet, so a graft between lines does not occur (the step model of 5.3 names the combination search).
- **Each architectural decision has a record with its rejected options and its requirement.** `records.md`: 47
  records, each with "Forced by" and "Rejected". DEC-9d now binds the issue workflow (labels, blocked-by, ETag).
- **Each function sits on an element, each flow between elements has an interface, each split or merge names its
  driver; each element has a case.** `dmm.json` places 21 functions; `trace.json` lists no function without an
  element. The interfaces are the hub's message types; each element names its design rules. Moves and drivers are in
  `elements.md`. Cases: each black box has "Does" and "Drivers". `fit/cases.md` lists the requirements only each
  element carries. Six elements carry none alone (Items, Undo, Version control, Settings, Learn, Log). Their case
  is their driver: each changes on its own and is tested alone. A value proposition per element is not written down.
- **Every requirement reaches the structure, none left; each number budget adds up.** `trace.md`: none left, one
  backlogged. The trace goes level by level only; `trace56.py` refuses a direct link. `budgets56.py`: parts plus margin
  equal each limit, no errors.
- **Each quality scenario has a verdict from a fresh agent; each one at risk is a RAID risk, each one unaddressed a
  RAID issue.** `walk.md` (a fresh child session) plus the person's answers. Each at-risk scenario maps to a RAID
  entry or to an accepted risk (CR-16, RAID table). Unaddressed: none after CR-16.

## The 5.3 flags and their dispositions

| Flag | Disposition |
|---|---|
| 3c + 3d: a per-step allow list as a cage | Dropped by DEC-3d: no cage; SE warns, and only the block list interrupts. |
| 10g X6 replay for overhead | Taken: DEC-10g measures every task with and without, plus a replay of recorded sessions. |
| 3e "one source" against the spike's two paths | DEC-3e binds: the ACP stream for sessions SE runs; platform-started sessions feed the log through hooks. |
| 3d native tools against the 7a write-protect list | DEC-7a: the settings paths are also on the doors' block list. |
| 9d issues as state against 4a derived state | DEC-9d: issues hold the plan and its progress; the repository holds the results. |
| 9d dispatcher against C1.a "the integrator starts workers" | DEC11 and DEC-9d: dispatch is mechanical; there is no standing integrator. |
| 7c C4 against F11.a chat command | F11.a, F11.d and F64 reworded: a project setting is a reserved act on the page or the command line (DEC-7c). |
| 2a file fallback against a bless (F64) | DEC-2a: a reserved act in a returned file carries no proof of a person; accepted, with its reason. |

## Open points from Gate 4, each with its state

| Point | State |
|---|---|
| G4-4 Q21 and the person's row picks | Closed in 5.1: the picks were marked as options; the person decided per facet (`decisions.md`). |
| G4-5 How strong "only a person" must be | Closed: DEC-7c, an act on an SE page; reserved acts (DEC22); Q20 excepts them (CR-16). |
| G4-10 A door for running programs | Closed in 5.5: Checks runs the tests (8f); the start port of Agent binding starts review agents. |
| GQ4-2 Hub-less line as the first graft | **Not done.** The hub stayed a fixed block (DEC17) through 5.1; no line without a hub was marked. The person's preference stays recorded as a known bias. For the person. |
| GQ4-3 Line D with its feasibility doubt | Closed: D was marked, and its doubts are listed in `5.1-pugh.md`. |
| R2-1 Where the person's login is kept | Closed with G4-5: C4's token lives only in served pages (DEC-7c). |
| GN4-1 The 14 open questions "needed by 5.1" | **Not traced one by one.** Row 7 question 1 (G4-5) and row 9 question 1 (colleagues off the hub, F57.d) are answered; the other 12 have no recorded state. |
| GN4-2 Efficiency judged by proxy | **Not written in the Pugh note.** Efficiency marks are guessed; the benchmark (I1) is the missing instrument. |
| GN4-3 The doors become interfaces | Closed: ports and adapters per element (`blackboxes.md`). |
| GN4-4 Gate 3 notes carried | Carried. |
| GN4-5 Copilot seams | Backlogged with the Copilot story. |

## Fixed in preparation

- CR-16 applied: Q2, Q7, Q8, Q17 and Q20 sharpened; F22.i and F54.e added; the RAID register goes from 13 entries
  to 9; the method rule "every register" added; the 5.6 step model allocates level by level.
- The chapter 5 summary of 5.6 named direct allocations; it now says level by level.
- "Passes when" named the graft check; it now names the combination search, as the 5.3 step model does.
- Draft markers removed from Goals and Passes when; "Gate 5: passed" (iteration 1's verdict) now reads "in review".
- `fit/cases.md` added (requirements only each element carries), from the trace.

## Ad hoc scripts this chapter committed (F54.e, for the retro under F22.i)

`ch5/i2/fit/trace56.py`, `budgets56.py`, `cases56.py`; `prelim/plan.py` (enabler phase). The retro decides: tool,
frozen evidence, or drop.
