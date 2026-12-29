---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [Q5.a, Q5.c, F32]
blocked_by: 
where: ["se/internal/checks/", "se/internal/state/checkpoint.go", "se/internal/work/state/files.go", "se/process/chapters/5-8/ch7.cue"]
refs: ["prelim/readers/walk-ends.md and ch4-7-last.md on provisional/overview"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: far fewer warnings on your requirements and elements
design_model:
implementation_model:
estimate_min: 90
---
# SE gives no false message on the way through the chapters

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** Two walks of small projects and a reader found messages that send an agent the wrong way. The large ones are repaired. These are left:

1. **A warning for a long sentence at each item.** An item in the form that SE itself prints, "Line: ... How it works: ... Seams: ...", counts as one long sentence, for no label ends with a full stop. Two small projects got 7 and 12 of them. A line that begins with a label should begin a sentence. Tables get no such warning.
2. **"No test command is written down", though the line is there and says "none".** It should say: the line says none, and this package has code.
3. **A card that says "None, the trial is thrown away".** Step 6.4 takes this. The later steps take a package as one without code only when the card has the bare word, and their message does not name the card. To look at first on the newest state: the reader saw it before the last repairs.
4. **The words of gate 7 on a parked package.** They can be read as if it might stay parked with a name. The check wants it merged or put into the backlog, and step 7.4 does not say so.

Outcome: each of the four has the right message, or a test shows that it is gone.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE's messages on the way are true. |
| O2 | Which checks show it is done? | yes |  | F32: an item in the printed form gives no warning for a long sentence, and a sentence that is too long inside a label still does. Q5.a and Q5.c: for 2 and 3 the message names the line and the file to change. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: the check of sentences holds for every text. |

Bottom line: an agent never repairs what is not broken.
