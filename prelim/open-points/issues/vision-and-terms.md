---
template: work-item
template_version: 2
kind: content
element: Requirements
serves: [F31.a, F61.i]
blocked_by: ["#3059"]
where: ["vision.md (new)", "glossary.md (new)", "use-cases/", "stories/", "board-export/", "ch6/i2/verify65.py", "se/process/chapters1to4_test.go", "se/process/chapters5to8_test.go", "se/process/passes_test.go (new)"]
refs: ["#2635, #2636, #2637, #2643: the requirements and the register", "prelim/board-homes.md: all 165 parts of the export with their lines"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: your vision and your terms stand as pages of the project
design_model:
implementation_model:
estimate_min: 300
---
# SE's vision, terms and context stand in the project

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** The project holds a copy of your canvas, made by a script. The requirements and the register have moved out of it, one file for each. The rest still stands only there.

**What changes for you.** Your vision and your terms stand as pages of the project.

**What you decide.** Nothing now.

### For the builder

The copy is the folder `board-export/`.

**What moves:**

- **The vision:** big idea, the world to be, the bet, the goals, today without SE, the gap, why now, prior art, the values, the business case, scope, non-goals, press release, hostile questions, pitch. Into one page `vision.md`.
- **The glossary** with its 35 terms, into one page `glossary.md`.
- **The context diagram** with what crosses the border, into `use-cases/context.md`.
- **Around the requirements:** the matrix of use cases and qualities, what never applies, the phases, and what the mark * means. A head page beside the requirements.
- **Around the register:** its scales, on a head page there.
- **The gates:** which passed, and when.

The words are those of 21 December, commit `7ed54e215`. A later word stands below it as "Proposed, not decided".

**What reads the export today and needs a new place:** three test files of `se/process/`, `ch6/i2/verify65.py` in the battery, and the text of step 6.2. The tests that compare the process with the canvas keep a copy of the text of 21 December among their own data.

**What is missing in these documents.** Held against the steps of chapters 1 to 3, SE's own texts lack these parts:

- **1.7:** "Business case" stands with the value propositions, and the step asks for it here
- **2.1:** Which story step delivers which value. The stories name their values only in the head of the file
- **2.1:** "Assumes" in 15 of the 17 stories: 3, 3.1, 3.2, 3.3, 4 to 12, 15 and 16
- **2.3:** "Relies on" in UC3, UC6, UC8, UC10, UC14, UC18 and UC19
- **2.3:** The main path in UC13; the variations and the failures in UC18 and UC19
- **3.1:** A row for UC20 in the applicability matrix
- **3.2:** Nothing: all 74 requirements have their fields. F64.d is in the backlog and has no verification

An agent proposes a sentence for each gap from what your texts say elsewhere, and marks it as proposed. Where no text gives one, the gap stays and says so.

Outcome: `board-export/` is gone, each part of it stands at one place, and each gap has a proposed sentence or says that it is open.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE's own first chapters stand in the project. |
| O2 | Which checks show it is done? | yes |  | F31.a: no test, script or step names `board-export/`, and `se check --trace` finds each value and use case at its new place. F61.i: the ends of steps 1.1 to 3.4 take SE's own output, but for the gaps that say so. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: three tests and one script read the export. |

Bottom line: what you wrote on the canvas lives in the project and no longer in a copy.
