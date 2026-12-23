---
id: DEC8
template: se-std/item/raid
type: decision
probability: 3
impact: 4
state: superseded by the 5.4 records (iteration 2)
from: '5.4'
tripwire: a push lands with --no-verify (A8)
fallback: a server-side branch protection that requires the gate's signed status
---

K7 Land and release: Pre-push hook managers: lefthook, prek, pre-commit; "Not rocket science" rule, run locally; cocogitto (`cog bump`) / git-cliff. Accepted deviations in the release record; One release command: check, confirm, tag. Rejected: K7.1, K7.2.
