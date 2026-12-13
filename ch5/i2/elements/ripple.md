# Ripple of "Scoring a structure"

What changes now that modularity is scored by change impact (decision DSM, M-score and evenness) instead of flow cohesion (Q).

| Where | Effect | Done |
|---|---|---|
| Methods: Clustering a structure | Q proposes groups only; it no longer scores | yes |
| Methods: Scoring a structure | new card | yes |
| 5.5 step model (board; exported in `board-export/work.md`, "Step models") | steps 2 to 5: decision DSM, fresh check, candidates, scores, choice | yes |
| 4.1 step 4 (`ch4/chapter4.md`) | clusters propose modules; 5.5 scores them | yes |
| 4.1 clustering study | one line: superseded in 5.5 | yes |
| Gate 4 modules (rows of the box) | superseded by the elements of 5.5. The rows only ordered the search and the walk; every pick of 5.1 was made per facet, so no pick changes | record as DEC27 |
| 4.3 search coverage | ran per main function, not per module: holds | nothing |
| 5.4 records | each record names its element instead of its box row | yes |
| 5.5 black boxes | rewritten for the final structure: ten elements in four layers, side tools | yes |
| Ports and adapters | design rule; the dispatcher starts sessions through a start port (ACP, headless command line, a person) | DEC28; records 9d |
| Infrastructure split (version control, items, settings, log); undo a side tool that never pushes | records 4d; RAID DEC27 | yes |
| RAID DEC18, DEC26 | start port; "push to dev" and "the checks" wording | yes |
| Q11.c contract tests per module | now per element | words only, at the gate sweep |
| HANDOVER modules line | rewritten at the end of the chapter | at the chapter end |
| Board requirement and RAID texts naming "agent runtime", "cockpit", "quality gate", "merge queue" | renamed in the word sweep at gate prep | at gate prep |

The fresh check of the decision DSM is applied (`changes.md`), with the directions the person agreed (`decisions-dsm-agreed.json`).
