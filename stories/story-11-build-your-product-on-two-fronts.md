---
kind: story
id: Story 11
title: "build your product on two fronts"
traces: [Efficiency]
---

# Story 11: build your product on two fronts

**Want**

As a user, I want SE to plan the build of my product and run it on two fronts, design ahead and build behind. The goal is that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | Cuts it into work packages that each do one thing: inputs, outputs, files, tests and a reviewer each. Schedules them, risky packages and the longest chain first |
| Bless the plan and the stories' acceptance tests | Shows the plan's baseline and the acceptance tests, all red |
| Work through your review queue | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) |
| Bless each work item, or send it back (Story 10) | Starts workers when 5 or fewer items wait for you, and lets them stop above 10. Never builds faster than you review |
| Go on while a package finds something | Feeds the finding into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a green point, look at the new feature | Runs a check of the whole against the architecture |
| Before you leave, bless the design input of five more packages | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning |

## Usage

Planning and running the build happen in the cockpit; there are no commands in this story.

### Bless the architecture
```page
cockpit: on the architecture, press "Bless"
# expect: the work packages appear, each with inputs, outputs, files, tests and a reviewer, and no time estimate
# expect: scheduled with risky packages and the longest chain first
```

### Bless the plan and the stories' acceptance tests
```page
cockpit: on the plan, press "Bless"
# expect: the baseline is fixed; every acceptance test is listed red
```

### Work through your review queue
```session
# expect: the status bar shows Q5: about 5 items, design inputs of the next packages and outputs of finished ones
# expect: a click on Q5 opens the queue in the cockpit
```

### Bless each work item, or send it back (Story 10)
```page
cockpit: open the progress map
# expect: SE starts workers when 5 or fewer items wait for you, and lets them stop above 10 (F57.c); there is no fixed cap
```

### Go on while a package finds something
```page
cockpit: in the queue, open WP-14
# expect: the finding from WP-9 is in its design input; the plan is unchanged
```

### Watch the progress
```page
cockpit: open the progress map
# expect: the acceptance tests, green and red, as a burn-up
```

### At a green point, look at the new feature
```page
cockpit: open the progress map
# expect: at a green point, the integration test is green and the check of the whole has run
```

### Before you leave, bless the design input of five more packages
```page
cockpit: on WP-15 to WP-19, press "Bless input"
# expect: queued for the cloud workers; their output waits in the queue the next morning
```
