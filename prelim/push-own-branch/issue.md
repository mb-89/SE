---
template: work-item
template_version: 2
kind: change
element: Guard
serves: [F26.a, F26.e, F6]
blocked_by: []
where: ["se/internal/land/", "se/internal/state/landing.go", "se/internal/checks/ripple.go", "se/internal/guard/", "se/internal/work/module.yaml", "se/internal/agent/agents/se.md"]
refs: ["branch provisional/push-own-branch", "prelim/push-own-branch/change-request.md", "#2590", "#2511", "#3030"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 90
noticed: a push writes the branch you are on, and main only when you name it
---
# Push writes your own branch

*A draft. Nothing is filed. No issue covers it: #2590 (closed) did it for a project of the flow only.*

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Design | agent | Written with the build on `provisional/push-own-branch` |

## Overview

**What it is.** `se push` pushes the branch you are on. `main` stays as it is.

**What changes for you.**

- To bring work into `main`, you name it: `se push --into main`. Your agent does the same when you say "push it to main".
- The checks are the same for both. The answer always says which branch went to which remote.
- A project may name another branch that work lands in, such as `iteration/2`, with `landing.branch` in `se.yaml`.
- In a project of se-flow nothing changes.

**What you decide.** Is this the right split? Then: may an open error stop the push of your own branch too? Built is: yes.

Outcome: no work lands in `main` unless somebody named `main`.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes | | "A push writes the branch you are on, and main only when you name it." |
| O2 | Which checks show it is done? | yes | | `TestPushMovesTheOwnBranchAlone`: the own branch moves, the default branch does not, by name it does (F26.e). `TestPushOfTheOwnBranchChecksTheMerge`: an error, a handover, a conflict and foreign commits stop it (F26.a). `TestTheSettingOfTheLanding`: the setting, and the name that wins over it (F26.a). `TestNoLandingBesideTheFlow`: nothing changes there (F26.e). |
| O3 | Do the run flags follow the criteria? | yes | | Nothing is open for the person while it runs. It is not trivial: it changes what a push does. |

## Design

The change request beside this file has the whole design: the two pushes, the setting for each command, the new words beside the old ones, what relied on the old way, and the tests that changed.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes | | The request `push/package` gets the input `into`. New: the setting `landing.branch`, the function `state.Target`, the call `E2.target`. |
| D2 | Does it change a contract? | yes | | `push/package` with no input no longer writes the default branch. |
| D3 | Which traps could sink the implementation? | yes | | (1) A push ended half way, run again: it puts the branch back and then pushes the own one. (2) What counts as new must be measured from the branch of this landing, also when its name wins over the setting. (3) The first push of a project has no `main` on the remote. (4) An agent that reads "push" must know which one is meant. |
| D4 | Will the implementation be trivial? | no | | It changes the way into `main`. |
| D5 | Can the implementation run in an API session? | yes | | It needs nothing from the owner. |
| D7 | Does the module state only things about itself? | yes | | `state` says where work lands; the push, the checks, the guard and the retro ask it. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | An open error stops the push of your own branch. | Unfinished work with an error cannot go to the remote with `se push`. | decision | It is how strict your tool is with you. | Keep the stop, as in a project of the flow. A plain `git push` of a work branch still passes. | |

Bottom line: a push writes the branch you are on, and `main` only by its name.
