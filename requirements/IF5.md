---
id: IF5
title: Colleagues
template: requirement
status: done
statement: 'SE shall exchange work with people who do not use SE through files and branches they can handle without SE:'
kind: interface
phases: [5a]
facets:
  - letter: a
    name: Review
    text: the review copy goes out and comes back as one HTML file, by any channel (F59).
    verification:
      methods: [demonstration]
      pass: Demonstration with a browser only, offline
  - letter: b
    name: Fill in
    text: a template form goes out as one HTML file. The colleague fills it in offline in a browser and returns the saved file. SE checks the answers against the template (IF4.c).
    verification:
      methods: [demonstration]
      pass: Demonstration with a browser only, offline
  - letter: c
    name: Take
    text: |-
      a colleague hands in a package that they took as a branch of the project's repository (F57.d). It joins the queue.
      As defined in chapter 6.1.
    verification:
      methods: [test]
      pass: 'Test: a package branch from a colleague enters the queue'
why: A team works with SE even where only one person runs it
traces: [UC17, UC15]
adds: The files and branches exchanged with colleagues
---
