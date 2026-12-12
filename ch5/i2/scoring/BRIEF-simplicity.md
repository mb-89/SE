# 5.1 brief: mark every line on Simplicity

You are a fresh scoring agent for SE step 5.1. Read `mb-89/SE`, branch `claude/project-thread-8sz7a6`.

Mark each line B, C, D, E, O and W against the datum A on one criterion only:

**Simplicity:** few moving parts a person must understand: outside tools, separate mechanisms, stores and special
cases; behaviour changes only when someone changes something. How judged: count per line the outside tools, the
separate mechanisms and stores, and the behaviours that change on their own (timers, background publishing).

- Lines A to E and O: their cells are the columns of `ch5/i2/scoring/box-lines-O.md` (options described in
  `ch4/i2/rows/row-N.md`).
- Line W: the "Decision" column of `ch5/i2/decisions.md` (each decision's note is part of the line).
- A mark is -2 to +2 against A, with a reason of up to three sentences that names the counted parts.
- Effort to build is no part of simplicity.

Write `ch5/i2/scoring/marks-simplicity.json` on your own branch, as
`{"B": {"mark": 0, "because": "...", "counts": {"outside_tools": 0, "mechanisms": 0, "self_changing": 0}}, ...}`
(A included with its counts and mark 0), push it, and report the commit and branch to the thread
"Walk chapter 3 together". Do not read `ch5/i2/5.1-pugh.md`, `ch5/i2/synergy-review.json`, `gate-reviews/`.

## Second pass: cells only

The first pass counted W's decision notes, which spell out parts every line needs but whose one-cell options leave
implicit, so W was counted in more detail than the others. Count again from the cells alone, for every line: W's
cells are the "Decision" column's option names in `ch5/i2/decisions.md` (ignore the notes; for 3e count "ACP
session stream" as one mechanism). Write `ch5/i2/scoring/marks-simplicity-cells.json` in the same shape.
