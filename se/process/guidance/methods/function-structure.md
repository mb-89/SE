---
name: function structure
description: "Function structure (Pahl & Beitz, IDEF0, INCOSE)"
kind: rule
tags: [function-structure]
---

**Function structure** (Pahl & Beitz, IDEF0, INCOSE)
A function turns an input flow into an output flow: verb plus noun, and the output differs from the input. Requirements say what a person gets; flows say what passes inside.
A flow record: id, name, kind (artifact, signal, store, control), type, unit where it has one, producer, consumers. Checks: no untyped flow; types match at each join; levels balance.
The function DSM (also the N² chart) is derived from the joins, never drawn. Clustering it gives the clusters, one or two levels. With the allocation (a DMM), the element DSM follows: DSM(elements) = DMMᵀ · DSM(functions) · DMM. A flow between two box rows also marks which options fit together: a type mismatch rules the pair out. Use: 4.1, 4.4, 5.5.
