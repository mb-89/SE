---
id: IF9
title: Foreign projects
template: requirement
status: done
statement: |-
  SE shall read from a foreign project only its house rules. These are its agent files, its contribution guides, and what its code and history do (F13.a).
  As defined in chapter 6.1.
kind: interface
phases: [5a]
facets:
  - verification:
      methods: [inspection]
      pass: Inspection of a session's reads in a foreign project
why: Others' projects keep their ways
traces: [UC6]
adds: What SE reads in a foreign project
---
