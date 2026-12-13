---
kind: story
id: Story 3.2
title: "feed forward a late idea"
---

# Story 3.2: feed forward a late idea

**Want**
As a user, I want to bring in an idea that belongs to an earlier chapter while I work on a later one, so that it reaches the work without a new iteration.

| You do | SE does |
|---|---|
| Name an idea that belongs to an earlier chapter | Records it as a change request at once; the current work goes on |
| Agree to feed it forward, now or at the next gate | Writes the change in the earliest chapter it touches |
| Wait, or go on with other work | Marks what the change makes suspect in the later chapters, from the traces, and reworks only those |
| Read the rework | Lists what no requirement needs any more, code or prose, and removes it on your yes |
| Read what changed at each gate it crosses | Gives each such gate a delta review. A change that touches no requirement, interface, budget or decision gets the tools only |
| Go on with the current chapter | Goes on with the change in |

## Usage

### Name an idea that belongs to an earlier chapter
```shell
se idea "The rig also needs a cold start test" --chapter 3
# expect: says "CR-4 recorded"; the step in work goes on
```

### Agree to feed it forward, now or at the next gate
```shell
se feed CR-4 --now
# expect: writes the change in chapter 3
```

### Wait, or go on with other work
```shell
se suspects CR-4
# expect: lists each item of chapters 4 and later that the change makes suspect, from the trace
```

### Read the rework
```shell
se unneeded CR-4
# expect: lists what no requirement needs any more; removes it only after "yes"
```

### Read what changed at each gate it crosses
```shell
se review gate 4 --delta CR-4
# expect: a delta review; a change that touches no requirement, interface, budget or decision runs the tools only
```

### Go on with the current chapter
```shell
se next
# expect: proposes the step in work again, with CR-4 in
```
