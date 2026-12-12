# Gate 3, iteration 2: preparation (the author's own pass)

Chapter 3 sits on the main board (chapter 3, RAID register, Methods page). It traces to chapter 2 on the learning path
board and the use case board. `work.md` exports all three; `method.md` is the Methods page.

This preparation pruned the whole iteration (chapters 1 to 3), not only chapter 3 (F61.h).

Passes when (board, chapter 3), with evidence:
- **Every step has its outputs.** Kickoff: Goals. 3.1: the applicability matrix, UC1 to UC17 and the ISO 25010
  categories. 3.2: F1 to F63, IF1 to IF10, C1 to C13. 3.3: Q1 to Q20. 3.4: the RAID register. 3.5: this file. Ok.
- **Each use case's main path, variations and failures have requirements.** Walked one use case at a time with the
  person. Each requirement names its use cases in From. Ok.
- **Each value proposition and goal is delivered by named requirements:**

  | Value proposition | Requirements |
  |---|---|
  | Guidance | F8, F7, F13 |
  | Guardrails | F10, F26, F51, F15.c |
  | Tools | F8.b, F22.d, F22.e, F33, C5, F62 |
  | Lean output | F31, F32, F37.d |
  | Efficiency | Q1, Q2, F55 |
  | Modularity | Q17, F11.h |
  | Without an agent | Q20, IF4.b, IF5, F59 |

  Ok.
- **Each requirement follows the template, with its record fields.** Requirements use statute-style facets
  (Methods: requirement template). Each facet has its own verification. Ok.
- **Each marked matrix cell has a requirement, and each requirement's cell is marked.** Checked by script: the phases
  of each requirement fall in the marked cells of its use cases or its quality category. Fixed in preparation:
  Safety has no marks (the category does not apply); Compatibility gained phase 8 (Q3). Ok.
- **Each assumption is in the RAID register.** Ok.
- **Every context box is touched by a use case, and every touch names a box** (Methods: use case shape). Checked by
  script: eleven boxes, eleven names in the Touches lines. Ok.

Qualities: walked through the ISO 25010 tree as a checklist. A category that does not apply is ticked off with its
subs; in a category that applies, every sub was checked. Safety does not apply. Functional suitability is the F table.

Fixed in preparation (pruning, "what do we lose without it?"):
- Folded: F21, F23, F24, F25 into F22 Retro; F28 into F8.b; F30 into F29; F38 and F39 into C8.c and C9.c; Q16 into Q3.a.
- Dropped: F34 (IF4.b and Q20 hold it); C13.a and IF6.c (said twice).
- Interfaces now state only what crosses the boundary: IF5, IF7, IF8, IF9, IF10.
- Stale references: IF6.b, IF10, F15.d, Q1, IF1.e, IF4.b, DEP4; F8.g counts four questions; F10 points to Q5;
  C1.c caps match Q18.
- C11 rewritten: store inputs, derive the rest, calculation only. F63 named values added, from a new UC4 variation.
- History and stale words removed: "later" for the Teams call, "sprint" in Story 12, "wave" in chapter 1, Copilot in
  Stories 1 and 2, DEP1 and A16. UC9 now names the retro interval.

Notes, each with a disposition (F61.g):

| Note | Disposition |
|---|---|
| The work item page's look | Open point for chapter 6.1 (IF4.c) |
| Enforcing the system shape, and the build rules that keep SE testable (Q11) | Open point for chapters 5 and 6 |
| Requirement templates and the rule book as items of kind rule | Open point for chapter 6 |
| Iteration 2 builds the templates and their HTML, or only drafts them; a sandbox repository | Open point for chapter 7 |
| Old IDs in the iteration-1 tables of chapters 4 to 7; A7, A12 (sub-agents), A13 and DEC2, DEC9 name Copilot or sub-agents | Open point for the walks of chapters 4 to 7 |
| Split UC12 into develop and release | Dropped (the person keeps it) |
| Notes lost when a session ends without its field report | Applied (UC9 failure, R18) |
| Note for chapter 3 from Gate 1: Q1 without a time target, judged by three zones; F33 traced | Applied (Q1) |
| Note for the benchmark (Loop Tuner) from Gate 1 | Open point for the benchmark, outside the chapters |

For the reviewer: give review findings their own prefix; F, IF, C and Q are taken by the requirements.
