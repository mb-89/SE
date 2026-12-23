---
id: IF7
title: Benchmark suites
template: requirement
status: done
statement: 'SE shall exchange with a benchmark suite:'
kind: interface
phases: ['1', '6']
facets:
  - letter: a
    name: In
    text: the suite's tasks, read unchanged.
    verification:
      methods: [test]
      pass: 'Test with a recorded suite: the tasks are unchanged'
  - letter: b
    name: Out
    text: |-
      each run's result as one record in the benchmark history. The record has SE's version, the model, the harness and the settings (F55.c).
      As defined in chapter 6.1.
    verification:
      methods: [inspection]
      pass: Inspection of a record
why: Numbers have one owner
traces: [UC13]
adds: Tasks read unchanged; one record per run with its setup
---
