---
id: DEC5
template: se-std/item/raid
type: decision
probability: 3
impact: 4
state: superseded by the 5.4 records (iteration 2)
from: "5.4"
tripwire: a harness lowers or removes subagent nesting
fallback: "workers as separate sessions started by the task runner (old SE pattern, K4.1)"
---

K4 Step work: Harness subagents and custom agents; Task runner (`just`, go-task); CLI generated from the component registry; Scaffold first: a tool writes the frame, the agent fills it; Steps as build targets. Rejected: K4.1, K4.3, K4.4, K4.9.

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
