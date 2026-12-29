# Where each part of the exported board has its home

**State of 28 December.** Since then the requirements and the register have moved into files of their own, `requirements/` and `raid/`. The rest of the export still stands only in `board-export/`; the issue "SE's vision, terms and context stand in the project" uses this list.

Read at `659021cb3` (tip of `origin/provisional/all`). The export to go by is `7ed54e215`. Nothing was changed and no test was run.

## Bottom line

**The export cannot leave the tree yet.** I cut it into 165 parts:

| Mark | Parts |
|---|---|
| has a home | 4 |
| no home yet | 47 |
| being ported (steps, gates, method) | 109 |
| nothing to move | 5 |

- **The largest gap: all 74 requirements and all 86 RAID entries.** The export is their only source at `659021cb3`.
- **SE itself reads them there.** `se.yaml` names no place for them, and no Go code outside of tests names the file. SE looks at every Markdown page for tables headed `ID`, and `board-export/work.md` is the only page that defines the requirements.
- **24 of the parts "being ported" have nothing in the tree yet**, most of them method cards. If the port does not take them, they are lost.
- **Two things read the export in every full check:** five Go tests in `se/process/`, and `ch6/i2/verify65.py` in `battery.yml`. Both turn red on the day it goes.
- **Requirements must move unchanged; only a person may change one.** The text changed after `7ed54e215`, so the person first says which text moves (see "The requirements").
- **A good start exists on other branches:** one file for each requirement and each RAID entry. SE at `659021cb3` does not yet read that form in full.

## No home yet

"Proposed home" is my proposal, not a decision. `work` and `method` lines are those of `7ed54e215`; `tip` is `659021cb3`.

| Part | Lines | What the tree has, and what is missing | Proposed home |
|---|---|---|---|
| Fixed block: the hub (DEC17) | work 69-75 | `ch5/i2/hub-pugh.md` and `ch5/i2/spikes/nats/README.md` have accounts and tokens. Missing: why a hub, "misuse, not malice", and opening up by a leaf node. `ch5/i2/dependency-use.md:117` says no to leaf nodes, so one of the two is out of date. | `ch5/i2/elements/blackboxes.md` |
| Vision: Big idea | work 110-111 | Stands nowhere else. | new `vision.md` at the top |
| Vision: To-be world | work 113-114 | Stands nowhere else. | new `vision.md` at the top |
| Vision: The bet, with its kill criterion | work 116-119 | Others only name the bet, such as `ch8/benchmark-proposal.md`. | new `vision.md` at the top |
| Vision: Goal system and its ruling | work 123-126 | Stands nowhere else whole. | new `vision.md` at the top |
| Today, without SE | work 128-129 | Stands nowhere else. | new `vision.md` at the top |
| Gap claim | work 133-134 | Stands nowhere else. | new `vision.md` at the top |
| Why now | work 136-137 | Stands nowhere else. | new `vision.md` at the top |
| Prior art of our own: quack v1 to v5 and SE | work 141-144 | Stands nowhere else. `prior-art-ch1.md` left the tree with c76bb23f4. | new `vision.md` at the top |
| Prior art outside, to use or learn from | work 146-151 | `ch5/i2/5.1-pugh.md` names some of the frameworks, for another question. | new `vision.md` at the top |
| Value: Guidance | work 155-158 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Guardrails | work 160-163 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Tools | work 167-170 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Lean output | work 172-175 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Efficiency | work 177-180 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Modularity | work 184-187 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Without an agent | work 189-192 | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Quality (LATER than 7ed54e215) | tip 225-228 | Only the generated copy. Its commit 280ab2b08 says "Proposal, not blessed by the owner". | new `vision.md` at the top, after the person ruled on it |
| Business case | work 194-195 | Stands nowhere else. | new `vision.md` at the top |
| Scope | work 201-204 | Stands nowhere else. | new `vision.md` at the top |
| Non-goals | work 206-209 | Stands nowhere else. | new `vision.md` at the top |
| Later, and must slot in | work 214-218 | Stands nowhere else. | new `vision.md` at the top |
| Press release (draft) | work 211-212 | Stands nowhere else. | new `vision.md` at the top |
| Hostile FAQ | work 222-225 | Stands nowhere else. | new `vision.md` at the top |
| Pitch | work 227 | `README.md` has one sentence of its own. | new `vision.md` at the top |
| Context diagram: people, outside interfaces, flows | work 295-308 | The use cases name the boxes they touch. Missing: what crosses the border and which way, and the picture as a whole. | `use-cases/context.md` |
| Requirements F1 to F67 (35) | work 335-369 | Only a generated copy; see "The requirements". | `requirements/<ID>.md` |
| Requirements IF1 to IF10 (10) | work 370-379 | As above. | `requirements/<ID>.md` |
| Requirements C1 to C14 (8) | work 380-387 | As above. | `requirements/<ID>.md` |
| Requirements Q1 to Q22 (21) | work 440-460 | As above. `ch5/i2/fit/budgets56.yaml` splits some of the numbers over the elements. | `requirements/<ID>.md` |
| What the mark * and the times mean | work 478 | Only pieces, in `se/tests/cases/RQ.json`. The marks in the requirements need it. | head page of `requirements/` |
| The phases 1 to 8, with 5a and 5b | work 391 | `se/process/chapters/1-4/ch3.cue` has the names but no numbers. The requirements use the numbers. | head page of `requirements/` |
| Applicability matrix: 17 use cases and 9 qualities | work 401-428 | Stands nowhere else. | head page of `requirements/` |
| What never applies (phases 2 and 7, safety) | work 432 | Stands nowhere else. | head page of `requirements/` |
| Marks "Gate n: passed" (1 to 6; 7 not yet reviewed) | work 90, 237, 282, 320, 468, 521, 575 | Nowhere else in the tree. `gate-reviews/` left it with c76bb23f4; Git has it. | a short record of the gates |
| RAID: risks R1 to R22 (22) | work 592-672 | R1 and R2 stand in the generated copy `trace65.json`; the other 20 nowhere whole. | `raid/<ID>.md` |
| RAID: assumptions A1 to A28, without A3 and A12 (26) | work 594-677 | A4 and A5 stand in the generated copy. A13, A25, A27 and A28 have a part in design inputs. The rest: nowhere. | `raid/<ID>.md` |
| RAID: issues I1 to I3 (3) | work 595-602 | I1 only in the generated copy. | `raid/<ID>.md` |
| RAID: dependencies DEP1 to DEP6 (6) | work 596-676 | DEP1 and DEP2 only in the generated copy. | `raid/<ID>.md` |
| RAID: debt D1 (1) | work 653 | Stands nowhere else. | `raid/<ID>.md` |
| RAID: decisions DEC1 to DEC9 (9) | work 598, 614-621 | Stands nowhere else. DEC2 to DEC9 are superseded. | `raid/<ID>.md` |
| RAID: decisions DEC11 to DEC17 (7) | work 647-652, 658 | DEC11, 12, 13, 15 and 16 stand in the generated copy; DEC14 and DEC17 nowhere whole. | `raid/<ID>.md` |
| RAID: decisions DEC18 to DEC29 (12) | work 660-671 | `ch5/i2/records.md` and `decisions.md` hold the same choices of ten of them in other words. No file has more than half of the wording. DEC27 and DEC28 have no record there; `blackboxes.md` and `scoring-research.md` have parts. | `raid/<ID>.md` |
| RAID scales | work 679-682 | Stands nowhere else. | head page of `raid/` |
| Glossary: 35 terms | method 7-42 | No glossary in the tree. A few words are explained in passing, in other words. | new `glossary.md` at the top |
| Method: Bootstrapping: templates later | method 78-79 | Stands nowhere else. It speaks of the time of the board. | may go with the board; the person says so |
| Method: Diagrams | method 105-106 | Stands nowhere else. It explains the arrows of the board. | may go with the board; the person says so |

