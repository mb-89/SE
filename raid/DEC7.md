---
id: DEC7
template: se-std/item/raid
type: decision
probability: 3
impact: 3
state: superseded by the 5.4 records (iteration 2)
from: '5.4'
tripwire: a selector misses an affected test (F29)
fallback: run the whole suite of that language at landing
---

K6 Tests: pytest-testmon; Go test cache plus `go list -deps`; Jest `--onlyChanged` / `--changedSince`; Background runner on change; kern and quack test rules. Rejected: K6.1, K6.7.
