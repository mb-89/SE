---
template: work-item
template_version: 2
kind: defect
element: Process
serves: [F31.b]
blocked_by: 
where: ["se/internal/work/state/holds.go", "se/internal/items/"]
refs: ["branch provisional/items, commit 712e0b30a"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: SE no longer refuses a text because it speaks of an item
design_model:
implementation_model:
estimate_min: 60
---
# A line that only mentions an item does not count as one

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** SE takes a line that begins with an ID for that item. "UC1 to UC9 stand in SPEC.md" counts as a new use case with nothing in it, and the step is refused or the trace shows a gap that is none.

**What is built.** `provisional/items` (712e0b30a). A line about several items, and one that only says what becomes of an item ("S3 stays"), are left out. A line with a label or a result always counts. The first form of the rule lost failed results; a second reader found it, and it is repaired.

**What is missing.** The join with chapters 1 to 7 as they are now, whose reader of items changed since, and a run by impact.

Outcome: a text can speak of an item without defining it a second time.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | A mention is no item. |
| O2 | Which checks show it is done? | yes |  | F31.b: the table of the branch, with a mention of several, a mention of one, a failed result and an item in each form; each mention is left out, and nothing else. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: a wrong rule hides an item. |

Bottom line: SE counts your items, and not the sentences about them.
