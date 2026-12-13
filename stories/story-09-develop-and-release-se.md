---
kind: story
id: Story 9
title: "develop and release SE"
---

# Story 9: develop and release SE

**Want**
As the developer of SE, I want to change SE, release it and measure each release against a plain agent, so that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Land the work | Lands it on the default branch when its checks pass |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |
| Read the overhaul | Asks the same question for the overhauled version, released or not |
