---
kind: use-case
id: UC16
title: "Run streams and backlog work"
traces: [Story 12]
---

# UC16 Run streams and backlog work

Main path: SE groups the work packages into streams that run in parallel, with sync points between them. It shows each stream's estimate against a deadline you name, if any. You backlog an item with a reason. Only you can, never the agent. SE clips it and everything below it from the trace and from the reviews. The streams run and sync at each sync point. At the gate, which you sign off, SE shows each backlogged item with its reason. It asks: keep it backlogged, or work on it? Your yes to the gate leaves each there that you do not name.
Variations: one stream only. Unbacklog an item in a later iteration, and backlog a part below it. At the top rung of autonomy, an agent may backlog and sign off a gate; the gate still shows what was backlogged. Provisional since 28 December, until the person decides: no agent signs off a gate, for only a person is at the top rung.
Failures: the agent tries to backlog an item: SE refuses, and tells you. An item outside a clipped branch points into it: a missing-reference error, as for a deleted item. A link from inside the branch to the outside is ignored.
From: story 12.
Relies on: A4, A5.
Touches: You, Agent.
