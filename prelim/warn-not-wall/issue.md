---
template: work-item
template_version: 2
kind: feature
element: Guards
serves: ["F51.a", "F51.b", "F51.c", "F51.d", "F11.a", "F11.c", "F11.d", "F11.i", "F22.b", "F26.a", "F64.a"]
blocked_by: []
where: ["se/internal/guard/", "se/internal/process/", "se/internal/settings/", "se/internal/checks/", "se/internal/state/", "se/internal/land/", "se/internal/learn/", "se/internal/agent/", "se/internal/cli/", "se/internal/msg/", "board-export/work.md", "stories/", "use-cases/"]
refs: ["branch provisional/warn-not-wall-text: prelim/warn-not-wall/refusals.md has each place in the code, change-request.md the wording of each requirement", "#3030: the hook of Git, where a push is checked", "#2902: private words on the way out", "#2985: the yes in the chat"]
corrects:
inherited:
guidance: [work agent, Go code, interfaces, RULES.md]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: agents are warned, not blocked; agents change settings themselves, and one word undoes it; work without your yes can stand on main and is called provisional; the retro shows how often warnings are heeded
design_model:
implementation_model:
estimate_min: 480
---
# PS3.6 SE warns, and stops only what goes outside

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-28 | Card |  | Draft of an agent, not filed |

## Overview

**What it is.** SE warns agents instead of blocking them. It stops them only on the way out: releases, writes to GitHub, and pushes with an open error.

**What changes for you.**

- Agents push onto main when no error or critical finding is open. Without your yes such work is called "provisional".
- Agents change settings themselves. SE notes who, when, why and the old value; say "undo" to take one back.
- The price: an agent can delete files outside the project, and nothing brings them back.

**What you decide.** Only you say yes to issues, chapters and releases. Your yes puts this in. Nothing else to decide.

Outcome: an agent works without being blocked, each warning and each changed setting is on record, and nothing broken goes onto main or into a release.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Let SE warn an agent, and stop only what goes outside." |
| O2 | Which checks show it is done? | yes |  | F51.a: a named action runs and its answer holds the warning; a wall refuses. F51.b: an agent lowers a guard, but not that of a wall. F51.c: only the person overrides a wall. F51.d and F22.b: the retro shows each warning, how often it was heeded, and each changed setting. F11.a, F11.c, F11.d, F11.i: an agent changes a setting; the record has who, when, why and the old value; undo gives it back. F26.a: an error stops a push onto main and a warning does not, at each way in. F64.a: a yes of an agent is refused. |
| O3 | Do the run flags follow the criteria? | yes |  | It needs nothing of the person while it is built, so it is an API run. It is not trivial: it changes what SE refuses. |

### For the builder

- **Words of the opening:** "writes to GitHub" are the walls R7, R10 and R11. "Pushes with an open error" is R5, R6, R14 and R16. "Provisional" stands in the commit of a merge without a yes.
- Twenty places keep refusing, 32 warn from now on; all others are no judgement. The list is `refusals.md`; begin with its part "Start here".

Bottom line: SE stops what leaves the machine, and tells the rest.

## Design

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes |  | `guard/check`, `cfg/set`, `cfg/renew`, `settings/effective` and the log keep their names. New: `se cfg undo`, and a line in the log for each warning and how it ended. |
| D2 | Does it change a contract? | yes |  | `cfg/set` and `cfg/renew` are no reserved acts any more; the entry of a project setting gets the fields `was` and `at`. |
| D3 | Which traps could sink the implementation? | yes |  | A rule with no level is a wall today: turn the default first. A push that SE cannot read: CH6. A test that holds a refusal is read one by one, not swept. |
| D4 | Will the implementation be trivial? | no |  | Two contracts change, and the retro gets a new table. |
| D5 | Can the implementation run in an API session? | yes |  | It needs nothing from the person. |
| D7 | Does the module state only things about itself? | yes |  | Each rule states its level in its own module; `guard/check` collects them. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | Settings that open a wall towards the outside need the yes of the person | no exception | they decide what leaves the machine, and an agent could open its own way out |
| CH2 | An agent lowers the level of any check for its own work and its own branch. For a push into main and for a release the level from before counts, unless the person changed it | the lower level counts everywhere, and the push names it | the person wants broken work kept out of main and out of a release |
| CH3 | A write to GitHub around the flow refuses | it warns | the ways of the flow check a card before it goes there |
| CH4 | An agent does not read the private notes of the person | it warns | they go to the provider of the model, and nobody gets them back |
| CH5 | A step that lacks something is committed and stays not done | nothing is committed, as today | the work is kept and the state stays true |
| CH6 | A line that the guard cannot read warns, but refuses where it holds the words of a push or a merge | it warns always | else a push could hide in a line that SE cannot read |
| CH7 | A project setting or a guard needs its reason | SE takes it with "no reason given" | the retro needs to know why |
| CH8 | "undo" takes back the last change of an agent | the last one of anybody | the person wants to undo what an agent did |
| CH9 | The full text of a warning comes once, then one line | the whole text each time | it saves words in each turn |
| CH10 | "Heeded" is judged over 10 turns | until the end of the session | a longer window counts chance |
| CH11 | The gate still waits for the notes, and the build for the yes to the plan | they go on, with a warning | they say when a yes counts, and stop no agent |
| CH12 | Before a write outside SE keeps a copy of the old file | the warning alone | nothing else brings the old file back |
| CH13 | Work without the yes goes into main and says "provisional" in its commit. The person said that main is dev; that this holds in a project of the flow too is the reading of an agent | in a project of the flow the merge waits for the yes | main is dev; only a release has to be clean |

Bottom line: each choice is an agent's, provisional until your yes; CH1 to CH13 are P1 to P13 of the change request.
