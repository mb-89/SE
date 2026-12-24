---
id: IF1
title: Agent
template: requirement
status: done
statement: 'SE shall work with the person''s agent (Claude Code, local or in the cloud) through its harness:'
kind: interface
qualities:
  - 'compatibility: interoperability'
phases: ['4', 5a, '8']
facets:
  - letter: a
    name: Tools
    text: SE offers its tools through MCP, generated from the one registry.
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: b
    name: Hooks
    text: 'SE takes the harness''s events: session start, before and after a tool call, compaction, session end.'
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: c
    name: Guidance
    text: SE gives the agent only the guidance and agent files that the step needs (F8).
    traces: [UC4, Guidance]
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: d
    name: Child sessions
    text: delegated work runs in child sessions. Each gets a brief, and gives back its result and a field report.
    traces: [UC4, Efficiency]
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: e
    name: Transcript
    text: SE reads the harness's transcript for times, commands and tokens (F22.a).
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: f
    name: Notes
    text: SE keeps notes in a session artifact where the harness offers one (F54.b).
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
  - letter: g
    name: Registration
    text: SE registers with the harness at install and removes itself at uninstall.
    verification:
      methods: [test, demonstration]
      pass: 'Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1'
why: The agent does the work; SE steers it through the doors the harness has
traces: [UC1, UC2, UC3, UC4, UC5, UC6, UC7, UC8, UC9, UC11, UC12, UC13, UC14, UC15, UC16, DEP1, every]
adds: 'The harness channels SE uses: MCP, hooks, child sessions, transcript, registration'
---
