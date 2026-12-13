# Gate 5, iteration 2, round 2: review report

Reviewer: a fresh agent. Branch `concept-research` at 10acb37. I read `preparation-round2.md`, `report.md`,
`answers.md`, `changes/CR-17.md`, `changes/CR-18.md` and the 5.7 "Passes when" in `board-export/work.md`.
I reviewed only the delta: each claimed fix, and the errors CR-17 and CR-18 introduce.
For the RAID check I read the live board's elements (542 documents) into a local file.

## Bottom line

**Proposed verdict: passed with conditions.** Most round 1 findings are fixed. The tools run clean.
Six new findings remain; none flips W, and each is a few hours of work at most.
Three of them touch 5.7 "Passes when" lines, so they are conditions, not notes:

- **N1:** W was scored with forward-commit undo, not jj. The answers say the opposite.
- **N2:** `interfaces.md` does not match its generator; three element pairs are missing.
- **N3:** Q21 was rewritten (CR-18 D1), but its walk verdict is for the old text.

If the person reads N2 and N3 as partial outputs under F61.i, the fair verdict is failed, with the same repair.

## Tools rerun

| Tool | Command | Output |
|---|---|---|
| Trace | `python3 ch5/i2/fit/trace56.py` | functions 234, design rule 9, none 0, backlogged 1; not reached: []; facet link errors: []; rc 0 |
| Cases | `cd ch5/i2 && python3 fit/cases56.py` | 16 elements listed; "Elements with no case: none"; rc 0. Fails from the repository root (relative path). |
| RAID check | `python3 -I tools/raid.py check <board elements>` | ok; rc 0 |
| Heat map | `python3 -I tools/raid.py heat <board elements>` | rc 0; the derived rows equal the board's heat table (e320) cell for cell |
| Budgets | `python3 ch5/i2/fit/budgets56.py` | 5 budgets; errors: none |
| Pugh note | `python3 ch5/i2/build51.py` | O 21, W 33; suggestion W; one-step flips: none; W wins 10,000 of 10,000 draws |
| Plan | `python3 prelim/plan.py` | 51 packages, 35.5 days on 3 workers; no missing requirements, decisions or errors |
| Interfaces | `python3 ch5/i2/elements/interfaces55.py` | 14 elements, 119 pairs. It rewrites `interfaces.md` with a diff (N2). I restored the file. |

## Round 1 findings

| Finding | Verdict | Evidence |
|---|---|---|
| G5-1, GQ5-2 | Fixed | `build51.py`: no one-step flip; a 12-point gap. The skip reason is the side-by-side scoring. |
| G5-6 | Partly | The note computes from `marks-W-vs-O.json`, and the old matrix is gone. The 4d claim is false (N1). |
| G5-2 | Fixed | `spikes/acp.md`, "Back to 5.1": marks kept, no veto, decisions shaped. |
| G5-3 | Partly | `interfaces.md` and its element DSM exist. They are stale against the current `dmm.json` (N2). |
| G5-4 | Fixed | Overridden options now say "the person chose otherwise (see Why)". 6d, 10e and 4e no longer reject a taken option. |
| G5-5, GQ5-1 | Fixed | `records.md`, "In the RAID register", lists ten records; each register entry's From names its record. |
| G5-7 | Partly | The checklist line is corrected. `ch4/i2/criteria-pairwise.md` row 12 still gives the old source and "none of its own". CR-18 A7 is not applied there. |
| G5-8 | Fixed | CR-18 Part A lists the changes; the Suspects table names what to review. |
| G5-9, GQ5-3 | Settled | Not reopened. |
| G5-10 | Fixed | DEC19's fallback is MCP and hooks, or the headless command line; no SDK. R19 (P3 I3) and DEC19 (P2 I5) still differ; defensible, since they rate different things. |
| G5-11 | Partly | B2 and IF6.b close issues only after a merged pull request. The rule "the repository wins for results and done" is only in `answers.md`. DEC18 and F4.f do not state it. |
| G5-12 | Partly | States, check and derived heat map work. DEC17 is live and stale: CR-17 change 1 is not applied (N4). |
| G5-13 | Fixed | Trace through facets, zero errors both ways; every element has a case. |
| G5-14, GQ5-4 | Partly | HUB1 in `prelim/plan.yaml` has the switch. DEC17 and F55 do not (N4). |
| G5-15 | Fixed | `board-export/work.md`, "Step models", holds 5.1 to 5.6. |
| G5-16 | Fixed | DEC25 and DEC-8g state the two layers and the pure core. |
| G5-17 | Fixed | Q21 states the need; DEC29 holds the design. Its walk is stale (N3). |
| GQ5-5 | Settled | Not reopened. |
| T1 | Fixed | `optimal.md` and `optimal.json` both give 2a as O1. |
| T2 | Fixed | `walk.md` line 3. |
| T3 | Moot | `elements.md` is removed. |
| T4 | Fixed | `blackboxes.md`: Explain depends on Items and Settings. |
| T5 | Partly | The verdict stays right, but the reason still says "W lands by the merge train" (`synergy-review.json`). |
| T6 | Fixed | Pugh note, "Feasibility doubts": 3c and 2b. |
| T7 | Fixed | With G5-7's checklist line. |
| T8 | Fixed | `ch4/i2/v2/model.json`: the C12 rule names the foreign mode (F13). |
| T10 | Fixed | The Q11 rule in `model.json` cites no decision. |
| T9 | Fixed | The glossary says "Worker: see C1". |
| T11 | Fixed | Pugh note, "Efficiency is judged by proxy". |

