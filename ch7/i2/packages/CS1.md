---
id: CS1
title: Every card in shape
kind: chore
in: []
where: [ch6/i2/packages.yaml, ch6/i2/verify65.py, the card writer]
estimate_min: 90
---
## Versions

| Version | Event | What changed |
|---|---|---|
| v1 | Card | From DEC-U68: no grandfathering for estimates. (CS1; PL1 is the plan-tool group.) |

# CS1 Every card in shape

**Outcome:** Every open item passes the cockpit's checks, so the Problems list shows real problems only.

## For the person

- About 100 open items have no `estimate_min`: all plan cards and most sandbox outputs. Plan cards also use the old "For the person:" line and have no Outcome sentence.
- CS1 gives every package in `packages.yaml` an `estimate_min`. `verify65.py` refuses a package without one, so the plan cannot lose it again.
- The card writer puts the estimate in the front matter, an Outcome sentence and `## For the person`. All cards are written again from the plan.
- Waiting outputs without an estimate get one in their body before you answer them. Accepted ones close at merge.
- No old card format stays readable (DEC-U52, DEC-U66).

