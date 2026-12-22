---
template: work-item
template_version: 2
kind: test
element: Benchmark
serves: Q4.b
blocked_by:
where: repo
refs:
inherited:
guidance: stories/replay.md
design_api: no
design_trivial: no
implementation_api: no
implementation_trivial: no
design_model:
implementation_model:
estimate_min: 240
---
# RP1 Replay of the learning path

## Overview

Outcome: an agent in the place of a newcomer walks the stories on the installed SE, and a table shows where it gets stuck.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | A run walks the learning path with a stakeholder and a judge. |
| O2 | Which checks show it is done? | yes |  | Q4.b: the table of a smart and a small run names each story, its result, the place it got stuck and its cost. |
| O3 | Do the run flags follow the criteria? | yes |  | It needs a container with the agent's program and a real shell, so no part runs in an API session. The judge and the person are new, so no part is trivial. |

Bottom line: a replay shows what an agent makes of SE's guidance; the recorded walks cannot show that.
