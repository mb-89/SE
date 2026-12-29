---
template: work-item
template_version: 2
kind: defect
element: Process
serves: [F61.d, F64.c, Q9.b]
blocked_by: ["#3059"]
where: ["se/internal/state/", "se/internal/app/handin.go (new)", "se/internal/app/gatepage.go (new)"]
refs: ["#2516: the verdict of a gate"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: you are not asked again for a yes that you gave
design_model:
implementation_model:
estimate_min: 240
---
# Without the flow SE finds each yes of the person again

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** In a project without the flow tool you say yes in your own terminal, and SE keeps it in a commit. In a few rare cases SE does not find an old yes again, or asks once too often. All were found by reading the code; none was tried. In each of them nothing passes that you did not say yes to, but for number 3.

**What changes for you.** You are not asked again for a yes that you gave.

**What you decide.** Nothing now.

### For the builder

1. **A rating of 5.4 can change after the yes, and nobody hears of it.** The ratings stand in `docs/raid.md`, which 5.4 does not own, so a later change opens no step. Left: the register belongs to all steps, so each entry would need its owner. That is a design question.
2. **A yes at a gate is lost when Git has no name for the person.** SE asks first and then says that the name is missing. Nothing passes; they set the name and answer again. Left: it costs one answer and takes nothing wrongly.
3. **A step that an older SE marked done without asking counts as if it had their yes.** The commit does not say whether anybody was asked. Left: to tell them apart, each end would have to record the yes, and old ends still would not.
4. **A yes that lies outside a shallow clone is not seen.** SE looks through the history that is there. Where it was cut off, a skip or a "none" after a yes asks nobody at the step. While the gate of the chapter waits, it still names both.
5. **At a gate that never ended, a report that plain Git committed is not taken at once.** SE tells the agent to write what is there already. Nothing passes by it. Any change of the report helps.
6. **`se step done` and `se <step>` can send an agent round between them,** in one rare case: plain Git committed another text of the output, and the file in the folder was then put back to the old one. Each names the other as the way. Any change of the file helps. Read in the code, not tried.
7. **A squash with no word of the ends, on a branch that had the yes and then the skip or the "none",** shows only the later text. SE cannot know of the yes. While the gate waits, it names the skip and the "none".

**Two more, of the simple gate:**

8. A no in a terminal keeps no reason. You have to tell the agent why.
9. SE gives the task for a small review of a late change, and does not see whether somebody did it.

**One more, that SE cannot do yet:**

10. A yes in the chat is enough to release a version (F15.e, answer q21). `se release` takes a yes only in your own terminal today.

**The order.** 10 and 3 first: in 10 your word is not heard, and in 3 a step counts as if you had said yes. Then 1. A changed rating does not open step 5.4 again: a changed requirement brings nothing back that has a yes (answer q18 of 24 December). The next gate names the rating that changed.

Outcome: each case is repaired with a test, or a sentence in the help says that it stays and why.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE finds each yes again. |
| O2 | Which checks show it is done? | yes |  | F61.d: for each of the ten a test that is red today, or the sentence that says why it stays. F64.c: a step that an older SE ended without asking is named at the gate. Q9.b: the reason of a no stands in the record. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: each case is its own. |

Bottom line: a yes that you gave is never asked for twice, and one that you did not give never counts.
