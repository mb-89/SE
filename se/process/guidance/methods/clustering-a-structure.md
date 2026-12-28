---
name: clustering a structure
description: "Clustering a structure (Baldwin and Clark 2000; Sharman and Yassine 2004; Newman 2006; Hohpe and Woolf 2003) Use: 4.1. Worked example: `ch4/i2/v2/clustering-study.md`."
kind: rule
tags: [clustering-a-structure]
---

**Clustering a structure** (Baldwin and Clark 2000; Sharman and Yassine 2004; Newman 2006; Hohpe and Woolf 2003)
1. Derive the DSM from the flows; a tie counts 1 / (readers of its type).
2. Name the bus by breadth, not by score: the types that about a third of the functions or more write or read. They become design rules (owner, version, contract tests) and leave the clustering.
3. Cluster the rest. Record the share of ties inside groups, modularity Q, and the types crossing groups. These numbers propose groups; they do not score a structure: Q rewards cohesion, not change impact. Score with "Scoring a structure".
4. Push further: ask what would raise the scores, even if it looks outlandish, and judge it in the real world. Moving narrow types onto the bus raises Q but only hides real interfaces (a shared database in disguise). Narrower types raise Q honestly.
5. One big ball that will not split: split a type, move a function, or add a mediator, and run again.
6. Wiring: a hub turns up to n(n−1)/2 links into n spokes. Inside a module, add a local hub when its tied pairs exceed its members.
7. Compare with the subject grouping; regroup unless a named reason keeps it. The crossing types are the interfaces: few, narrow, each a contract.
Known bias: the person prefers a hub from experience; the benchmark runs with the hub on and off (CR-17).
Use: 4.1. Worked example: `ch4/i2/v2/clustering-study.md`.
