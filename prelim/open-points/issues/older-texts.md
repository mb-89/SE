---
template: work-item
template_version: 2
kind: content
element: Requirements
serves: [F31.a, F4.a]
blocked_by: 
where: ["requirements/", "raid/", "ch6/i2/packages.yaml", "use-cases/"]
refs: ["decisions-2026-12-24.md: the answers by their IDs", "whole-looks.md: the places"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: below each older requirement stands what you decided later
design_model:
implementation_model:
estimate_min: 120
---
# The older texts say what was decided since

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** You decided things after your requirements were written, and the requirements still say the old. Nobody but you changes their words. So the later decision stands below each, under "Proposed, not decided", with its date and its source. In these texts that is missing:

- **C1, F7, F56, F57, IF4, IF6, DEC18, DEC21:** the flow tool hands out the work, and not SE (answer q39).
- **C1, C13, DEC26, DEC11, DEC15:** one session joins, tests and pushes the finished cards, and no job on GitHub.
- **F4.c:** the note for the next session stays on one computer.
- **F15.a:** a release runs in your folder. **F15.f:** depends on #2541.
- **F26.a, F26.e:** an error stops a push of your own branch too (q5, q10); an agent that pushes by hand is warned (q25).
- **F1.d, F10.a, F60, Q3.a:** what the rows IN1.4, LOOKS1, TL2.2 and SE1 of "Done without you" say.
- **DEC22:** a clear yes in the chat counts, also for a release (q1, q21).
- **D1:** nothing requires Windows, so nothing is owed.

DEC11, DEC15 and D1 have no such section yet. A row to which you said no gets your word and not ours.

**With it:** the plan lines that speak of parts which the flow tool took over get one word each that says so; `whole-looks.md` names the 24 places.

Outcome: each of the texts names the later decision below its own words.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Old texts name later decisions. |
| O2 | Which checks show it is done? | yes |  | F31.a: `se check --trace` finds no place that rests on a decision which its text does not name. F4.a: each added sentence names its date and its source, and no word of the old text changed. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation: nothing here changes a word of the person. Not trivial: each sentence is compared with its decision. |

Bottom line: an agent that reads an old requirement also reads what came after it.
