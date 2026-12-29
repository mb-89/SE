---
template: work-item
template_version: 2
kind: design
element: Process
serves: [F61.i, F31.b]
blocked_by: ["#3070"]
where: ["se/process/chapters/", "se/process/cards/ (new)", "use-cases/"]
refs: ["canvas-open.md: all 67 places, by chapter"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: the steps no longer say "open, the person decides" where you gave an answer
design_model:
implementation_model:
estimate_min: 180
---
# The open places of the canvas are settled as each chapter is walked

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** SE's process follows your canvas word for word, and at 67 places the canvas is silent or says two things. Each of them has a reading that holds until you say another, so nothing waits for an answer. Each comes up when its chapter is walked with you.

**What changes for you.** The steps no longer say "open, the person decides" where you gave an answer.

**What you decide.** Nothing now. Each place comes up at the walk of its chapter.

### For the builder

**The five that weigh most:**

1. **What must the parts of the vision say?** The canvas has their headings, such as the bet, the gap and the scope, with SE's own answers and no rule. *Held:* one sentence for each that says what an agent writes there.
2. **Which of these parts does every project fill?** *Held:* all of them.
3. **A part of a chapter is missing at its gate. Does the gate fail at once, or do you decide?** *Held:* the report says that the gate fails, with what is missing first, and you say the word.
4. **May an agent bless the design of a spike or a tool?** One place says yes, another says that no agent blesses. *Held:* yes, for spikes, tools and enablers only.
5. **Who blesses what a spike or a tool brought, when it is done?** The canvas names an agent for its design and nobody for its result. *Held:* you.

The other 62 stand by chapter in the file `canvas-open.md` of the project, with the list of what agents had added to the steps and took out again.

Outcome: each place has an answer, or the reading that is held now stands as the rule.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The open places get settled. |
| O2 | Which checks show it is done? | yes |  | F31.b: for each answer the text of the step has it, and no step prints "open, the person decides" for a settled one. F61.i: the ends of the steps ask for what the answers say. |
| O3 | Do the run flags follow the criteria? | yes |  | The answers come at the walk of each chapter, so the design is written with the person there. The implementation needs nobody. Neither is trivial. |

Bottom line: the process says what you mean at every place.
