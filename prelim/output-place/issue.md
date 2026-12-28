---
template: work-item
template_version: 2
kind: change
element: Process
serves: [F31.b]
blocked_by: []
where: ["se/internal/process/places.go", "se/internal/process/steps.go", "se/internal/process/module.yaml", "se/internal/state/model.go", "se/internal/app/app.go", "se/cmd/se/process.go"]
refs: ["branch provisional/output-place", "prelim/walk.md"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 90
noticed: the stories and the requirements may stand where the project has them
---
# A project names where the output of a step stands

*A draft. Nothing is filed. I found no issue that covers it.*

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Design | agent | Written with the build on `provisional/output-place` |

## Overview

**What it is.** One setting names another file, folder or part of a file for the output of a step.

**What changes for you.** You keep your documents where you like. SE asks for them and reads them there.

**What you decide.** Is one line in the settings right, or do you want a mark in the document itself?

Outcome: no project has to move its documents to use the installed process.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes | | "A project names where an output stands." |
| O2 | Which checks show it is done? | yes | | `TestEveryOutputCanMove`, `TestAPlaceThatCannotBe`, `TestOutputsStandWhereTheProjectSays`, `TestTheStepsFollowThePlaces` (F31.b). |
| O3 | Do the run flags follow the criteria? | yes | | Not trivial: a wrong place could hide a finished step. |

## Design

`process.outputs` is a text: "2.1 = stories/, 3.2 = docs/requirements.md". After SE has loaded the installed process, it puts the new place wherever the old one stands: what the step owns, takes and must hold, and the outputs that a hold answers. The state, the guidance and the server get the process from this one place.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes | | New: the setting `process.outputs`; `InstalledFor` and `OwnPlaces` in `se/internal/process/places.go`. |
| D2 | Does it change a contract? | no | | One setting more; no message changes. |
| D3 | Which traps could sink the implementation? | yes | | (1) A value that SE passes over in silence: a map, a list, two lines. A wrong place warns, and the usual one counts. (2) Two steps at one place. (3) A project that goes on with the full process by its history: its proof stands at the old or the new place. |
| D4 | Will the implementation be trivial? | no | | See O3. |
| D5 | Can the implementation run in an API session? | yes | | It needs nothing from the owner. |
| D7 | Does the module state only things about itself? | yes | | The process says where its outputs stand. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | Setting or mark | Both can name a place | A yes or no | It is how you work | The setting | |

Bottom line: your documents stay where you have them.
