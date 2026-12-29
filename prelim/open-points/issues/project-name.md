---
template: work-item
template_version: 2
kind: defect
element: Agent
serves: [F1.b]
blocked_by: 
where: ["se/internal/app/", "se/internal/agent/", "se/internal/process/"]
refs: [""Done without you", row WALK7"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: true
design_trivial: true
implementation_api: true
implementation_trivial: false
noticed: SE says the name of your project and not that of a folder
design_model:
implementation_model:
estimate_min: 60
---
# SE calls your project by its name everywhere

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** A new project gets its name from the repository on the server (the row WALK7). Some answers of SE still use the name of the folder on the computer. In a session in the cloud, or in a second copy of the project, that is another word, and it looks as if SE speaks of another project.

**Wanted.** One place gives the name, and every answer, page and message takes it from there. Where a project has no name, the folder still gives it.

Outcome: no answer of SE names the folder where the project has a name.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | One name for the project. |
| O2 | Which checks show it is done? | yes |  | F1.b: a project in a folder with another name: the start, `se next`, `se status`, a step, a gate and a page all say the name of the project. A search of the code finds one place that reads the folder. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. The design is trivial; the implementation is not, for the places have to be found. |

Bottom line: SE speaks of your project by its name.
