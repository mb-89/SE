---
id: DEC21
template: se-std/item/raid
type: decision
probability: 2
impact: 4
state: open
from: 5.4 record 9b
tripwire: A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output)
fallback: Exact tree, fast-forward (runner-up of 9b).
---

L9 Output content hash (Work queue).
Why: Accepted.
Binds: A bless binds to the hash of the package's output. So an unrelated merge into main ahead of it keeps it valid.
Rejected: L11 Exact tree, fast-forward (scored 0 against 6 for the choice).
