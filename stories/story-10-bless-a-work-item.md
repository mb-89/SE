---
kind: story
id: Story 10
title: "bless a work item"
traces: [Guardrails]
---

# Story 10: bless a work item

**Want**

As a user, I want each piece of work as one page that I bless twice. I bless first the design input and then the output. The goal is that I steer the work without writing it.

| You do | SE does |
|---|---|
| Open the review queue | Shows the work items that wait for you, those of most value first, each with its age |
| Open a work item | Shows one page: its state and its review rounds, the bottom line first |
| Read the design input: the change, its tests and its plan | The mechanical checks have passed. Open points are marked, and each decision has a proposal |
| Take each proposal or write what you want instead, then bless the design input or send it back | Your answers are recorded. A design input that you send back is reworked, and the round counts. A blessed one is frozen |
| Go on with other work | Its agent does the work. A separate test run checks it |
| Later the same day, open the output | Shows the agent's checklist, the evidence from the separate test run, and the deviations |
| Bless the output, or send it back with a note | The work goes into `main`, or opens again with your note |

## Usage

The queue is in the cockpit, and each work item is one page (IF4.c); there are no commands in this story.

### Open the review queue
```page
cockpit: open the queue
# expect: the items that wait for you, those of most value first, each with its age
```

### Open a work item
```page
cockpit: in the queue, open WP-12
# expect: the work item page: its state and review rounds, the bottom line first
```

### Read the design input: the change, its tests and its plan
```page
WP-12: read the design input
# expect: the mechanical checks as run, the open points marked, and a proposal on each decision
```

### Take each proposal or write what you want instead, then bless the design input or send it back
```page
WP-12: keep each switch at its proposal, then press "Bless"
# expect: the design input is frozen with its fingerprint
```
A bless is a reserved act (F56, F64): only the person blesses, on the page. The agent has no tool for it.
On your own machine this stops slips and short cuts, and is no proof: every program there runs as you. Only a yes on GitHub is a proof, because you sign in there.

### Go on with other work
```page
cockpit: open the queue
# expect: WP-12 is gone from the queue while its agent works
```

### Later the same day, open the output
```page
cockpit: in the queue, open WP-12
# expect: the agent's checklist, the separate test run as evidence, and the deviations
```

### Bless the output, or send it back with a note
```page
WP-12: press "Bless"
# expect: the work goes into `main`
WP-12: press "Send back", note "The cold start case is missing"
# expect: WP-12 opens again with the note
```
