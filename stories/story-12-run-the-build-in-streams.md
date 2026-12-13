---
kind: story
id: Story 12
title: "run the build in streams"
---

# Story 12: run the build in streams

**Want**
As a user, I want to run the implementation in parallel streams with sync points, and to backlog what does not fit, so that the build meets its deadline and the trace stays clean.

On the path, a colleague shows you this on day 4.

| You do | SE does |
|---|---|
| Open the implementation plan | Shows the work packages in streams that run in parallel, each with its own agents, and the sync points between the streams |
| See that three streams do not fit before the deadline | Shows the estimate of each stream against the deadline |
| Backlog one feature, with a short reason | Marks the item backlogged. Clips it and everything below it from the trace and from the reviews. Only you can backlog; SE refuses the agent |
| Look at the plan again | Shows two streams. The clipped stream waits in the backlog |
| Run the build | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small |
| Point at a backlogged item from outside its branch | Reports a missing reference, as for a deleted item. A link from inside the clipped branch to the outside is ignored |
| Sign off the gate | Shows each backlogged item with its reason and asks: keep it backlogged, or work on it? |
