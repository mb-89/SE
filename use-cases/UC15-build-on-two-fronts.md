---
kind: use-case
id: UC15
title: "Build on two fronts"
traces: [Story 11]
---

# UC15 Build on two fronts

Main path: bless the architecture; SE cuts it into work packages and schedules them. Bless the plan and the acceptance tests, all red. SE keeps about five work items in your queue: design input of the next packages and output of finished ones. Workers build what you blessed, and the acceptance tests turn green. At a milestone, SE checks the whole against the architecture.
Variations: a colleague takes a package on their machine and works it with their agent, or by hand in the HTML form. Before you leave, you bless more design input; cloud workers build it overnight, and the output waits in your queue.
Failures: the queue is long: SE starts no more workers. A package finds something: it goes into the design input of a later package, not back into the plan. The milestone check fails: SE names where the build departs from the architecture.
From: story 11.
Relies on: A4, DEP4, DEP5.
Touches: You, Colleagues, Agent, Version control and its host.