### The requirements

- Count on both sides: 74 rows in the export at `7ed54e215` and at the tip (F 35, IF 10, C 8, Q 21). They have 252 lettered parts at `7ed54e215` and 255 at the tip. Files of requirements outside the export at the tip: **0**.
- The nearest thing is `ch6/i2/trace65.json`. `verify65.py` writes it from the export. A script compared the words of all 74 rows, and I read 12 of them side by side: C5, C12, F1, F17, F33, F43, F53, IF3, Q3, Q10, Q13, Q14 (of F1 and F53 only the first part). The script ignores punctuation and the order of the words.
  - Against the tip, the sentence is whole in 73 of 74; F64 lacks its part d. Against `7ed54e215` it is whole in 54.
  - The check and the why are whole in all 74.
  - The phase is in none, and the kind of F, IF and C is not told. The column "Adds" is whole in only 23 at the tip.
- `ch6/i2/verification.md` has only the checks.
- **Three texts exist, and the person has to choose:**
  1. `7ed54e215`, before the sentences were split.
  2. The tip, with split sentences and with new words. Among them are F1.b, F4.f, Q3.a and a test in Q17. Many "From" cells changed too (a proposal, not blessed). F11, F51 and F64 have sentences marked "Provisional since 28 December, until the person decides". `origin/main` has the tip's text without these provisional sentences.
  3. `requirements/` on other branches. Its first form, `7acb061ba`, has every word of the rows of its own parent commit but for F47, whose note "backlogged" became a field. Later forms were rewritten: on `origin/provisional/answers-24` 45 of 74 differ from the tip, F26, F51 and C1 among them. So take the first form as the shape, and not the later words.

### The RAID register

- 86 entries at `7ed54e215`, 86 at the tip, **0** files outside the export. By type: 22 risks, 26 assumptions, 3 issues, 6 dependencies, 28 decisions, 1 debt. By state: 67 open, 2 accepted, 6 closed, 9 superseded, 2 merged.
- Every entry was compared by script with all other files. Whole elsewhere: R1, R2, A4, A5, I1, DEP1, DEP2, DEC11, DEC12, DEC13, DEC15 and DEC16. All of them stand in the generated `trace65.json`, so this is no home. DEC12 also stands in the code of its check.
- SE's own register is `docs/raid.md`, which this repository does not have. `se raid add` knows no decision and no debt, so 29 entries would not fit.
- `raid/` on other branches (first `955f5e00d`) has 86 files. That first form has every word of its parent commit, but for one word in R5.
- The use cases, records and code name these IDs. They point at nothing once the register is gone.

