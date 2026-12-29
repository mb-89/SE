---
template: work-item
template_version: 2
kind: defect
element: Checks
serves: [Q5.a, Q5.c, F31.b, F32]
blocked_by: ["#3059"]
where: ["se/internal/checks/", "se/internal/state/checkpoint.go", "se/internal/work/state/", "se/internal/items/", "se/internal/app/", "se/internal/hub/module.yaml"]
refs: ["branch provisional/items, commit 712e0b30a", "#3041: the test of the remedies"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: fewer false warnings, and SE calls your project by its name
design_model:
implementation_model:
estimate_min: 180
---
# SE reads your texts rightly and says what is true

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** Four small faults, found by walks and readers, in which SE misreads a text or sends an agent the wrong way. One agent repairs them in one go.

**What changes for you.** Fewer false warnings, and SE calls your project by its name.

**What you decide.** Nothing now.

### For the builder

#### 1. Messages on the way through the chapters

1. **A warning for a long sentence at each item.** An item in the form that SE itself prints, "Line: ... How it works: ... Seams: ...", counts as one long sentence, for no label ends with a full stop. Two small projects got 7 and 12 of them. A line that begins with a label should begin a sentence. Tables get no such warning.
2. **"No test command is written down", though the line is there and says "none".** It should say: the line says none, and this package has code.
3. **A card that says "None, the trial is thrown away".** Step 6.4 takes this. The later steps take a package as one without code only when the card has the bare word, and their message does not name the card. To look at first on the newest state: the reader saw it before the last repairs.
4. **The words of gate 7 on a parked package.** They can be read as if it might stay parked with a name. The check wants it merged or put into the backlog, and step 7.4 does not say so.

#### 2. A line that only mentions an item

**What happens.** SE takes a line that begins with an ID for that item. "UC1 to UC9 stand in SPEC.md" counts as a new use case with nothing in it, and the step is refused or the trace shows a gap that is none.

**What is built.** `provisional/items` (712e0b30a). A line about several items, and one that only says what becomes of an item ("S3 stays"), are left out. A line with a label or a result always counts. The first form of the rule lost failed results; a second reader found it, and it is repaired.

**What is missing.** The join with chapters 1 to 7 as they are now, whose reader of items changed since, and a run by impact.

#### 3. Three errors of the hub

**What happens.** The errors hub-040, hub-041 and hub-045 say "run the installer again". No command is named, and an agent or a person has to guess which one.

**What is there.** #3041 brought a test that a remedy with the words "one version" names `RUNME setup`. It leaves these three out by name, for they use other words.

**Wanted.** Each of the three names its command, such as `se/RUNME setup repair`, and the test finds every remedy that needs an install, whatever its words.

#### 4. The name of the project

**What happens.** A new project gets its name from the repository on the server (the row WALK7). Some answers of SE still use the name of the folder on the computer. In a session in the cloud, or in a second copy of the project, that is another word, and it looks as if SE speaks of another project.

**Wanted.** One place gives the name, and every answer, page and message takes it from there. Where a project has no name, the folder still gives it.

Outcome: each of the four is repaired with a test.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE says what is true. |
| O2 | Which checks show it is done? | yes |  | F32: an item in the printed form gives no warning for a long sentence. Q5.a and Q5.c: each message above names the line, the file or the command that mends it. F31.b: a mention of an item is left out, and a failed result never. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: how an item is read holds for every text. |

Bottom line: an agent never repairs what is not broken.
