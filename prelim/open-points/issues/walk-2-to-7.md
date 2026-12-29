---
template: work-item
template_version: 2
kind: test
element: Process
serves: [F61.d, F31.b, F8.c]
blocked_by: ["#3059"]
where: ["se/tests/stories/", "prelim/readers/ (new)"]
refs: ["prelim/readers/walk-ends.md on provisional/overview: how the ends were tried"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: you walk one small project with SE and say yes at each gate yourself
design_model:
implementation_model:
estimate_min: 480
---
# A person and a real agent walk chapters 2 to 7 once

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** One small project, walked with a real agent and with you at each gate.

**What changes for you.** You walk one small project with SE and say yes at each gate yourself.

**What you decide.** When you have the time for it. Nothing now.

### For the builder

**What nobody has seen.** SE's process is new in all seven chapters. What was tried: steps 1.0 to 1.10 with the program, and the ends of chapters 2 to 7 with outputs written by an agent that knew the checks. No gate was passed, no real agent went through, and no person said yes.

**The walk.** A small project of your choice, with a real agent and with you at each gate. Look at:

- the questions that you get: are they the right ones, and is each one clear without the issue behind it?
- the text of each gate: does it say first what is not met?
- packages one after the other in chapter 7, with one that is stuck and one that is put off
- the release at the end, up to your real yes
- the documents of the project in a reader without SE. Only a stand-in for that reader was tried.

**One question to answer at the end.** A kitchen timer of 28 lines got 55 files with about 5,000 words beside it. The rules of your canvas let only four parts of the way go for such a project. Is that right, or does a small thing need a shorter way?

**What no test proves since every project walks the chapters:** the way from a wish to a program that runs, in one session; the steps with red tests, build and acceptance in one walk; the warning for a requirement with no example; a push that passes with the release rule switched off. Each gets a test here, or a sentence that says why none is needed.

Outcome: one real project stands at gate 7, passed by the person, and each stop on the way is an issue.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | One project is walked once. |
| O2 | Which checks show it is done? | yes |  | F61.d: each gate of the project has the yes of the person on record. F31.b: the list of stops names for each its step and its issue. F8.c: the person says for each question whether they understood it. |
| O3 | Do the run flags follow the criteria? | yes |  | The walk needs the person at each gate, so neither phase runs without a session. Neither is trivial. |

Bottom line: you see SE as a user sees it, before others do.
