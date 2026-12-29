---
template: work-item
template_version: 2
kind: change
element: Repository
serves: [F26.a, C13]
blocked_by: 
where: ["se/", "stories/", "use-cases/", "board-export/"]
refs: ["branch provisional/all: prelim/all.md lists each piece and each test run"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: the SE that you install has all that stands below "Done without you"
design_model:
implementation_model:
estimate_min: 180
---
# provisional/all goes into main

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** The work of the last week stands on one branch, `provisional/all`, and not in `main`: 49 pieces with 55 decisions, the rows of "Done without you" in the cockpit. An issue that closes as "done" is done there. Until the branch is in `main`, an installed SE has none of it, and a worker that starts from `main` does not find it.

**What you decide.** Your yes brings the whole branch into `main`. A no to a single row does not hold it up: that row is changed afterwards, or before when you say so.

**Before it goes in.**

1. The rows with a no are changed on the branch.
2. One wide run with the real programs. Named tests ran with them after each join, a wide one not since the push guard came in. One test is red on purpose: it wants a line in a workflow of GitHub that was left out (#3030).
3. The branch is joined with the newest `main`, and exactly that state is tested.

**What it does not bring.** These stand on branches of their own, and each has an issue: the hook door (#2760), the help that lists hidden commands (#2864), the speed test (#2904), the rules of the agent (#2914), the list of services (#2651), #2543, #2614, #2902, #3028. The requirements and the register in single files are #2635 to #2637.

**After it.** A new session installs the new SE by its setup script. A running session cannot: the permission check refuses an install there. Only then can an agent close issues, for the SE of today refuses that.

**Not tested at all:** macOS, a real agent through all chapters, and a yes that you typed.

Outcome: `main` holds what `provisional/all` holds, and the tests of the joined state are green.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | One branch goes into main. |
| O2 | Which checks show it is done? | yes |  | F26.a: no error or critical finding is open on the joined state. C13: SE itself ran each check on that state before the push, and the commit names the run. |
| O3 | Do the run flags follow the criteria? | yes |  | The yes is the person's. The implementation runs in a session: it needs the real programs. Neither is trivial: the branch is large. |

Bottom line: what is built becomes the SE that everybody installs.
