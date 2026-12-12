# Gate 4, iteration 2: review report, round 2 (changed parts)

Reviewer: a fresh agent. Read `report.md` (round 1) and `answers.md`, then `ch4/i2/criteria-pairwise.md`,
`ch4/i2/v2/` (`clustering-study.md`, `cluster2.py`, `cluster3.py`, `scrutiny.md`, `dsm-rows.md`, `model.json`),
`ch4/i2/box/` (`box.py`, `box.png`), `ch4/i2/step-4.3-4.4.md`, `preparation.md`, and the board export in `round2/`
(hub card, "Clustering a structure", "Template: decision criterion", RAID A20, A21, A24), on branch
`claude/project-thread-8sz7a6` (ec1eabd4). The step model is the per-step SIPOC tables in `ch4/chapter4.md`, as the
person decided. I ran `cluster2.py`, `cluster3.py`, `model.py` and `box.py`; each reproduces the numbers written.

Prefixes: **R2-** findings, **R2Q-** questions for the person. Ratings: impact and difficulty, H, M or L. Blocking is
impact H, or impact M with difficulty H, or any missing step output (F61.i).

## Bottom line

**Proposed verdict: Passed.** Every output the SIPOC tables name is now there. G4-1 and G4-2, the two F61.i gaps of
round 1, are fixed, and the other round 1 fixes hold. No new finding blocks.

One new point needs the person (R2-1): the hub card now says the hub listens on the machine. That settles G4-3, but
it means any local process, the agent's shell included, can publish on the bus. I propose to carry it into the open
point G4-5 (proof of a person), which 5.1 takes up first anyway. The rest are small and go to the integrator.

## Every step has every output its step model names (F61.i), changed parts

| Step | Output (SIPOC, `ch4/chapter4.md`) | Found | Verdict |
|---|---|---|---|
| 4.1 | Function DSM, derived, never drawn | `cluster2.py` derives it from `model.json` (tie = 1 / readers of its type); `dsm-rows.md` keeps the row-level view | Ok |
| 4.1 | Clusters | `clustering-study.md` case 2: four modules and three loners, Q 0.39, 68 % of ties inside; reproduced | Ok |
| 4.1 | Gaps: missing or changed requirements | `scrutiny.md`: Q11.c and Q21; both are in chapter 3 (board) | Ok |
| 4.1 | Renames count | `scrutiny.md`: 2 of 21 (C5 = F8.g, C12 = F15); `model.json` agrees | Ok |
| 4.2 | Criteria table: name, definition, how judged, source, requirement ids, ratings, weight | `criteria-pairwise.md`: all columns but Source; the source is written for the four groups (group table) and for the seven VPs ("seeded") | Ok (Source column: T1) |
| 4.2 | Findings: cycles, unjudged pairs, a criterion that lost every pair | The full table and the strict order show no cycle and no unjudged pair; Without an agent lost every pair, not written as a finding | Ok (T2) |
| 4.3 | Coverage: cluster × finder | Per subject group; every module's facets come from groups where all seven finders ran, so each module × finder cell is covered | Ok (R2-4) |
| 4.4 | The box: rows, options, fixed blocks | `box.png`: rows are the four modules plus the small tools, 47 facets, 170 cells; fixed blocks in the caption | Ok |
| 4.4 | Excluded pairs, each with its reason | 1 pair of cells, 6 conditions on one cell, each with a reason; `box.py` checks every line | Ok |
| 4.4 | Candidates with feasibility doubts; new RAID assumptions | Five cards; A20, A21 restated; A24 added | Ok |
| Gate prep | Passes when, each item with a link to its evidence | `preparation.md` | Ok, stale in places (T3) |

## Round 1 fixes: do they hold?

| Round 1 | Holds | Notes |
|---|---|---|
| G4-1 criteria defined and judged | Yes | Each criterion has a definition and a way of judging; Efficiency names its proxy. The new template card makes a bare criterion a finding. |
| G4-2 rows from clustering; gaps; renames | Yes | The bus is chosen by breadth (a third of the functions or more), not by score, and the sweep shows why: Q rises to 0.69 only by hiding real interfaces in the bus. Sound, and the method card generalises it. |
| G4-3 hub card | Yes | Says what it gives, where it runs, one NATS account per project, leaf nodes to open up. It opens R2-1. |
| G4-6 A20 restated | Mostly | A20 now says a skipped hook is found afterwards. How SE knows which commits a guard passed is not in any card (R2-3). |
| G4-7 exclusions and fit check | Yes | Requirement breaks and conditions are now conditions with reasons; `box.py` checks them. The flow-type part of the fit check is not run; with the hub it cannot fail (T4). |
| G4-8 baseline A | Partly | Card A names four stand-ins, but A picks 9 more cells that are ideas or only probed (R2-2). |
| G4-9 criteria overlap; Two fronts rating | Partly | One overlap left (T5). The Two fronts rating (I 5, difficulty 4) no longer cites A21, but now cites nothing (R2-5). |
| T1 to T8 | Yes, where checked | T4 (A24 in RAID), T5 ("at most 11"), T7 (IF3 with D3, IF9 with C3 in `model.json`). |

