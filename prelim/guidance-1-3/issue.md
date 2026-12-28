---
template: work-item
template_version: 2
kind: change
element: Process
serves: [F31.b]
blocked_by: [2515]
where: ["se/process/chapters/1-4/ch1.cue", "se/process/chapters/1-4/ch2.cue", "se/process/chapters/1-4/ch3.cue", "se/process/chapters1to4_test.go"]
refs: ["branch provisional/guidance-1-3", "#2502"]
corrects:
inherited:
guidance: [work agent, CUE templates]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 60
noticed: the agent knows how to do each step of the first three chapters
---
# How to do each step of chapters 1 to 3

*A draft. Nothing is filed. #2502 is closed and said that these chapters have no step models.*

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Design | agent | Written with the build on `provisional/guidance-1-3` |

## Overview

**What it is.** The 16 steps of chapters 1 to 3 say how they are done, in the form that chapters 4 to 7 have.

**What changes for you.** The agent works out the vision, the stories and the requirements by a method, not by guess.

**What you decide.** May the lines stay that are not on your board? They are marked.

Outcome: each step of chapters 1 to 7 says how it is done.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes | | "Chapters 1 to 3 have step models." |
| O2 | Which checks show it is done? | yes | | `TestChapters1to3SayHow` compares each model with the installed process (F31.b). |
| O3 | Do the run flags follow the criteria? | yes | | Not trivial: the words need a reader. |

## Design

Each step gets the field `model` that the definition of a step has already. The words come from the method page and the page of the chapter on the board. A line that is on neither ends with `// not on the board`.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes | | None is new. |
| D2 | Does it change a contract? | no | | The definition of a step stays, so no step is open again. |
| D3 | Which traps could sink the implementation? | yes | | Guidance that differs from what SE asks: the test names each part that a step must hold. |
| D4 | Will the implementation be trivial? | no | | See O3. |
| D5 | Can the implementation run in an API session? | yes | | It needs nothing from the owner. |
| D7 | Does the module state only things about itself? | yes | | The process says how its steps are done. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | 32 lines are not on the board | They are the agent's words | A yes or no | They are your method | Keep them, marked | |

Bottom line: guidance for the first three chapters too.
