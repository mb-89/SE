---
id: IF2
title: Package managers
template: requirement
status: done
statement: 'SE shall need on the machine only winget on Windows or the system package manager on Linux:'
kind: interface
phases: ['4', '6', '8']
facets:
  - letter: a
    name: Install
    text: the RUNME script installs every other dependency through a tool installed from there.
    verification:
      methods: [demonstration]
      pass: Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d
  - letter: b
    name: Upgrade
    text: only after the person confirms the list (F1.c).
    verification:
      methods: [demonstration]
      pass: Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d
  - letter: c
    name: Remove
    text: |-
      SE removes what it installed (F17).
      As defined in chapter 6.1.
    traces: [UC8]
    verification:
      methods: [demonstration]
      pass: Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d
why: 'The bare host: nothing to install by hand'
traces: [UC1, UC8, DEP2, Efficiency]
adds: Only winget or the system package manager is needed
---