## Still reads the export

### Live

| File | Reads or names | What breaks when the export is gone |
|---|---|---|
| `se/process/chapters1to4_test.go` | reads, in a test (`export`, `boardSteps`, `boardModels`) | `TestChapters1to4Resolve` and `TestStepModelRowsInOneStep` fail |
| `se/process/chapters5to8_test.go` | reads, through `export` | `TestChapters5to8Resolve` and `TestStepModelRowsInOneStep5to8` fail |
| `se/process/passes_test.go` | reads, through `export`; a search for the path does not find it | `TestTheGatesNameTheirLists` fails |
| `ch6/i2/verify65.py` | reads at run time. It stands in ch6 but is live: `battery.yml` runs it and then checks that `trace65.json` is current | the job `work` of `battery.yml` is red; nobody can renew the trace |
| `se/internal/items/requirements.go`, `se/internal/checks/` | read at run time, with no path: any page with a table headed `ID` | `se check --trace` finds none of the 74. Rule `chk-028` can warn "serves nothing": 55 code files, 36 of them in `se/` and `tools/`, name such an ID in a comment. Some name other IDs too, or belong to a module, so the real number is lower |
| `ch6/i2/trace65.json` | names; 94 items have the path `board-export/work.md` | goes on as it is, but nobody can renew it, and its paths lead nowhere |
| `flow.yaml` (`trace:`), `.flow/flow.html` | read `trace65.json`, not the export. `flow.yaml` also names `!board-export/` in `visible` | the flow keeps working on the last trace; the name in `visible` can go |
| `se/process/chapters/5-8/ch6.cue:79` | names, in the suppliers of step 6.2; an agent reads it | the text sends an agent to a folder that is not there |
| `tools/raid.py` | reads the path it is given; its help names the export | the check of the register has no input |
| `tools/export_board.py` | writes the export, does not read it | goes with it |
| `se/internal/checks/finding_test.go` | names, as sample data | nothing |
| `se/tests/README.md:130` | names `ch7/board-export.json`, another file, already gone | nothing; the line is out of date today |
| `prelim/settings-by-word.md` | names, in its field `where` | nothing; the path is out of date |

A trap: five pages in `prelim/round/`, and one page of test data, have tables headed `ID` with questions F1 to F9. With the export gone, SE can take those for F1, F4, F7 and F8. This is from reading the code; I did not run it.

### Records of finished work

| File | Reads or names | What breaks |
|---|---|---|
| `ch4/i2/v2/model.py` | reads at run time | a new run fails |
| `ch5/i2/fit/trace56.py` | reads at run time. It writes `trace.json`, which `verify65.py` needs, and the gate preparation of the method names it | a new run fails |
| `ch5/i2/fit/cases56.py` | reads at run time | a new run fails |
| `ch6/i2/cut64.py` | reads at run time | a new run fails |
| `prelim/plan.py` | reads at run time | a new run fails |
| `ch6/i2/packages.yaml`, `ch6/i2/consistency.md`, `ch7/i2/night1/brief.md` | name | nothing |
| `prelim/guidance-1-3/report.md`, `prelim/passes-when/report.md`, `prelim/round/2516-build.md`, `prelim/round/2644-build.md` | name | nothing |

No workflow runs these five scripts.

### How SE finds the requirements of its own project

- `se.yaml` has only the name of the project and the lines for the start file. It names no requirements and no register.
- No Go file names `board-export` outside of tests.
- SE reads every Markdown page. A table whose first column is headed `ID` defines the IDs of its rows, and a heading with the word "Requirements" makes them requirements (`se/internal/items/requirements.go`). That fits exactly `# Chapter 3 · Requirements` in `work.md`.
- The place that the full process asks for, `ch3/functional-requirements/`, does not exist here. No page has `kind: requirement` in its head.
- The other readers are scripts that match `| F1 |` line by line: `verify65.py`, `trace56.py`, `cases56.py`, `cut64.py`, `model.py`, `prelim/plan.py`. If requirements become files, each script still in use needs a new reader.
- Files are no drop-in. The files on other branches say `kind: functional` in their head and keep the parts a, b, c there. SE at the tip counts a page with a `kind` as a requirement only when it says `kind: requirement`, and it looks for the parts in the text below the head. So the form of the files or the reader has to change. This is from reading the code.

## The homes that the old table named

The table is `ch7/board-retirement.md` at `3689d94f7`. It is not at `659021cb3` and not on `origin/main`; 249 branches have it.

