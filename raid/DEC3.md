---
id: DEC3
template: se-std/item/raid
type: decision
probability: 2
impact: 3
state: superseded by the 5.4 records (iteration 2)
from: "5.4"
tripwire: resume needs more than the git log to find the open step
fallback: "add a derived state view (K2.4 pattern), still from the repository"
---

K2 Session and project state: AGENTS.md as the one house-rules file; Harness session hooks plus default agent; No state file: the state is read from the repository; Checkpoint commit per step (HPC checkpoint and restart); Dispatcher session; House rules from code: Claude Code `/init`, Spec Kit constitution; Copier (`copier copy` / `copier update`); Next step from the process model, not from the agent. Rejected: K2.1, K2.4, K2.6, K2.8.

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
