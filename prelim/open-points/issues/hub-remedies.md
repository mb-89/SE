---
template: work-item
template_version: 2
kind: defect
element: Hub
serves: [Q5.c, Q17.a]
blocked_by: 
where: ["se/internal/hub/module.yaml", "se/internal/app/remedies_test.go"]
refs: ["#3041: the test that leaves these three out"]
corrects:
inherited:
guidance: [work agent, error messages]
design_api: true
design_trivial: true
implementation_api: true
implementation_trivial: true
noticed: three errors say what to type
design_model:
implementation_model:
estimate_min: 30
---
# Three errors of the hub name the command that mends them

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** The errors hub-040, hub-041 and hub-045 say "run the installer again". No command is named, and an agent or a person has to guess which one.

**What is there.** #3041 brought a test that a remedy with the words "one version" names `RUNME setup`. It leaves these three out by name, for they use other words.

**Wanted.** Each of the three names its command, such as `se/RUNME setup repair`, and the test finds every remedy that needs an install, whatever its words.

Outcome: every remedy that needs an install names the command for it.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Three remedies get their command. |
| O2 | Which checks show it is done? | yes |  | Q5.c: the test fails for each of the three as they are today, and passes with the command in them. Q17.a: a planted remedy with other words is found. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. The design is trivial, for the three are named; so is the implementation. |

Bottom line: a broken hub tells you what to type.
