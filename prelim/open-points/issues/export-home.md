---
template: work-item
template_version: 2
kind: change
element: Requirements
serves: [F31.a, F4.b]
blocked_by: 
where: ["board-export/", "requirements/", "raid/", "use-cases/", "ch6/i2/verify65.py", "se/process/chapters1to4_test.go", "se/process/chapters5to8_test.go", "se/process/passes_test.go"]
refs: ["#2635, #2636, #2637, #2643: the requirements and the register", "prelim/board-homes.md on provisional/overview: all 165 parts with their lines", "prelim/canvas-source.md there: each change of the export and by whom"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: your vision, your terms and your requirements stand as pages of the project
design_model:
implementation_model:
estimate_min: 300
---
# Each part of the exported canvas has its own home

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** `board-export/` is a copy of your canvas, made by a script, and it is still the only place for much of it. A copy that nobody renews cannot be where SE's requirements live.

**What has an issue already.** The 74 requirements (#2635, with the form of #2643), the 86 entries of the register (#2636) and the check that nothing is lost (#2637). They are built on `provisional/home-items`, and not joined.

**What has none, and is this issue:**

- **The vision:** big idea, the world to be, the bet, the goals, today without SE, the gap, why now, prior art, the values, the business case, scope, non-goals, press release, hostile questions, pitch. Proposed: one page `vision.md`.
- **The glossary** with its 35 terms. Proposed: one page `glossary.md`.
- **The context diagram** with what crosses the border. Proposed: `use-cases/context.md`.
- **Around the requirements:** the matrix of use cases and qualities, what never applies, the phases, and what the mark * means. Proposed: a head page beside the requirements.
- **Around the register:** its scales. **The gates:** which passed, and when.

**What reads the export today, and turns red when it goes:** three test files of `se/process/`, `ch6/i2/verify65.py` in the battery, and `se check --trace`, which finds the requirements only there. The process texts were taken from the state of 21 December (`7ed54e215`); the tests that compare them need that text at a place that stays.

**Yours to decide.** Three texts of the requirements exist. Which one moves?

1. That of 21 December, before agents split the sentences.
2. That of today, with the split sentences and with new words, some of them marked as provisional.
3. Your text of 21 December with only those later changes that you said yes to, by name. This is the proposal.

An agent changed the words in ten commits after 17 December. For five of them a yes of yours is on record (facets, dictation, the tool files, "bless", updates); the value Quality, the sentence on the status bar and the folders outside the project have none, or only a reason that an agent wrote.

Outcome: `board-export/` is gone, each part of it stands at one place, and every check of SE reads that place.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Each part of the export gets its home. |
| O2 | Which checks show it is done? | yes |  | F31.a: `se check --trace` finds all 74 requirements at their new place, and no test and no script names `board-export/`. F4.b: a table in the pull request names for each of the 165 parts its new place, or why it went. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs the choice of the text from the person. The implementation needs nobody. Neither is trivial: many places read the export. |

Bottom line: what you wrote on the canvas lives in the project and no longer in a copy.
