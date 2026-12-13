---
kind: story
id: Story 11
title: "build your product on two fronts"
---

# Story 11: build your product on two fronts

**Want**
As a user, I want SE to plan the build of my product and run it on two fronts, design ahead and build behind, so that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | Cuts it into work packages: inputs, outputs, files, tests, an estimate and a reviewer each. Schedules them, risky packages and the longest chain first |
| Bless the plan and the stories' acceptance tests | Shows the plan's baseline and the acceptance tests, all red |
| Work through your review queue | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) |
| Bless each work item, or send it back (Story 10) | Starts workers while the queue is short, up to the worker cap, and no more while it is long. Never builds faster than you review |
| Go on while a package finds something | Feeds the finding into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a milestone, look at the new feature | Runs a check of the whole against the architecture |
| Before you leave, bless the design input of five more packages | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning |
