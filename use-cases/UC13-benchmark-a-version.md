---
kind: use-case
id: UC13
title: "Benchmark a version"
traces: [Story 9]
---

# UC13 Benchmark a version

Main path, only where the benchmark component is installed (SE's own clones; DEC-U12): a release asks whether to run the benchmark. Before an overhaul, SE asks whether to run the benchmark first or to use the last run: the overhaul reads the benchmark history as evidence. The benchmark agent checks the last run and what changed since, and recommends to run or to skip, with its reasons. On a run, it uses the same setup in its own session and writes the result to the benchmark history.
Variations: start it by hand at any time. A new model starts a new baseline.
Failures: the change is too small to measure: it recommends to skip. The same harness fault hits more than two jobs: the run stops and reports the fault.
From: story 9.
Relies on: A2, A15.
Touches: SE developer, Agent, Benchmark suites.
