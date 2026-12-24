---
kind: use-case
id: UC15
title: "Build on two fronts"
traces: [Story 11]
---

# UC15 Build on two fronts

Main path: bless the architecture; it becomes work packages, each with its place in the plan. Bless the design of the first ones; their tests are red first. Your queue holds the design input of the next packages and the output of finished ones. Agents build what you blessed, and the acceptance tests turn green. At a milestone, the whole is checked against the architecture.
Variations: a colleague takes a package on their machine and works it with their agent, or by hand in the HTML form. Before you leave, you bless more design input; agents build it overnight, and the output waits in your queue.
Failures: the queue is long: no new design starts until you have reviewed some. A package finds something: it goes into the design input of a later package, not back into the plan. The milestone check fails: you see where the build departs from the architecture.
From: story 11.
Relies on: A4, DEP4, DEP5.
Touches: You, Colleagues, Agent, Version control and its host.
