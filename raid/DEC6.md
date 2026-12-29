---
id: DEC6
template: se-std/item/raid
type: decision
probability: 3
impact: 3
state: superseded by the 5.4 records (iteration 2)
from: "5.4"
tripwire: contextgit cannot report what traces to nothing (F31)
fallback: "OpenFastTrace (K5.5), with Java"
---

K5 Checks: contextgit; Harness PreToolUse/PostToolUse hooks; Vale, plus the Vale agent-tools plugin; Config-level severity, changed only by the person; Ratchet baseline: findings may only shrink; Harness OS sandbox (K5.21, first write guard; the hook guards where no sandbox exists). Rejected: K5.1, K5.10, K5.12, K5.4, K5.5, K5.8.

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
