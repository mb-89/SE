---
kind: use-case
id: UC14
title: "Bless a work item"
traces: [Story 10]
---

# UC14 Bless a work item

Main path: open the review queue: the work items that wait for you, those of most value first. Open one, read its design input, set each decision or write what you want, and bless it: the design input is frozen. Later, read its output with the evidence from a separate test run and the deviations, and bless it: the work goes into the default branch.
Variations: send a tab back with a note: it is reworked, and the round counts. Bless several items in a row.
Failures: the mechanical checks fail: the item waits until they pass. The separate test run fails: the output cannot be blessed, and you see why. The work departs from its design input: the output lists each deviation.
From: story 10.
Touches: You, Agent, Version control and its host.
