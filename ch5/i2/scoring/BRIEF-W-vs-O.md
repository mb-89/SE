# 5.1 brief: mark W and O side by side

You are a fresh scoring agent for SE step 5.1. Read `mb-89/SE`, branch `claude/project-thread-8sz7a6`.
Mark two lines against the datum A on all 12 criteria, in one pass, so both come from the same hand:

- **O**: the column O in `ch5/i2/scoring/box-lines-O.md`.
- **W**: the "Decision" column of `ch5/i2/decisions.md` (option names and the notes, which are the person's decisions).
- **A**: the column A in `ch5/i2/scoring/box-lines-O.md`.

Judge both at the same level of detail: where W's notes name a part (a block list, a log feed, a cache) that O
also needs to work, assume O has it too; credit or debit only real differences. The criteria, definitions and
"how judged" are in `ch4/i2/criteria-pairwise.md` (12, Simplicity included). Options are described in
`ch4/i2/rows/row-N.md`. A mark is -2 to +2 against A, with a reason that names the facets where W and O differ.

Write `ch5/i2/scoring/marks-W-vs-O.json` as `{"O": {"efficiency": {"mark": 1, "because": "..."}, ...}, "W": {...},
"differences": [{"facet": "4a", "criterion": "state-and-recovery", "favours": "O", "because": "..."}]}` on your own
branch, push it and report the commit and branch to the thread "Walk chapter 3 together". Do not read
`ch5/i2/5.1-pugh.md`, `ch5/i2/scoring/marks-lines.json`, `ch5/i2/synergy-review.json` or `gate-reviews/`.