The open points (G4-4, G4-5, G4-10, GQ4-2, GQ4-3, GN4-1 to GN4-5) are carried as `answers.md` states. I did not
review them again.

## Findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| R2-1 | **Any local process can talk to the hub.** The hub card says the hub listens on this machine until the person opens it. Then the agent's shell, or a script it writes, can publish `answer`, `settings` or `verdict` on the bus and pass the doors and the guards: the pre-tool hook sees "run script", not what the script sends. The card does not say who may publish on which subject. This is the round 1 red-team point, now confirmed by the card. It decides F51 and F64 in every line. | Hub card; `box.png` 7c, 7d | M | L | Carry it into G4-5: before scoring, 5.1 decides how strong "only a person" must be, including against a process that talks to the hub directly. The hub card then names its per-subject permissions and where their credentials live. |
| R2-2 | **Baseline A is still a hybrid beyond what its card says.** Card A says "old SE as shipped wherever it had a part" and names four stand-ins (hub, 6a, 8e, 2a). A also picks cells that are ideas: 2b O28 Mail link, 2c O26, 4d R4.26, 4e R4.32, 6f R6.34, 7f F4, 9e S7, 10e A8; and 7a A3 ("idea for SE"). For 2b, old SE's way back was paste-back (O6, not in the box); the nearest cell is O34 File only. | `box.py` line A; row files, evidence column | L | L | Pick old SE's own cell where it had one (2b: O34), and list the rest in card A as stand-ins. |
| R2-3 | **A20's afterwards check needs a record that no card names.** To find "each commit on the dev branch that no guard passed", a passed guard must leave a mark that SE can read later, also on another machine. Lines B and E lean on A20 but do not say where that mark lives. | A20; cards B, E | L | L | Name the mark in cards B and E as a seam (for example, a trailer or note the push guard writes), or leave it to 5.5 as an interface. |
| R2-4 | **The coverage is per subject group, not per module.** The searches ran before the regrouping. Every facet was searched by all finders, so no cell is empty. What a per-subject search can miss is an outside product that covers a whole module. I spot-checked: row 9 has GitHub merge queue, Mergify, bors and Zuul, and rows 4 and 6 have the spec frameworks, so the risk is small. | `step-4.3-4.4.md` | L | L | Add one line per module to the coverage: the subject groups it draws from, and the whole-module products found. 5.3 keeps the kill criterion of round 1. |
| R2-5 | **The Two fronts rating has no source.** The template says ratings come "with the RAID entry they come from", and the step model says "from data already collected". Two fronts is rated I 5, difficulty 4 with "none". The rating does not change the outcome (it is in either way), but the record cannot be checked. Also, the table uses 1 to 5 while the step model says H/M/L. | `criteria-pairwise.md`, group table | L | L | Cite the data (UC14, UC15, and F56 to F58 having no prior build), or say the person rated it; use the step model's scale or state the mapping. |

## Trivial findings (for the integrator; not for the person)

- **T1** `criteria-pairwise.md`: add a Source column (VP name, or the group and its use case or RAID entry), as the template asks.
- **T2** `criteria-pairwise.md`: add the 4.2 findings line: no cycle, no unjudged pair; Without an agent lost every pair and stays as a seeded value proposition.
- **T3** `preparation.md` is stale: its 4.1 row says "`dsm-rows.md` explains the grouping by subject" (now superseded by the modules); its table lists the board's step lines, not the SIPOC outputs; "the box has 8 excluded pairs" no longer holds. Rewrite the table against the SIPOC outputs.
- **T4** `step-4.3-4.4.md`: say why the flow-type fit check is not run: every cell of a facet implements the same function, so it reads and writes the same message types, and types cannot clash. Also remove "R3.10 open until the hub's card says whether it listens": the card says so, and `box.py` marks it met.
- **T5** F8 sits whole in Guidance and F8.b in Tools. Write Guidance as "F7, F8 (not b)".
- **T6** The modules have two sets of names: `clustering-study.md` (agent session, the person's view, checks, landing) and the board and box (agent runtime, cockpit, quality gate, merge queue). Use the board's names in the study.
- **T7** Condition on 7e E1 reads "A20: a skipped hook is acceptable"; A20 now says it is found afterwards and logged. Align the wording.

## Questions for the person

- **R2Q-1** Do you agree to carry R2-1 (a local process talking to the hub directly) as part of G4-5, to be settled
  in 5.1 before scoring? If yes, nothing else blocks.

## Verdict

For the person. Proposed: **Passed.** The F61.i gaps of round 1 are closed, the fixes hold apart from the partial
points R2-2 and R2-5, and no new finding blocks. R2-1 to R2-5 join the open points; T1 to T7 go to the integrator.
