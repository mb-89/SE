---
id: IF7
template: se-std/item/requirement
kind: requirement
type: interface
phases: ["1", "6"]
from: [UC13]
---

Benchmark suites. SE shall exchange with a benchmark suite:

a. In: the suite's tasks, read unchanged.

b. Out: each run's result as one record in the benchmark history, with SE's version, the model, the harness and the settings (F55.c).

As defined in chapter 6.1.

## Verification

a. Test with a recorded suite: the tasks are unchanged

b. Inspection of a record

## Why

Numbers have one owner

## Adds

Tasks read unchanged; one record per run with its setup

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `7903d5091` (21 December) splits sentences in the text (b). Only punctuation, the order and small words differ.
