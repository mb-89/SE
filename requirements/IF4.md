---
id: IF4
title: You and the SE developer
template: requirement
status: done
statement: 'SE shall talk to a person through these channels; the SE developer uses the same ones:'
kind: interface
qualities:
  - interaction capability
phases: ['4', 5a]
facets:
  - letter: a
    name: Chat
    text: the agent's chat. The chat has the status bar (spike SP6; until it holds, a start report) and the next step. The chat also has refusals with cause and remedy (Q5), progress (Q15), commands (`/se:<command>`), help (`/se:help`), notes.
    verification:
      methods: [test]
      pass: Test per facet
  - letter: b
    name: Commands
    text: each command declares what it does in the shell (`se <command>`), in a session (`/se:<command>`) and as an agent tool, and appears only where it declares something. A command exists only where it has a mechanical part; the rest is plain words to the agent (Q20).
    traces: [Without an agent, every]
    verification:
      methods: [test]
      pass: Test per facet
  - letter: c
    name: Pages
    text: 'HTML pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, backlogging, the progress map and the queue. The cockpit also holds the process view with the gates and their bless, the trace, the settings (F11). Each page''s usage is in the stories (6.1).'
    traces: [UC4, Without an agent, every]
    verification:
      methods: [test, demonstration]
      pass: 'Test: every template renders as a view and a form from the base; demonstration per page'
  - letter: d
    name: Install line
    text: one line in the README (F1.a).
    verification:
      methods: [demonstration]
      pass: Demonstration (Q4)
  - letter: e
    name: Filter
    text: 'every list in the shell, the session and the pages takes one filter language: words, `name: value`, `and`, `or`, `not`, brackets, wildcards and regular expressions.'
    verification:
      methods: [test]
      pass: 'Test: one filter gives the same items in the shell, the session and the cockpit'
  - letter: f
    name: Cloud
    text: 'every act of a person is reachable without a shell: as a session command or on a page.'
    verification:
      methods: [inspection]
      pass: 'Inspection: each act of a person in the stories has a session command or a page'
  - letter: g
    name: Dictation
    text: 'every field where a person writes in SE''s pages takes dictation: a microphone button uses the browser''s speech recognition (Chrome, Safari, Edge). Where there is none, it says how to use the device''s own dictation. SE ships no speech model.'
    traces: [UC4, Efficiency, every]
    verification:
      methods: [test, demonstration]
      pass: 'Test with the speech API faked: the dictated text lands in the field, and a browser without it shows the hint; demonstration on a phone'
why: One way to talk, one look for every page
traces: [UC1, UC2, UC3, UC4, UC5, UC6, UC7, UC8, UC9, UC11, UC12, UC13, UC14, UC15, UC16, UC17, every]
adds: The four channels, commands that declare their places, the page set on one base template, one filter language, every act reachable without a shell
---
