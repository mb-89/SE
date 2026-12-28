---
name: scoring a structure
description: "Scoring a structure (Parnas 1972; Baldwin and Clark 2000; Sullivan, Griswold, Cai and Hallen 2001; MacCormack, Rusnak and Baldwin 2006; Bouwers et al. 2011; Pisch, Cai, Kazman et al. 2024) Use: 4.1 (proposing groups), 5.5, retro. Worked example: `ch5/i2/elements/`."
kind: rule
tags: [scoring-a-structure]
---

**Scoring a structure** (Parnas 1972; Baldwin and Clark 2000; Sullivan, Griswold, Cai and Hallen 2001; MacCormack, Rusnak and Baldwin 2006; Bouwers et al. 2011; Pisch, Cai, Kazman et al. 2024)
Modularity is change impact: a change to one element has minimal impact on the others (ISO 25010). Cohesion is not modularity.
1. Decision DSM: rows and columns are the decisions (5.4) and the design rules (the hub, the message types, outside formats and services). x depends on y when a change to y may force a change to x. Depend on the shared record (the log, an item, a message type), never on whoever produces it.
2. A fresh agent checks the dependencies before any score is read.
3. Candidates group the decisions into elements; design rules stay apart. Flow clustering may propose candidates; it never scores them.
4. Scores, by tool: M-score over every element (small modules that change alone: size penalty above 5, density across layers and inside); evenness (1 minus the Gini of the element sizes) without infrastructure and side tools, which may be small; the signal is the square root of M-score times evenness, high only when both are high, and a wide gap between the two shows imbalance. Propagation cost checks the whole design. Every cycle between elements is named.
5. Checks: infrastructure is used by many: one used by fewer than two elements is a bad sign. A side tool does one thing, is used directly by a person or an agent, nobody depends on it, and it depends only on infrastructure. A function repeated across several elements points to a missing infrastructure element. Every element reaches outside tools through a port with adapters (best first, a person last), behind a lean interface.
6. Choose among the candidates where neither score rises without the other falling, by drivers. For each element: the types crossing its edge, and whether each side runs without the other.
Known bias: one agent writes the dependencies (hence 2).
Use: 4.1 (proposing groups), 5.5, retro. Worked example: `ch5/i2/elements/`.