| Old home | At 659021cb3 | On origin/main | Where else |
|---|---|---|---|
| `requirements/` | no | no | 251 branches; first commit `7acb061ba`, 23 December |
| `raid/` | no | no | 250 branches; first commit `955f5e00d`, 23 December |
| `board-export/gate-points.md`, `ideas.md`, `why-anew.md` | no | no | only `origin/provisional/answers-24` |
| `tools/board_coverage.py`, which wrote the table | no | no | 165 branches |
| `ch4/chapter4.md`, `ch4/blackbox.json`, `gate-reviews/` | no | no | in the history of main before `c76bb23f4`, and on 3 old branches |
| `se/process/chapters/` ch4 to ch7 | yes | yes | the step models are being ported again |
| `board-export/work.md`, `method.md` | yes | yes | this is the export itself, so it is no home. The old table used it as the home of the chapter sheets and the method |

The old table also lists views that this export does not have: the page Handover (private), the gate reviews, the gate points, the page Backlog, "The trap" and "Evidence". Check these before the board itself goes. The last four have a file only on `origin/provisional/answers-24`.

## All parts with their homes

"Being ported" has the target file in the last column. The text to port is that of `7ed54e215` (settled in `prelim/canvas-source.md` on `origin/provisional/overview`). At the tip, all 514 lines of the 22 step models stand word for word in the process files. Of the 514 lines of `7ed54e215`, 26 differ, in 13 tables, because sentences were split.
That says nothing about what SE checks at the end of a step: `prelim/canvas-steps.md` lists those 93 differences.