## New findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| N1 | **W was scored with forward-commit undo, not jj.** The answers and CR-18 say 4d was already jj at the scoring. The scorer's own W mark says "Undo is a forward commit (4d), as in A". Its difference list has three 4d entries between W and O. The Pugh note itself says "W took jj for undo (4d) after this marking". The 9a delta brief told the agent "nothing else in W changed". | `scoring/marks-W-vs-O.json` (W, state-and-recovery); `5.1-pugh.md` line 189; `answers.md`; commit 91a4da4 | M | L | Run a 4d delta mark, as done for 9a. Correct the answers and CR-18. By hand, the worst case moves W by about one point (33 to 32); it cannot flip W. |
| N2 | **`interfaces.md` is stale.** CR-18 E4 changed `dmm.json` after the file was written. A rerun of `interfaces55.py` adds Log to Benchmark (log), Log to Learn (log) and "log" on Log to Agent binding. The committed "upper bound" paragraph is not in the generator, so a rerun deletes it. | `elements/interfaces.md`; `interfaces55.py`; commits 1631428, b517378 | M | L | Put the paragraph into the generator, rerun it, commit the result. Add the rerun to gate preparation, as for the trace. |
| N3 | **Q21's walk verdict is for the old Q21.** D1 adds a 100-times slower file read and process start, and 50,000 items within 100 ms. The walk still judges "warm index, watcher" as addressed. Q21.a also binds every time budget, including the Q2 push budget, which runs git and tests as processes. The suspects list names "walk Q21" and "Q2 budgets", but neither was redone. | `fit/walk.md` lines 27, 140, 170; Q21; CR-18 Suspects | M | M | A fresh agent walks Q21 and Q2 under Q21.a. At risk becomes a RAID risk. |
| N4 | **CR-17 is only partly applied.** Its state says "applied". Change 1 is missing: DEC17 on the live board still says "the graft check may reopen it", a banned word under C2. Change 3 is missing: F55 has no hub on and off run. Change 4 (GQ4-2 closed) is recorded nowhere but CR-17. | Board RAID DEC17; F55; CR-17 | L | L | Apply changes 1, 3 and 4, or mark CR-17 as partly applied. |
| N5 | **The merge rule names no mechanism for "only if main has not moved".** DEC26 and C1.b merge the pull request after a local test. GitHub's merge call does not check the base by default, so a race can merge an untested combination into `main`. This breaks F26.b. | DEC26; C1.b; CR-18 B2 | M | L | Name the mechanism: a fast-forward push of the tested commit, which GitHub refuses when `main` moved, or a ruleset that requires an up-to-date branch. |
| N6 | **A closing keyword contradicts "a merge outside SE leaves the issue open".** The pull request "names the package's issue". If it uses "Closes #N", GitHub closes the issue on any merge, also one outside SE. | DEC26; IF6.b; CR-18 B2 | L | L | Say the pull request names its issue without a closing keyword. Or drop the sentence about merges outside SE. |

## Passes when (5.7), the delta only

| Line | Verdict |
|---|---|
| Every step above has its outputs | Met, with N2 stale in 5.5 and N3 stale in 5.6. |
| Flip marks and feasibility doubts spiked, or a skip reason | Met. N1 cannot flip W. |
| The matrix computes the winner against what exists today | Met for 9a; 4d is not delta-scored (N1). |
| The combination search in the box | Met; one stale reason (T5). |
| Each decision has a record with rejected options and its requirement | Met. |
| Function on an element, interfaces, drivers, a case per element | Met, except the stale interfaces (N2). |
| Every requirement reaches the structure; budgets add up | Met: trace and budgets run clean. |
| Each quality scenario has a fresh agent's verdict | Not met for the new Q21 (N3). |

## Proposed verdict

**Passed with conditions.** Reasons:

- Every round 1 output gap (G5-1 to G5-4) now has its output, and the tools confirm them.
- W leads O by 12 points with no one-step flip. N1 moves W by about one point.
- Conditions, before chapter 6 starts: N1, N2 and N3. Then N4, N5 and N6, and the partly fixed G5-7, G5-11 and T5.
- N2 and N3 are stale outputs after late changes. F61.f treats that as a missing delta review, not a missing step.

## Style points a tool could find

"graft" in the step models of 4.2, 4.3, 4.4 and 5.4 (banned by C2); "landing" in `marks-9a-delta.json`
and `synergy-review.json`; step 5.3 is "Selection" on the board but "Synergies" in its step model;
`cases56.py` runs only from `ch5/i2`; CR-18 B2 says "Replace the direct push with a lease", which reads backwards.
