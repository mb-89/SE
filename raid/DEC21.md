---
id: DEC21
template: se-std/item/raid
type: decision
probability: 2
impact: 4
state: open
from: "5.4 record 9b"
tripwire: A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output).
fallback: "Exact tree, fast-forward (runner-up of 9b)."
---

L9 Output content hash (Work queue).

Why: Accepted.

Binds: A bless binds to the hash of the package's output, so an unrelated merge into main ahead of it keeps it valid. It also stays valid after an agent solved a merge conflict in the output, and when the output has a change that the bless did not cover.

Rejected: L11 Exact tree, fast-forward (scored 0 against 6 for the choice).

## Decided since 21 December

24 December, answers of the person in `ch5/i2/decisions-2026-12-24.md`: a yes to a result still counts after an agent solved a merge conflict in it (q19); a result with a change that the yes did not cover goes in without a second yes (q20). The words before:

- the entry: it ended with "so an unrelated merge into main ahead of it keeps it valid."

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
