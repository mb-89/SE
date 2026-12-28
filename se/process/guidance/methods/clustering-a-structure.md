---
name: clustering a structure
description: How groups come out of the flows between functions.
kind: rule
tags: [clustering]
---

1. Derive the table of dependencies (DSM) from the flows. A tie counts 1 divided by the number of readers of its type.
2. Take out the types that about a third of the functions or more write or read: they become shared rules with an owner and a version.
3. Cluster the rest. The groups are proposals: a good number here says that ties stay inside, not that a change stays inside.
4. Ask what would raise the numbers, and judge it in the real world. Do not hide a real interface to raise one.
5. When one big ball does not split: split a type, move a function or add a mediator, and run again.
6. Compare with the grouping by subject, and regroup unless a named reason keeps it. The types that cross are the interfaces: few and
   narrow.
