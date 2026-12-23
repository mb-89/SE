---
id: IF3
title: Other tools and agents
template: requirement
status: done
statement: 'SE shall keep its work readable without SE:'
kind: interface
qualities:
  - 'compatibility: interoperability'
phases: [5a, '8']
facets:
  - letter: a
    name: Documents
    text: Obsidian-compatible Markdown with YAML front matter and wiki links, each link resolving to an existing document.
    verification:
      methods: [test, demonstration]
      pass: 'Test: a link check over a project; open a sample project in Obsidian (demonstration)'
  - letter: b
    name: Templates and data
    text: YAML files (C10) that another tool can read with the template alone.
    verification:
      methods: [test, demonstration]
      pass: 'Test: a link check over a project; open a sample project in Obsidian (demonstration)'
  - letter: c
    name: Logs
    text: |-
      plain text lines with timestamps (Q14).
      As defined in chapter 6.1.
    verification:
      methods: [test, demonstration]
      pass: 'Test: a link check over a project; open a sample project in Obsidian (demonstration)'
why: The work outlives SE and any one tool
traces: [UC10]
adds: 'The formats other tools read: Obsidian Markdown, YAML, plain-text logs'
---
