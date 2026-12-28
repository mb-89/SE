---
name: scoring a structure
description: How well a design is cut into elements, by the impact of a change.
kind: rule
tags: [structure]
---

A structure is modular when a change to one element has little impact on the others. Strong ties inside an element are not the same.
1. Make a table of the decisions and the shared rules against each other (DSM). X depends on Y when a change to Y may force a change to X.
   Depend on the shared record or message, never on whoever produces it.
2. A fresh agent checks the dependencies before any score is read.
3. Candidates group the decisions into elements; the shared rules stay apart.
4. Score each candidate, by a tool where you have one:
   - the M-score says how much can change alone: small elements that nobody else has to follow score high, above 5 decisions less so;
   - the evenness is 1 minus the Gini of the element sizes, without infrastructure and side tools, which may be small;
   - the signal is the square root of M-score times evenness: it is high only when both are high;
   - the propagation cost says how far a change spreads through the whole design.
   Name each loop between elements.
5. Check: infrastructure is used by many. A function that repeats across several elements points to a missing one. Every element reaches
   outside tools through a lean interface.
6. Choose among the candidates where no score rises without another falling, by the reasons for a split.
