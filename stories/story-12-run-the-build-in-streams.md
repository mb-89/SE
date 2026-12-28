---
kind: story
id: Story 12
title: "run the build in streams"
traces: [Efficiency]
---

# Story 12: run the build in streams

**Want**

As a user, I want to run the implementation in parallel streams with sync points, and to backlog what does not fit. The goal is that the build meets its deadline and the trace stays clean.

On the path, a colleague shows you this on day 4.

| You do | SE does |
|---|---|
| Open the implementation plan | Shows the work packages in streams that run in parallel, each with its own agents, and the sync points between the streams |
| See that three streams do not fit before the deadline | Shows each stream's projection against the deadline: work packages left, times the measured time per work package |
| Backlog one feature, with a short reason | Marks the item backlogged. Clips it and everything below it from the trace and from the reviews. Only you can backlog; SE refuses the agent |
| Look at the plan again | Shows two streams. The clipped stream waits in the backlog |
| Run the build | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small |
| Point at a backlogged item from outside its branch | Reports a missing reference, as for a deleted item. A link from inside the clipped branch to the outside is ignored |
| Sign off the gate | Shows each backlogged item with its reason and asks: keep it backlogged, or work on it? |

## Usage

### Open the implementation plan
```shell
se cockpit
# expect: opens the cockpit page: the streams over time, each with its packages and agents, and the green points
```
```session
/se:cockpit
# expect: the link to the cockpit page
```
The cockpit is one of the pages of IF4.c. There is no `se plan`: the plan is read in the cockpit.

### See that three streams do not fit before the deadline
```shell
se cfg set plan.deadline 2027-03-01 --project --why "first customer delivery"
# expect: the cockpit draws the deadline, and each stream's projection against it; no time is in the repository
```
The deadline is a project setting, not a flag.

### Backlog one feature, with a short reason
```page
cockpit: on F12, press "Backlog", reason "not needed for the first customer"
# expect: F12 and everything below it leave the trace and the reviews; the cockpit lists F12 under "backlog"
```
Backlogging is a reserved act (F53, F64), and the cockpit is its one place: there is no `se backlog`, and the agent
has no tool for it. If the shell ever needs it, it becomes a subcommand of `se cockpit`, with its reason.

Provisional since 28 December, until the person decides: you say it to the agent in plain words, with your reason. An issue names
F12, the reason and what leaves with it, and your yes to that issue does it.

### Look at the plan again
```shell
se cockpit
# expect: two streams; the clipped one is listed under "backlog"
```

### Run the build
The plan is blessed (Story 11). You work your queue, and the cockpit shows the progress.
```page
cockpit: open the progress map
# expect: the streams run in parallel; each package is done, in work or waiting
# expect: each green point is green or red, from its integration test
```
There is no `se build`: the build is the flow of Story 11, run and watched in the cockpit.

### Point at a backlogged item from outside its branch
```session
link F12 from the design of F3
# expect: a missing reference, as for a deleted item: an error in the list of findings, and the status bar's E count goes up
# expect: a link from inside F12's branch to the outside gives no finding
```

### Sign off the gate
```page
cockpit: open the process view
# expect: the iteration's chapters and steps, the step in work, and each gate with its state
cockpit: open the issue of gate 6
# expect: each backlogged item with its reason and its two answers, "it stays" or "into the work", and the line to write for the second
cockpit: on the issue of gate 6, press "Bless"
# expect: the gate is passed, and each item stays in the backlog but those that the bless forwards to an issue
```
The gate verdict is a reserved act (F61, F64): you bless the issue of the gate in the cockpit. There is no `se gate`.
