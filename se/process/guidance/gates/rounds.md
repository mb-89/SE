---
name: how the rounds run
description: How the review rounds of a gate run.
kind: rule
tags: [review]
---

The gate starts outside reviewers, each with a fresh context. From quack v3's review rounds (`meth-review-rounds.md`), with form first and the steelman added. Rounds 2 to 6 run as a goldfish: a fresh session that gets the work and this method, never the author's context, because the author reads in what they meant. Round 1 has its own goldfish check. A first pass reviews everything. A later iteration reviews only what changed since the last passed gate, and what that change touches. Until tracing is mechanical, round 4 checks traces by hand.

How SE takes it: a thing that fails the gate stands in the report on a line of its own, `The gate fails: ...` with the reason. The person reads it first. They bless the issue of the gate, or send it back: then the same issue is worked again, with a new preparation and the rounds again.
