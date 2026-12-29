---
template: work-item
template_version: 2
kind: change
element: Process
serves: [F31.b, F61.a]
blocked_by: ["#3059"]
where: ["se/process/chapters/5-8/", "se/process/chapters/holds/ (new)", "se/process/gates/"]
refs: ["#2503: closes; it left this chapter open"]
corrects:
inherited:
guidance: [work agent, CUE templates]
design_api: false
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: after gate 7 SE goes on and checks each of your requirements on the finished program
design_model:
implementation_model:
estimate_min: 240
---
# SE gets chapter 8, verification and validation

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** The process of SE goes on after gate 7, with the steps of your canvas.

**What changes for you.** After gate 7 SE goes on and checks each of your requirements on the finished program.

**What you decide.** Nothing now. Later you give the text of the steps, for only your canvas has it.

### For the builder

**What is missing.** Your canvas has a chapter 8, in which each requirement is checked on the finished program. SE's process ends with gate 7. So nothing asks today whether the program does what each requirement says, and nobody measures a number such as "starts in one second".

**What SE does until then.** What is still open at gate 7 becomes an issue, or a line in the risk register. That is a decision in the row CH7 of "Done without you"; this issue is what a no there asks for.

**What the canvas gives.** The method sheet has steps 8.1 to 8.5. The export in the repository only points at the chapter, so the first act is to get the text of these steps. An agent invents none of them.

**What else hangs on it.**

- Steps 5.6, 6.5, 6.6 and 7.3 name chapter 8 as the one that takes their results.
- The cards "DSM and DMM" and the views of the architecture have chapter 8 or 9 as their place.
- A check of each requirement on the program stood in 7.3 for a day (a row QRESULT1), and went out again, for the canvas has it here.

Outcome: the process of SE goes on after gate 7 with the steps of chapter 8, word for word, and ends with a gate 8.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE walks chapter 8 of the canvas. |
| O2 | Which checks show it is done? | yes |  | F31.b: a test compares the installed steps with the text of the canvas, row by row. F61.a: chapter 8 ends with a gate, and a project past gate 7 is asked for 8.0 next. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs the text of the canvas, which only the person can open. Neither phase is trivial: a chapter is new. |

Bottom line: a project is done only when each requirement was checked on the finished program.
