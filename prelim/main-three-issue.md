---
template: work-item
template_version: 2
kind: fix
element: se/internal/hub
serves: Q17.f, F15.b
blocked_by:
where: se/internal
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
# HUB1.14 SE goes on after a crash and after a failed release

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-24 | Card |  | Draft, built on provisional/main-three |
| v2 | 2026-12-24 | Card |  | Fourth repair; switch for paid tests |

## Overview

**SE goes on by itself after it failed.** After a crash your calls are checked again in one to two seconds, in place of about five.

- **Your yes** brings four small repairs into main, and a switch that keeps the paid tests off.
- **Your no** leaves main as it is, with what you see today.

What you see today:

- With 16 projects open, calls pass unchecked for about five seconds after a crash. SE says so at each of them.
- A damaged project list ends SE each time you open a new project.
- After your machine slept, SE can say that a part is stuck, and nothing was wrong.
- After one failure of its own, `se release` refuses each later release.

What you will see: the time without a check is shorter, and the other three are gone. The times were measured with 16 projects on a quiet machine; a busy one takes longer. Until the sentinel is back, calls still pass, and SE still says so.

For who builds SE: the paid tests run only when switched on. Until now a run of the real tests started paid sessions of the agent without a word.

Outcome: after a failure, SE goes on by itself.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE goes on after its own failure. The change of the paid tests stands beside it, for a run of these tests costs money without it. |
| O2 | Which checks show it is done? | yes |  | Five unit tests, red on main 4205a597e and green after. Null in workspaces.json (Q17.f): TestBook. A few projects open at a time (Q17.f): TestAfterACrashTheProjectsComeAFewAtATime. The door waits for no other project (Q17.f): TestTheDoorWaitsForNoOtherProject. A sleep marks no part as stuck (Q17.f): TestAStuckResponderIsTold. A release after a failed one (F15.b): TestReleaseAfterItsOwnFailure. No test finds the paid agent by itself: tests/paid_test.go. The full suite with the real tests on 0acdf791d: 2428 passed, 0 failed, 43 not run. |
| O3 | Do the run flags follow the criteria? | yes |  | Not trivial: the order of a start changes. It needs no person: all tests run in a session. |

Bottom line: Four small repairs. The time without a sentinel is about four times shorter, and a failed release blocks no later one.

## Design

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | The operations between the hub and its module host stay. The answer to "open this project" now also names the run of its parts, a field that exists. |
| D2 | Does it change a contract? | no |  | The parts talk to each other as before. |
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
| CH4 | Only the notes of se push and se release do not stop a release | Each note of a failure of SE | A failed se check says that the checks did not run, and that must stop it. |
| CH5 | A paid test needs a switch of its own, SE_PAID=1 | The switch of the real tests | A run of the real tests must cost nothing. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: No new page, setting or message for you.
