---
kind: story
id: Story 10
title: "bless a work item"
---

# Story 10: bless a work item

**Want**
As a user, I want each piece of work as one page that SE proposes and I bless twice, first the design input and then the output, so that I steer the work without writing it.

| You do | SE does |
|---|---|
| Open the review queue | Shows the work items that wait for you, in the plan's order, each with its age |
| Open a work item | Shows one page: its state and its review rounds, the bottom line first |
| Read the design input: the change, its tests and its plan | Has run the mechanical checks first. Marks open points. Proposes an answer for each decision |
| Take each proposal or write what you want instead, then bless the design input or send it back | Records your answers. On a change, reworks the design input and counts a round. On a blessing, freezes it |
| Go on with other work | Its agent does the work. SE runs the tests itself |
| Later the same day, open the output | Shows the agent's checklist, the evidence from SE's own test run, and the deviations |
| Bless the output, or send it back with a note | Merges the work into `main`, or reopens it with your note |

## Usage

### Open the review queue
```shell
se queue
# expect: the items that wait for you, in plan order, each with its age
```

### Open a work item
```shell
se open WP-12
# expect: opens one page: state and review rounds, the bottom line first
```

### Read the design input: the change, its tests and its plan
The page shows the mechanical checks as run, the open points marked, and a proposal on each decision.

### Take each proposal or write what you want instead, then bless the design input or send it back
On the page: one switch per decision, set to its proposal, then "Bless" or "Send back".
```shell
se bless WP-12 input
# expect: the design input is frozen with its fingerprint
se bless WP-12 input
# expect: refused when the agent runs it: "only the person blesses"
```

### Go on with other work
```shell
se queue
# expect: WP-12 is gone from the queue while its agent works
```

### Later the same day, open the output
```shell
se open WP-12
# expect: the agent's checklist, SE's own test run as evidence, and the deviations
```

### Bless the output, or send it back with a note
```shell
se bless WP-12 output
# expect: merges the work into `main`
se send-back WP-12 --note "The cold start case is missing"
# expect: reopens WP-12 with the note
```
