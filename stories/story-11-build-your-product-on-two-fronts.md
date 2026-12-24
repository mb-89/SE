---
kind: story
id: Story 11
title: "build your product on two fronts"
traces: [Efficiency]
---

# Story 11: build your product on two fronts

**Want**

As a user, I want my product built on two fronts, design ahead and build behind. The goal is that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | It becomes work packages that each do one thing, with their inputs, outputs, files and tests. What the most work waits for comes first |
| Bless the design of the first packages, with their tests | No build starts before your bless. The tests are red first |
| Work through your review queue | It holds both fronts: the design input of the next packages, and the output of finished ones |
| Bless each work item, or send it back (Story 10) | You set the pace. While too much waits for you, no new design starts |
| Go on while a package finds something | The finding goes into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a green point, look at the new feature | The whole is checked against the architecture |
| Before you leave, bless the design input of five more packages | Agents build them in the evening. Their output waits in your review queue the next morning |

## Usage

You steer the build in the cockpit; there are no commands in this story. The flow behind it is a tool that you can also use alone (Story 16).

### Bless the architecture
```page
cockpit: on the architecture, press "Bless"
# expect: the work packages appear, each with inputs, outputs, files and tests, and no time estimate
# expect: the package that the most work waits for comes first
```

### Bless the design of the first packages, with their tests
```page
cockpit: on the design of a package, press "Bless"
# expect: the build starts after the bless, and each test that the design names is red first
```

### Work through your review queue
```session
# expect: the status bar shows Q5: about 5 items, design inputs of the next packages and outputs of finished ones
# expect: a click on Q5 opens the queue in the cockpit
```

### Bless each work item, or send it back (Story 10)
```page
cockpit: open the progress map
# expect: while too much waits for you, no new design starts, and what you blessed is still built (F57.c)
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
