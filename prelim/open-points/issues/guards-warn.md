---
template: work-item
template_version: 2
kind: change
element: Guard
serves: [F51.a, F51.b, F64.a]
blocked_by: ["#3059"]
where: ["se/internal/guard/", "se/internal/settings/", "se/internal/checks/landing.go (new)", "se/internal/learn/retro/work.go", "se/internal/agent/"]
refs: ["branch provisional/warn-not-wall: prelim/warn-not-wall/build.md", "branch provisional/warn-not-wall-text: the list of all refusals and the new words", "#2734 and #2902: each has a branch that stands on this one"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: agents stop less often, and what goes outside is still refused
design_model:
implementation_model:
estimate_min: 300
---
# SE warns an agent, and refuses only what goes outside

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** By your direction of 28 December SE warns an agent and stops only what cannot be undone or leaves the machine. The first part is in: agents change settings by themselves, and a short list still needs you. The rest is built and not joined.

**What changes for you.** Agents stop less often, and what goes outside is still refused.

**What you decide.** Nothing now.

### For the builder

**Where it stands.** The first part is on `provisional/all` (the row GUARD1), the rest on `provisional/warn-not-wall`, at b43c921d5.

**Built there:**

- A rule without a level warns. Only a rule that is marked so refuses, and one test holds the whole list of these.
- What nobody can read is refused only when the hidden part has a word that reaches outside.
- A step that lacks something is saved with a mark, and does not count as done.
- A push into the shared branch is judged against what stood before an agent lowered a check.

**Still to build:**

1. A warning that the agent hears at its next call, once, and again after its memory was cut.
2. The log says which guard warned and what for; the retro says "overrode 0 times" today, whatever happened.
3. The texts: the rules of the agent, and the requirements F11, F51 and F64. Their new words stand below the old ones as proposed.
4. SE looks at its own guards also before each push, merge and release, and not only when a session starts. F10.b asks for it, and nothing does it.
5. An agent that pushes by hand gets a warning that names `se push` and goes on, on its own branch and into the main one (F26.e, answer q25). Today the first passes with no word and the second is refused.

**Limits, to know before a yes.** It stops a mistake and no fraud: who writes the records by hand is believed. The first push of a project runs no tests.

Outcome: an agent is stopped only at the listed acts, and every other rule of SE warns it.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | Guards warn, and only some refuse. |
| O2 | Which checks show it is done? | yes |  | F51.b: `TestTheShippedLevels` holds the list of rules that refuse; each other rule gives a warning and lets the call go on. F51.a: a forced push and a private word in a push are still refused. F64.a: only the person makes a setting of the short list weaker. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation: the new words stay marked as proposed. Not trivial: the join is large. |

Bottom line: an agent is not held up by SE for what can be undone.
