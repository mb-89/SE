---
template: work-item
template_version: 2
kind: fix
element: se/internal/hub
serves: Q17.f
blocked_by:
where: anywhere
refs:
corrects:
inherited:
guidance: normal
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: seen
design_model:
implementation_model:
estimate_min: 60
---
# HUB1.14 The sentinel is back sooner after a crash of the hub

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-24 | Card |  | Draft with its build on the branch provisional/main-three |

## Overview

Outcome: After a crash of SE's hub, the first call gets its verdict in one to two seconds, also with many projects open.

What you see today: with 16 projects open, calls pass unchecked for about five seconds after a crash. A project list that holds only the word null ends the hub at each new project. After your machine slept, SE can say that a part is stuck, and nothing was wrong.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The hub comes back soon, with no false alarm. |
| O2 | Which checks show it is done? | yes |  | Four unit tests, red on main 4205a597e and green after. Null in workspaces.json (Q17.f): TestBook. A few projects open at a time (Q17.f): TestAfterACrashTheProjectsComeAFewAtATime. The door waits for no other project (Q17.f): TestTheDoorWaitsForNoOtherProject. A sleep marks no part as stuck (Q17.f): TestAStuckResponderIsTold. |
| O3 | Do the run flags follow the criteria? | yes |  | Not trivial: the order of a start changes. It needs no person: all tests run in a session. |

Bottom line: Three small repairs make the time without a sentinel about four times shorter.

## Design

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The operations between the hub and its module host stay. The answer to "open this project" now also names the run of its parts, a field that exists. |
| D2 | Does it change a contract? | yes |  | No. |
| D3 | Which traps could sink the implementation? | yes |  | A command could read a value before its part wrote it: the parts of the project that a call asks for start before it gets its answer. A disk that does not answer could hold the others: it holds one place, and only for the time of a part. |
| D4 | Will the implementation be trivial? | no |  | It changes the order in which projects start. |
| D5 | Can the implementation run in an API session? | yes |  | Yes, it needs nothing from the person. |
| D7 | Does the module state only things about itself? | yes |  | It states nothing new. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | Two projects open at a time, and three start their parts at a time | All at once | The call in hand gets the disk and the processor first. |
| CH2 | The limit of a part is cut into four waits | A clock that knows of sleep | It works the same on Linux and Windows. |
| CH3 | Null counts as an empty list | A refusal | The hub writes the list itself; there is nothing for you to repair. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: No new page, setting or message; only the order of the start and two checks change.
