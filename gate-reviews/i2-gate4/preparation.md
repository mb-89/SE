# Gate 4, iteration 2: preparation (the author's own pass)

Chapter 4 sits on the main board (chapter 4, RAID register, Methods page). It traces to chapter 3 on the same board
and to chapter 2 on the learning path board and the use case board. `work.md` exports the main board; `method.md` is
the Methods page; `board-export/` holds the two side boards.

The gate's target is the candidate set: the universe of options and the lines through it, never a winner (5.1 picks).

## Every step has every output its step model names (F61.i)

| Step | Output the step model names | Where | Ok |
|---|---|---|---|
| Kickoff | Goals | board, chapter 4 | ok |
| 4.1 | functions as transformations of typed flows | `ch4/i2/v2/model.json`, `functions-hub.png`; board card 4.1 | ok |
| 4.1 | each function serves an F requirement or enables another | `model.py` (every function lists its requirements) | ok |
| 4.1 | each F requirement in force has a function | `model.py`: "F without function: []" (F47 backlogged, clipped) | ok |
| 4.1 | the function DSM, derived from the flows | `ch4/i2/v2/dsm-rows.md` (derived, not drawn) | ok |
| 4.1 | its clusters = the rows of 4.4 | board card 4.1; `dsm-rows.md` explains the grouping by subject | ok |
| 4.1 | the cuts from the first pass | `ch4/i2/v2/scrutiny.md` (48 functions to 21) | ok |
| 4.2 | 7 value propositions, filled to 11 with rated requirement groups | `ch4/i2/criteria-pairwise.md`, ratings table | ok |
| 4.2 | order by pairwise comparison, weights before any candidate | `criteria-pairwise.md`, comparison table | see note |
| 4.3 | per row: every finder runs or is skipped with a reason | `ch4/i2/step-4.3-4.4.md`, coverage table; `rows/row-*.md` | ok |
| 4.4 | the box, one row per cluster | `ch4/i2/box/box.png` (source `box.py`, `box.json`) | ok |
| 4.4 | each excluded pair has a reason | `box.json`: 1 pair of cells and 6 conditions on one cell, each with its reason | ok |
| 4.4 | each candidate a consistent line, with a card: how it works, seams, leans on | `step-4.3-4.4.md`; `box.py` runs the fit check | ok |
| 4.5 | this file, the pruning, the exports | `gate-reviews/i2-gate4/` | ok |

Note on 4.2: the order and weights were proposed and accepted before the pairwise table was written down. The table was
made in this preparation; it gives the same strict order (10 to 0 wins). No candidate existed when the weights were
fixed.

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
- The 4.3/4.4 card said 9 excluded pairs; the box has 8 (the ACP pair became a feasibility doubt of D).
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
