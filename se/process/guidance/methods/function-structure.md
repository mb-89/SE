---
name: function structure
description: Functions, and the flows between them.
kind: rule
tags: [function-structure]
---

A function turns an input flow into an output flow. It is written as a verb and a noun, and its output differs from its input.
Requirements say what a person gets; flows say what passes inside.
A flow has an ID, a name, a kind (artifact, signal, store, control), a type, a unit where it has one, a producer and its consumers.
Check: no flow without a type, the types match at each join, and the levels balance.
The table of functions against functions (DSM) is derived from the joins, never drawn. Clustering it gives the groups. A mismatch of types
between two functions also says which options do not fit together.
