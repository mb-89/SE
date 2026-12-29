---
template: work-item
template_version: 2
kind: content
element: Requirements
serves: [F61.i, F31.b]
blocked_by: 
where: ["stories/", "use-cases/", "board-export/work.md"]
refs: ["the issue on the homes of the exported canvas: where these texts stand afterwards"]
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: your stories say what they assume, and your use cases what they rely on
design_model:
implementation_model:
estimate_min: 120
---
# SE's own chapters 1 to 3 get what is missing

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** SE is built with its own process. Held against the steps of chapters 1 to 3 as they stand now, SE's own documents lack these parts. An agent filled in none of them, for they are yours to say.

- **1.7:** "Business case" stands with the value propositions, and the step asks for it here
- **2.1:** Which story step delivers which value. The stories name their values only in the head of the file
- **2.1:** "Assumes" in 15 of the 17 stories: 3, 3.1, 3.2, 3.3, 4 to 12, 15 and 16
- **2.3:** "Relies on" in UC3, UC6, UC8, UC10, UC14, UC18 and UC19
- **2.3:** The main path in UC13; the variations and the failures in UC18 and UC19
- **3.1:** A row for UC20 in the applicability matrix
- **3.2:** Nothing: all 74 requirements have their fields. F64.d is in the backlog and has no verification

Not looked at yet: the goals of the three kickoffs, and the entries that steps 1.6 and 3.4 ask for.

**How it goes.** An agent proposes a sentence for each gap, with the place in your text that it comes from. You say yes, or another sentence. Where nothing in your text gives an answer, it asks.

Outcome: `se check --trace` and the ends of steps 1.1 to 3.4 find nothing missing in SE's own documents.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | SE's own first chapters are complete. |
| O2 | Which checks show it is done? | yes |  | F61.i: the end of each step of chapters 1 to 3 takes SE's own output. F31.b: each story, use case and requirement has the fields that its step asks for. |
| O3 | Do the run flags follow the criteria? | yes |  | Both phases need the person: the words are theirs. Neither is trivial. |

Bottom line: SE keeps to its own process.