| Part | Lines | Mark | Home, or what is missing | Target or proposal |
|---|---|---|---|---|
| Chapter 4: introduction and the line for each step | work 5-10 | being ported | `se/process/chapters/1-4/ch4.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/1-4/ch4.cue` |
| Chapter 4: goals | work 12-16 | being ported | None of the 4 goals stands anywhere else. | `se/process/chapters/1-4/ch4.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 4: "Passes when" | work 81-88 | being ported | All 7 lines word for word. | `se/process/chapters/1-4/ch4.cue`, list `passes` |
| 4.2 criteria: 11 names, weights, requirements, what is left out | work 18-39 | home | `ch4/i2/criteria-pairwise.md`: whole, and more: definitions, how judged, the comparison. It has a 12th criterion, added in 5.1. Later than 7ed54e215: the sentence that Quality is no criterion (tip line 19) is not in it. | - |
| 4.1 function structure: hub, 6 doors, 14 core functions, S1, 15 message types | work 47-53, 55 | home | `ch4/i2/v2/model.py` and `model.json`: each function and each message type. | - |
| 4.1 the bus and the 5 modules | work 54, 57-65 | home | `ch4/i2/v2/clustering-study.md` with `ch4/i2/step-4.3-4.4.md`, together. The structure of 5.5 replaced these modules (DEC27). | - |
| Fixed block: the hub (DEC17) | work 69-75 | no home | `ch5/i2/hub-pugh.md` and `ch5/i2/spikes/nats/README.md` have accounts and tokens. Missing: why a hub, "misuse, not malice", and opening up by a leaf node. `ch5/i2/dependency-use.md:117` says no to leaf nodes, so one of the two is out of date. | `ch5/i2/elements/blackboxes.md` |
| 4.3 and 4.4: result of the search, the box, candidates A to E | work 92-95 | home | `ch4/i2/step-4.3-4.4.md` and `ch4/i2/box/box.json`. The folder `ch4/i2/rows/` that the sheet names is gone from the tree; Git has it before c76bb23f4. | - |
| Chapter 1: introduction and the line for each step | work 100 | being ported | `se/process/chapters/1-4/ch1.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/1-4/ch1.cue` |
| Chapter 1: goals | work 102-106 | being ported | 1 of 4 stands as a reason in 1.8. | `se/process/chapters/1-4/ch1.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 1: "Passes when" | work 231-235 | being ported | All 4 lines word for word. | `se/process/chapters/1-4/ch1.cue`, list `passes` |
| Vision: Big idea | work 110-111 | no home | Stands nowhere else. | new `vision.md` at the top |
| Vision: To-be world | work 113-114 | no home | Stands nowhere else. | new `vision.md` at the top |
| Vision: The bet, with its kill criterion | work 116-119 | no home | Others only name the bet, such as `ch8/benchmark-proposal.md`. | new `vision.md` at the top |
| Vision: Goal system and its ruling | work 123-126 | no home | Stands nowhere else whole. | new `vision.md` at the top |
| Today, without SE | work 128-129 | no home | Stands nowhere else. | new `vision.md` at the top |
| Gap claim | work 133-134 | no home | Stands nowhere else. | new `vision.md` at the top |
| Why now | work 136-137 | no home | Stands nowhere else. | new `vision.md` at the top |
| Prior art of our own: quack v1 to v5 and SE | work 141-144 | no home | Stands nowhere else. `prior-art-ch1.md` left the tree with c76bb23f4. | new `vision.md` at the top |
| Prior art outside, to use or learn from | work 146-151 | no home | `ch5/i2/5.1-pugh.md` names some of the frameworks, for another question. | new `vision.md` at the top |
| Value: Guidance | work 155-158 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Guardrails | work 160-163 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Tools | work 167-170 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Lean output | work 172-175 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Efficiency | work 177-180 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Modularity | work 184-187 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Without an agent | work 189-192 | no home | Only a generated copy in `ch6/i2/trace65.json`, made from the export. | new `vision.md` at the top |
| Value: Quality (LATER than 7ed54e215) | tip 225-228 | no home | Only the generated copy. Its commit 280ab2b08 says "Proposal, not blessed by the owner". | new `vision.md` at the top, after the person ruled on it |
| Business case | work 194-195 | no home | Stands nowhere else. | new `vision.md` at the top |
| Scope | work 201-204 | no home | Stands nowhere else. | new `vision.md` at the top |
| Non-goals | work 206-209 | no home | Stands nowhere else. | new `vision.md` at the top |
| Later, and must slot in | work 214-218 | no home | Stands nowhere else. | new `vision.md` at the top |
| Press release (draft) | work 211-212 | no home | Stands nowhere else. | new `vision.md` at the top |
| Hostile FAQ | work 222-225 | no home | Stands nowhere else. | new `vision.md` at the top |
| Pitch | work 227 | no home | `README.md` has one sentence of its own. | new `vision.md` at the top |
| Chapter 5: introduction and the line for each step | work 242-248 | being ported | `se/process/chapters/5-8/ch5.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/5-8/ch5.cue` |
| Chapter 5: goals | work 252-256 | being ported | None of the 4 goals stands anywhere else. | `se/process/chapters/5-8/ch5.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 5: "Passes when" | work 272-280 | being ported | 7 of 8 word for word. Line 274 is split in two, as in the later export. | `se/process/chapters/5-8/ch5.cue`, list `passes` |
| Chapter 5: winner, decisions, elements, allocation | not in the export | nothing to move | The sheet has only the step names. The results stand in `ch5/i2/`. | - |
| Chapter 2: introduction and the line for each step | work 287 | being ported | `se/process/chapters/1-4/ch2.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/1-4/ch2.cue` |
| Chapter 2: goals | work 289-293 | being ported | None whole. `use-cases/README.md` has a part. | `se/process/chapters/1-4/ch2.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 2: "Passes when" | work 322-328 | being ported | All 6 lines word for word. | `se/process/chapters/1-4/ch2.cue`, list `passes` |
| Context diagram: people, outside interfaces, flows | work 295-308 | no home | The use cases name the boxes they touch. Missing: what crosses the border and which way, and the picture as a whole. | `use-cases/context.md` |
| Stories and use cases | not in the export | nothing to move | `stories/` and `use-cases/` are their home already. The matrix below names 17 of the 20 use cases. | - |
| Requirements F1 to F67 (35) | work 335-369 | no home | Only a generated copy; see "The requirements". | `requirements/<ID>.md` |
| Requirements IF1 to IF10 (10) | work 370-379 | no home | As above. | `requirements/<ID>.md` |
| Requirements C1 to C14 (8) | work 380-387 | no home | As above. | `requirements/<ID>.md` |
| Requirements Q1 to Q22 (21) | work 440-460 | no home | As above. `ch5/i2/fit/budgets56.yaml` splits some of the numbers over the elements. | `requirements/<ID>.md` |
| What the mark * and the times mean | work 478 | no home | Only pieces, in `se/tests/cases/RQ.json`. The marks in the requirements need it. | head page of `requirements/` |
| Chapter 3: introduction and the line for each step | work 389 | being ported | `se/process/chapters/1-4/ch3.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/1-4/ch3.cue` |
| Chapter 3: goals | work 393-397 | being ported | 2 of 4 stand as reasons, in 3.1 and 3.2. | `se/process/chapters/1-4/ch3.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 3: "Passes when" | work 470-476 | being ported | All 6 lines word for word. | `se/process/chapters/1-4/ch3.cue`, list `passes` |
| The phases 1 to 8, with 5a and 5b | work 391 | no home | `se/process/chapters/1-4/ch3.cue` has the names but no numbers. The requirements use the numbers. | head page of `requirements/` |
| Applicability matrix: 17 use cases and 9 qualities | work 401-428 | no home | Stands nowhere else. | head page of `requirements/` |
| What never applies (phases 2 and 7, safety) | work 432 | no home | Stands nowhere else. | head page of `requirements/` |
| Which RAID entries chapter 3 made | work 462 | nothing to move | A pointer into the register. | - |
| Chapter 7: introduction and the line for each step | work 483-489 | being ported | `se/process/chapters/5-8/ch7.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/5-8/ch7.cue` |
| Chapter 7: goals | work 491-495 | being ported | 1 of 4 stands there. | `se/process/chapters/5-8/ch7.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 7: "Passes when" | work 509-519 | being ported | 3 of 10 word for word. The others were changed for other projects: IDs and "(tool)" went, and three lines have new words. `se/process/passes_test.go` lists them. | `se/process/chapters/5-8/ch7.cue`, list `passes` |
| Chapter 6: introduction and the line for each step | work 526-536 | being ported | `se/process/chapters/5-8/ch6.cue` has the steps and their order. Missing: the source of the chapter, such as quack v3 or CR-19, and the short line for each step. | `se/process/chapters/5-8/ch6.cue` |
| Chapter 6: goals | work 540-544 | being ported | None whole. | `se/process/chapters/5-8/ch6.cue` or `se/process/chapters/kickoff.cue` |
| Chapter 6: "Passes when" | work 558-567 | being ported | 3 of 9 word for word, for the same reason as in chapter 7. | `se/process/chapters/5-8/ch6.cue`, list `passes` |
| Marks "Gate n: passed" (1 to 6; 7 not yet reviewed) | work 90, 237, 282, 320, 468, 521, 575 | no home | Nowhere else in the tree. `gate-reviews/` left it with c76bb23f4; Git has it. | a short record of the gates |
| Heat map of the register | work 582-588 | nothing to move | Derived from the register. But `tools/raid.py heat` reads only the element file of the board, so a new register needs its own way to draw it. | - |
| RAID: risks R1 to R22 (22) | work 592-672 | no home | R1 and R2 stand in the generated copy `trace65.json`; the other 20 nowhere whole. | `raid/<ID>.md` |
| RAID: assumptions A1 to A28, without A3 and A12 (26) | work 594-677 | no home | A4 and A5 stand in the generated copy. A13, A25, A27 and A28 have a part in design inputs. The rest: nowhere. | `raid/<ID>.md` |
| RAID: issues I1 to I3 (3) | work 595-602 | no home | I1 only in the generated copy. | `raid/<ID>.md` |
| RAID: dependencies DEP1 to DEP6 (6) | work 596-676 | no home | DEP1 and DEP2 only in the generated copy. | `raid/<ID>.md` |
| RAID: debt D1 (1) | work 653 | no home | Stands nowhere else. | `raid/<ID>.md` |
| RAID: decisions DEC1 to DEC9 (9) | work 598, 614-621 | no home | Stands nowhere else. DEC2 to DEC9 are superseded. | `raid/<ID>.md` |
| RAID: decisions DEC11 to DEC17 (7) | work 647-652, 658 | no home | DEC11, 12, 13, 15 and 16 stand in the generated copy; DEC14 and DEC17 nowhere whole. | `raid/<ID>.md` |
| RAID: decisions DEC18 to DEC29 (12) | work 660-671 | no home | `ch5/i2/records.md` and `decisions.md` hold the same choices of ten of them in other words. No file has more than half of the wording. DEC27 and DEC28 have no record there; `blackboxes.md` and `scoring-research.md` have parts. | `raid/<ID>.md` |
| RAID scales | work 679-682 | no home | Stands nowhere else. | head page of `raid/` |
| Step model 4.1 Function structure | work 687-696 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/1-4/ch4.cue` |
| Step model 4.2 Decision criteria | work 698-706 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/1-4/ch4.cue` |
| Step model 4.3 Option search | work 708-717 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/1-4/ch4.cue` |
| Step model 4.4 Morphological box | work 719-728 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/1-4/ch4.cue` |
| Step model 5.1 Pugh matrix | work 730-739 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 5.2 Spikes (optional) | work 741-750 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 5.3 Synergies (combination search, then the winner) | work 752-761 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 5.4 Decision records | work 763-772 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 5.5 Element structure | work 774-783 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 5.6 Allocation and fit | work 785-794 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch5.cue` |
| Step model 6.1 Usage in the stories | work 796-805 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.2 Consistency check | work 807-816 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.3 Contracts between elements | work 818-827 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.4 Work packages | work 829-838 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.5 Package verification | work 840-849 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.6 Integration tests | work 851-860 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.7 Work plan | work 862-871 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 6.8 Red for the right reason | work 873-882 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch6.cue` |
| Step model 7.1 Design input | work 884-893 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch7.cue` |
| Step model 7.2 Build | work 895-904 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch7.cue` |
| Step model 7.3 Output and merge | work 906-915 | being ported | Word for word as in the later export; also as on 7ed54e215. | `se/process/chapters/5-8/ch7.cue` |
| Step model 7.4 When stuck (optional) | work 917-926 | being ported | Word for word as in the later export; some sentences were split after 7ed54e215. | `se/process/chapters/5-8/ch7.cue` |
| Glossary: 35 terms | method 7-42 | no home | No glossary in the tree. A few words are explained in passing, in other words. | new `glossary.md` at the top |
| Step model "Gate preparation" | method 44-53 | being ported | `gate-prep.md` has the actions in other words. Missing: suppliers, inputs, customers, enablers, why, "No skip". | `se/process/guidance/gates/gate-prep.md` |
| Gate review 1 Understandable and in form | method 64-66 | being ported | Nearly whole, in other words. | `se/process/guidance/gates/round-1-understand.md` |
| Gate review 2 Verify: built it right | method 68-70 | being ported | Nearly whole, in other words. | `se/process/guidance/gates/round-2-verify.md` |
| Gate review 3 Validate: built the right thing | method 81-83 | being ported | Missing: the live prior art scan. | `se/process/guidance/gates/round-3-validate.md` |
| Gate review 4 Goals and traces | method 94-96 | being ported | Missing: "cross-cutting" as an answer, and the row for each value. | `se/process/guidance/gates/round-4-goals-and-traces.md` |
| Gate review 5 Red team | method 108-110 | being ported | Nearly whole, in other words. | `se/process/guidance/gates/round-5-red-team.md` |
| Gate review 6 Steelman the opposite | method 128-130 | being ported | Nearly whole. | `se/process/guidance/gates/round-6-steelman.md` |
| Gate review 7 Rate every finding | method 153-154 | being ported | Missing: a finding on a later chapter does not count in this verdict. | `se/process/guidance/gates/round-7-rating.md` |
| Gate review 8 Verdict, by the person | method 170-173 | being ported | Differs in what "failed" means and in what follows a verdict. | `se/process/guidance/gates/round-8-verdict.md` |
| Gate review: how the rounds run | method 183 | being ported | `delta.md` has the review of a change. Missing: rounds 2 to 6 run as a goldfish, and why. | `se/process/guidance/gates/` |
| Gate preparation (text) | method 198-199 | being ported | Missing: run the trace tool; an error fails the gate. | `se/process/guidance/gates/gate-prep.md` |
| Method: One point of truth | method 55-56 | being ported | `RULES.md` says "Each fact once", no more. | a card in `se/process/guidance/`; no file yet |
| Method: Prior art before solutions | method 58-59 | being ported | As a reason of 1.4, nearly word for word. | a card in `se/process/guidance/`; no file yet |
| Method: Existing solutions are alternatives | method 61-62 | being ported | Told in 1.4, step 5. | a card in `se/process/guidance/`; no file yet |
| Method: Each chapter answers its own question | method 72-73 | being ported | Half, as a reason of 1.1. | a card in `se/process/guidance/`; no file yet |
| Method: Old systems are input, not answers | method 75-76 | being ported | Only its title, in 1.4. | a card in `se/process/guidance/`; no file yet |
| Method: Every chapter starts with a kickoff | method 85-86 | being ported | Nothing: the kickoff has no text. | a card in `se/process/guidance/`; no file yet |
| Method: No forward assertions, no history | method 88-89 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method: Story shape (Cockburn's usage narrative) | method 91-92 | being ported | Shorter, in 2.1. | a card in `se/process/guidance/`; no file yet |
| Method: Use case shape (Cockburn) | method 98-100 | being ported | Shorter, in 2.3. | a card in `se/process/guidance/`; no file yet |
| Method: Traces point to what is consumed | method 102-103 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method: RAID register | method 112-113 | being ported | Named in 1.6 and 3.4. Missing: the six types, the repayment of a debt. | a card in `se/process/guidance/`; no file yet |
| Method: Applicability matrix | method 115-116 | being ported | Told in 3.1. | a card in `se/process/guidance/`; no file yet |
| Method: Experiment (Popper's falsification; pre-registration) | method 118-126 | being ported | Named in 3.4 and 5.2, in short. | a card in `se/process/guidance/`; no file yet |
| Method: Requirement record | method 132-140 | being ported | 3.2 has From, Check, why and phase. Missing: kind, adds, the kinds of verification. | a card in `se/process/guidance/`; no file yet |
| Method: ISO/IEC 25010:2023 qualities and their sub-characteristics (check against the standard) | method 142-151 | being ported | 3.1 has the nine names. Missing: all sub-characteristics. | a card in `se/process/guidance/`; no file yet |
| Method: Rules pull their weight (every rule: requirements, process rules, guidance, guards) | method 156-164 | being ported | `RULES.md` has one sentence. Missing: admit, fields, one in and one out, sunset, sources. | a card in `se/process/guidance/`; no file yet |
| Method: Interface requirements (ISO/IEC/IEEE 29148, INCOSE, NASA) | method 166-168 | being ported | In short, in 2.2 and 3.2. Missing: the sources, "as defined in". | a card in `se/process/guidance/`; no file yet |
| Method: Requirement template (EARS, SOPHIST MASTeR, INCOSE Guide to Writing Requirements) | method 175-181 | being ported | In short, in 3.2. Missing: the middle part, facets, exceptions, a test for each facet. | a card in `se/process/guidance/`; no file yet |
| Method: Template: decision criterion (4.2, 5.1) | method 185-193 | being ported | `ch4/i2/criteria-pairwise.md` uses it. No template. | a card in `se/process/guidance/`; no file yet |
| Method: Timing budgets | method 195-196 | being ported | Nothing whole. Q2, Q21 and the note on * point to it, so the requirements need it. | a card in `se/process/guidance/`; no file yet |
| Method: Words and IDs (the prose scan checks both) | method 201-204 | being ported | `tools/raid.py` has the rule on IDs. Missing: the words not to use. | a card in `se/process/guidance/`; no file yet |
| Method: A measure needs a case | method 206-207 | being ported | Half, in 1.5. | a card in `se/process/guidance/`; no file yet |
| Method: Detail before adding | method 209-210 | being ported | One line in 3.2. | a card in `se/process/guidance/`; no file yet |
| Method: Step model (SIPOC with enablers) | method 212-213 | being ported | Nothing says it. | a card in `se/process/guidance/`; no file yet |
| Method: Bootstrapping: templates later | method 78-79 | no home | Stands nowhere else. It speaks of the time of the board. | may go with the board; the person says so |
| Method: Diagrams | method 105-106 | no home | Stands nowhere else. It explains the arrows of the board. | may go with the board; the person says so |
| Method card: Elephant-goldfish (Google, Oct 2026) | method 217-218 | being ported | Named in 1.8 and 1.9. | a card in `se/process/guidance/`; no file yet |
| Method card: RCA on an A3 (SyA 05, 12) | method 220-222 | being ported | In short, in 1.2. | a card in `se/process/guidance/`; no file yet |
| Method card: Function analysis and ideality (SyA 05) | method 224-226 | being ported | In short, in 1.2. | a card in `se/process/guidance/`; no file yet |
| Method card: Kano (SyA 06, 13) | method 228-230 | being ported | In short, in 1.5. | a card in `se/process/guidance/`; no file yet |
| Method card: Requirements pyramid (SyA 04) | method 232-234 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: IEEE 29148 checklist (SyA 04) | method 236-238 | being ported | In short, in 3.2. | a card in `se/process/guidance/`; no file yet |
| Method card: Quality-attribute scenario (SyA 06) | method 240-242 | being ported | In short, in 3.3. | a card in `se/process/guidance/`; no file yet |
| Method card: Utility tree (SyA 06, 08) | method 244-246 | being ported | One line in 3.3. | a card in `se/process/guidance/`; no file yet |
| Method card: Planguage (SyA 06) | method 248-250 | being ported | In short, in 3.3. | a card in `se/process/guidance/`; no file yet |
| Method card: Prioritization: PICK, Wiegers (SyA 14, 12) | method 252-254 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: FMEA (SyA 20) | method 256-258 | being ported | In short, in 1.6. | a card in `se/process/guidance/`; no file yet |
| Method card: Cynefin (SyA 12, 20) | method 260-262 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Architecture content spine (SyA 01) | method 264-266 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: FRAME (SyA 02) | method 268-270 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Function tree, element tree (SyA 01) | method 272-274 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Morphological analysis (SyA 01, 02) | method 276-278 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Decision model (SyA 01, 02) | method 280-282 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: DSM and DMM (SyA 01, 03) | method 284-286 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Heuristics (Maier) (SyA 02) | method 288-290 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Governance rules (SyA 01) | method 292-294 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Views and arc42 (SyA 21) | method 296-298 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Risk-based testing (SyA 10) | method 300-302 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Test design, Right-BICEP (SyA 11) | method 304-306 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Design for testability (SyA 10) | method 308-310 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Walking skeleton (SyA 01) | method 312-314 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Technical debt (SyA 22) | method 316-318 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Architecture review (SyA 08) | method 320-322 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Function structure (Pahl & Beitz, IDEF0, INCOSE) | method 324-327 | being ported | 4.1 has a part. Missing: the flow record, the formula for the element DSM. | a card in `se/process/guidance/`; no file yet |
| Method card: Trace view (quack prototype, 25 Sep) | method 329-332 | being ported | Stands nowhere else. | a card in `se/process/guidance/`; no file yet |
| Method card: Clustering a structure (Baldwin and Clark 2000; Sharman and Yassine 2004; Newman 2006; Hohpe and Woolf 2003) | method 334-343 | being ported | `ch4/i2/v2/clustering-study.md` has the case, not the method. | a card in `se/process/guidance/`; no file yet |
| Method card: Scoring a structure (Parnas 1972; Baldwin and Clark 2000; Sullivan, Griswold, Cai and Hallen 2001; MacCormack, Rusnak and Baldwin 2006; Bouwers et al. 2011; Pisch, Cai, Kazman et al. 2024) | method 345-354 | being ported | `ch5/i2/elements/scoring-research.md` has the measures. Missing: the six steps. | a card in `se/process/guidance/`; no file yet |
| Titles, the note on the export, step names without text | work 1-3, 41-45 and alike | nothing to move | Nothing of their own: the process files have the steps. | - |

## Later than 7ed54e215

What stands only in the later export:

- The value proposition Quality (tip 225-228), and the sentence on it in 4.2 (tip 19).
- New words in requirements: F1.b, F4.f, F11.a, c, d and i, F51.c, F64.a, Q3.a, a test in Q17.
- The "From" cells of many requirements, with use cases, values and the word `every`; letters a to c in the parts of Q2.
- All other changes that I saw are split sentences and lists in place of one long line.

## What I did not check

- The board itself, on purpose. The export says of itself that it lost the lines between the boxes and leaves out the gate reviews.
- No test and no tool of SE was run. What breaks is read from the code.
- Most parts were compared by script, in runs of five words. A thing said elsewhere in quite different words can be missed; I read the likely files for the larger parts only.
- `ch5/i2/records.md` was searched and not read whole. So I did not compare the meaning of DEC18 to DEC29 with it.
- I did not read the 251 branches. For `requirements/` and `raid/` I looked at `7acb061ba`, `origin/provisional/1668` and `origin/provisional/answers-24`.
- I did not look at what the people who port the steps and gates have done so far.
- Issues and pull requests on GitHub were not read.
