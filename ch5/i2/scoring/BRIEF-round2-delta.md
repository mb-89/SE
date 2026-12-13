# Gate 5 round 2: two delta tasks for a fresh agent

Read `mb-89/SE`, branch `claude/happy-tesla-va0d5i`. Do not read `gate-reviews/`, `ch5/i2/5.1-pugh.md` or
`ch5/i2/synergy-review.json`.

## Task 1: the 4d delta mark

One agent marked W and O side by side (`ch5/i2/scoring/marks-W-vs-O.json`, brief `BRIEF-W-vs-O.md`). It marked W
with undo as a forward commit (4d R4.26), as in A. W's 4d is now "R4.18 Operation log (jj)", the same as O's: the 4d
row of `ch5/i2/decisions.md`. A later delta (`marks-9a-delta.json`) changed no mark for 9a. For each of the 12
criteria in `ch4/i2/criteria-pairwise.md`, say whether W's mark changes because of jj, and by how much (a whole
step, -2 to +2 against A). Judge W's whole line, as the first agent did. Options: `ch4/i2/rows/row-4.md`.
Write `ch5/i2/scoring/marks-4d-delta.json` as `{"W": {"efficiency": {"old": 1, "new": 1, "because": "..."}, ...},
"note": "..."}` with all 12 criteria; "old" is W's mark in `marks-W-vs-O.json`.

## Task 2: walk Q21 and Q2 again

Q21 was rewritten (`board-export/work.md`, row Q21): SE meets its time budgets on machines where file reads and
process starts are up to 100 times slower, answers database queries, and holds at 50,000 items. The old walk is in
`ch5/i2/fit/walk.md`. Walk Q21 and Q2 again against the elements (`ch5/i2/elements/blackboxes.md`), the decisions
(`ch5/i2/records.md` and the RAID register in `board-export/work.md`) and the budgets (`ch5/i2/fit/budgets.md`).
Q2's push budget runs git and tests as processes, so Q21.a binds it. For each: verdict (addressed, at risk,
unaddressed), the carrying decisions, and why. Write `ch5/i2/fit/walk-round2.md`.

Push both files on your own branch and send the commit and branch to the integrator session named in your prompt.
Write in simple technical English: sentences of at most 25 words, each fact once.
