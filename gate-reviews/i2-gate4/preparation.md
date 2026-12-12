# Gate 4, iteration 2: preparation (the author's own pass)

Chapter 4 sits on the main board (chapter 4, RAID register, Methods page). It traces to chapter 3 on the same board
and to chapter 2 on the learning path board and the use case board. `work.md` exports the main board; `method.md` is
the Methods page; `board-export/` holds the two side boards.

The gate's target is the candidate set: the universe of options and the lines through it, never a winner (5.1 picks).

## Every step has every output its step model names (F61.i)

The step model is the per-step table in `ch4/chapter4.md` (inputs, process, outputs).

| Step | Output the step model names | Where | Ok |
|---|---|---|---|
| Kickoff | Goals | board, chapter 4 | ok |
| 4.1 | Function structure: functions, typed flows, stores | `ch4/i2/v2/model.json`, `functions-hub.png` (stores: the hub's key-value, named in the hub's card) | ok |
| 4.1 | Function DSM, derived | `v2/cluster.py`, `cluster2.py` (derived from the joins) | ok |
| 4.1 | Clusters | `v2/clustering-study.md`: four modules once the bus is out; they are the rows of 4.4 | ok |
| 4.1 | Gaps: missing or changed requirements | `v2/scrutiny.md`: Q11.c, Q21 | ok |
| 4.1 | Renames count | `v2/scrutiny.md`: 2 of 21 | ok |
| 4.2 | Criteria table: name, definition, how judged, source, requirement ids, ratings, weight | `ch4/i2/criteria-pairwise.md` | ok |
| 4.2 | The order, each place with its reason | `criteria-pairwise.md`, pairwise table and close calls | ok |
| 4.2 | Groups left out, with their ratings | `criteria-pairwise.md`, group table | ok |
| 4.2 | Findings: cycles, unjudged pairs, a criterion that lost every pair | `criteria-pairwise.md`, findings line | ok |
| 4.3 | Option list per cluster: name, what, source, flow types, evidence | `ch4/i2/rows/row-*.md` | ok |
| 4.3 | Pruned options, each with its reason | `rows/row-*.md`, section 2 | ok |
| 4.3 | Coverage: cluster × finder | `ch4/i2/step-4.3-4.4.md` (per subject group, with the line per module) | ok |
| 4.4 | The box: rows, options, fixed blocks | `ch4/i2/box/box.png` | ok |
| 4.4 | Excluded pairs, each with its reason | `box.json`: 1 pair of cells, 6 conditions on one cell; `box.py` runs the fit check | ok |
| 4.4 | Candidates: how it works, seams, leans on, feasibility doubts | `step-4.3-4.4.md`, cards A to E | ok |
| 4.4 | Options no line uses | `box/unused.txt` (41) | ok |
| 4.4 | New RAID assumptions | A20 to A24, DEC17 | ok |
| Gate prep | Passes when, each item with a link to its evidence | this file | ok |

The 4.2 order was proposed and accepted before the pairwise table was written down; the table gives the same order.
No candidate existed when the weights were fixed.

## Passes when, with evidence

- **Every step above has its outputs.** The table above.
- **Each function serves a requirement or enables another, each F requirement has a function, no function names a
  technology.** `model.py` checks the first two. Names are verbs on the subject (H0 Carry messages, C1 Derive state, ...);
  the hub's technology is a fixed block (DEC17), not a function name. Ok.
- **Each flow is typed, has a producer and a consumer, and joins matching types.** 15 message types; `model.py`:
  "published, never read: [] | read, never published: []". Every function talks only to the hub. Ok.
- **Each criterion traces to a value proposition or a requirement group, weight fixed before the candidates.** Each
  criterion lists its requirements (board card 4.2). Ok.
- **Each cluster has options from prior art, and trimming was tried.** Coverage table: prior art 18 to 26 and trimming
  2 to 5 options in each open row. Rows 1 (hub), 5 (installation, RUNME) and S1 are fixed blocks. Ok.
- **Each excluded pair has a reason, each candidate is a consistent line.** One pair of cells and six conditions on
  one cell, each with a reason; `box.py` checks every line against them. Lines B and E keep the skippable push hook
  and lean on A20. Ok.
- **Two or more candidates, or why not.** Five: A (baseline), B, C, D, E. Ok.

## Fixed in preparation

- Line E now names A20: its tracked push hook can be skipped with `--no-verify`, like B's.
- The 4.3/4.4 card had the wrong count of excluded pairs; the box now has one pair of cells and six conditions.
- Draft markers on Goals and Passes when removed; a discussion date removed from the chapter's step text.
- Superseded first-pass files (the 48-function structure, the early options and box drafts) removed.

## Notes, each with a disposition

- 20 open questions from the row searches (`ch4/i2/open-questions.md`): open points for 5.1 (14) or chapter 6 (6). None
  changes the candidate set.
- The person's row choices (`ch4/i2/box-walk.md`): preferences that 5.1 scores; not decisions.
- Grafting (recombining parts of lines) and the graft check on DEC17: open points for 5.1 to 5.3.
- Gate 3 notes: GN4 applied (F47 clipped from the 4.1 check). GN1 (chapter 8 cites F38), GN2 (waves against
  streams) and GN3 (DEC3 and DEC5 against F4.f and C1.d): open points for the walks of chapters 5, 7 and 8.
- One probe skipped in row 7 (it needs a person at a terminal); the reason is in `rows/row-7.md`.
