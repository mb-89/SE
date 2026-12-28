---
name: experiment
description: A claim is tested by trying to refute it.
kind: rule
tags: [experiment]
---

Write four things before the run:
1. Claim: one sentence.
2. Prediction: what we observe if it is true, with a number where possible.
3. Refutation: the result that proves it wrong.
4. Budget: the most time and tokens it may cost.
Then run the cheapest test that could refute the claim. The result is: survived, refuted, or no answer within the budget. A claim that
survived is not proven, only not refuted. Test only what can change a decision.
