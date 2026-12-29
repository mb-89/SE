---
template: work-item
template_version: 2
kind: defect
element: Tests
serves: [Q3.a]
blocked_by: 
where: ["se/internal/testkit/", "se/tests/"]
refs: ["branch provisional/test-leftovers, commit a2bebe9f6"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: true
implementation_api: true
implementation_trivial: false
noticed: nothing
design_model:
implementation_model:
estimate_min: 60
---
# A test run that was cut off leaves nothing running

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** The tests with the real programs start a hub and folders of their own. When such a run is cut off, by a time limit or by a session that ends, the hub and the folders stay. The next run can meet them.

**What is built.** One commit on `provisional/test-leftovers` (a2bebe9f6): the next run of these tests ends what the last one left, and removes its folders. Its own test passed, and one try with a real hub worked.

**What is missing.** The run by impact, a second reader, and the join.

Outcome: after a run that was cut off, the next one leaves no program and no folder of either.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Leftovers of a cut run go. |
| O2 | Which checks show it is done? | yes |  | Q3.a: a test ends a run by force and starts another; afterwards no hub and no test folder of the two is there. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. The design is trivial, for the change is written; the implementation is not, for nobody read it. |

Bottom line: your machine is as clean after the tests as before.
