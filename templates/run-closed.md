---
# The one message a retro or an overhaul sends SE's session once its report is posted and its issue
# closed (guidance/work/retro/01-procedure.md "Hand back"): a short report, as fleet messages are worded so a
# session's safety check lets them through (work issue "fleet-messages-as-templates"). The report
# and the outcomes are on the run's issue, where SE reads them; the message never asks SE for a
# decision that belongs to the person. Its schema is generated into scripts/interfaces/; no code
# sends it, as kern's door offers no command that does. components/template's package doc owns
# this note's format.
name: run-closed
version: 1.1.0
kind: interface
reader: fleet
says: "A retro's or an overhaul's hand-back, a report: the run's kind and issue number, its report's link on the issue, and what it waits for."
tags: ["message", "retro", "overhaul"]
message: "{kind} #{number} closed: report and outcomes on its issue, {link}; {waiting}"
applies:
  actions: ["message.send"]
  marker_pattern: "(retro|overhaul) #.+ closed: .+"
rules:
  required: refuse
  choice: refuse
fields:
  - name: kind
    kind: choice
    required: true
    says: "retro or overhaul: the run that closed."
    choices:
      - retro
      - overhaul
  - name: number
    kind: line
    required: true
    says: "The run's issue number, digits alone."
  - name: link
    kind: line
    required: true
    says: "The link of the report the run posted."
  - name: waiting
    kind: line
    required: true
    says: "What the run waits for, as a report: `nothing from you right now`, or the person's decisions it names, which SE brings to the person; never a question for SE to decide."
example:
  fields:
    kind: retro
    number: "30"
    link: "https://example.com/issues/30#issuecomment-1"
    waiting: "nothing from you right now"
---
