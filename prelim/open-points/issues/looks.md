---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [F31.a, F37.c]
blocked_by: 
where: ["se/internal/checks/ripple.go", "se/internal/checks/ripple_test.go"]
refs: 
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: nothing
design_model:
implementation_model:
estimate_min: 60
---
# A look that nobody took stays open

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

WHOLE**What happens.** When a requirement changes, SE asks for a look at each text and each test that rests on it. `se fits <place> --why "..."` says that one of them still holds. For a test, that one word also closes the looks at **all other tests of the same requirement**, and says nothing of them.

**Seen on 28 December.** The word for one test of the call listener closed the looks at all 24 of its tests. Three of those did not fit. The commit was taken back. Since then 21 looks that are read and fit stay open, for a word on any of them would hide the three.

**Why.** `step` in `se/internal/checks/ripple.go`: one test that "still fits" and none that changed since is enough for the requirement.

**Wanted.** A word names one place, and every other place stays open. The answer of `se fits` names each look that it closed.

Outcome: x

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | x |
| O2 | Which checks show it is done? | yes |  | x |
| O3 | Do the run flags follow the criteria? | yes |  | x |

Bottom line: x
