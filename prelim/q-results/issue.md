---
template: work-item
template_version: 2
kind: change
element: Process
serves: [F61.i, F31.b]
blocked_by: []
where: ["se/process/chapters/holds.cue", "se/process/model/step.cue", "se/internal/work/state/holds.go", "se/internal/process/sizes_test.go"]
refs: ["branch provisional/q-results", "prelim/walk.md, stop 23"]
corrects:
inherited:
guidance: [work agent, CUE templates, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 45
noticed: a project is done only when each number you asked for was measured
---
# Each quality requirement needs a result at the end

*A draft. Nothing is filed. I found no issue that covers it.*

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Design | agent | Written with the build on `provisional/q-results` |

## Overview

**What it is.** The last look at the finished product asks for a result for each quality requirement, as for each function.

**What changes for you.** A number you asked for, such as "starts in 1 second", has to be measured before the project is done. A number in the backlog waits.

**What you decide.** Does this also count for a project that is finished already? Built is: yes, it is told what is missing.

Outcome: no project is done while a number that the person asked for was never measured.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes | | "The last look asks for a result for each quality requirement." |
| O2 | Which checks show it is done? | yes | | `TestTheLastLookAsksForEachQuality`: the words of the installed step 7.3, with no `Q`, one, two, one in the backlog, one that waits for the person, one that fails and one that borrows its result (F61.i). |
| O3 | Do the run flags follow the criteria? | yes | | Nothing is open for the person while it runs. Not trivial: a finished step can be open again. |

## Design

A second entry of 7.3 in `holds.cue` asks for items `Q` with a result and names the `Q` of chapter 3. Its field `skip` says that it may be left out; for a hold whose items answer others, that is only where there is none to answer. So the form of a hold gets no new field, and no definition of a step changes.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes | | None is new. `Missing`, `Asks` and `Open` in `se/internal/work/state/holds.go` stay. |
| D2 | Does it change a contract? | no | | The type `Hold` stays. |
| D3 | Which traps could sink the implementation? | yes | | (1) A new field in the form of a hold opens each kickoff and gate again. (2) `F` and `Q` in one file: an item has to end where one of the other letter begins. (3) A word about Q1 in the result of Q2 is no result of Q1. |
| D4 | Will the implementation be trivial? | no | | See O3. |
| D5 | Can the implementation run in an API session? | yes | | It needs nothing from the owner. |
| D7 | Does the module state only things about itself? | yes | | The process says what its step holds. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

Bottom line: a result for each quality requirement, or no end.
