---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [F31.a, F37.c]
blocked_by: 
where: ["se/internal/checks/ripple.go", "se/internal/checks/ripple_test.go"]
refs: ["#2996: an agent does the look", "prelim/looks/prepared.md on provisional/overview"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: a test that no longer fits is not hidden by a word for another one
design_model:
implementation_model:
estimate_min: 60
---
# A word that a text still fits counts only for its own place

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** When a requirement changes, SE asks for a look at each text and each test that rests on it. `se fits <place> --why "..."` says that one of them still holds. For a test, that one word also closes the looks at **all other tests of the same requirement**, and says nothing of them.

**Seen on 28 December.** The word for one test of the call listener closed the looks at all 24 of its tests. Three of those did not fit. The commit was taken back. Since then 21 looks that are read and fit stay open, for a word on any of them would hide the three.

**Why.** `step` in `se/internal/checks/ripple.go`: one test that "still fits" and none that changed since is enough for the requirement.

**Wanted.** A word names one place, and every other place stays open. The answer of `se fits` names each look that it closed.

Outcome: after a word for one test the looks at the other tests of the requirement stay open.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | A word closes one look. |
| O2 | Which checks show it is done? | yes |  | F37.c: a requirement with three tests changes; a word for one of them leaves two open, and `se check --trace` names both. F31.a: the answer of `se fits` names the place that it closed. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: the words that exist already must keep their meaning. |

Bottom line: no look disappears that nobody took.
