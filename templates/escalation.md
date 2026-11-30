---
# The message an integrator at the top level sends SE once `work_tickets.py escalate` has
# labelled the work issue and commented its question (guidance/work/integrator/04-escalate-and-improve.md "Escalate and
# improve"): the question, the options and the recommendation, and who decides, so no message
# asks another agent for a decision that belongs to the person. Its schema is generated into
# scripts/interfaces/, which work_tickets.py escalate writes it through. components/template's
# package doc owns this note's format.
name: escalation
version: 2.0.0
kind: interface
reader: fleet
says: "An escalation to SE: the escalated issue and its question, the options, the recommendation, and who decides: the person, whom SE brings it to, or SE."
tags: ["message", "escalation"]
message: "escalated #{issue}: {question}\n{options}\nRecommended: {recommendation}\n{decides}"
applies:
  actions: ["message.send"]
  marker_pattern: "escalated #.+: .+"
rules:
  required: refuse
fields:
  - name: issue
    kind: line
    required: true
    says: "The number of the escalated issue, digits alone."
  - name: question
    kind: line
    required: true
    says: "The question, in one line: the first line of the escalation's comment."
  - name: options
    kind: rows
    required: true
    row: "- {option}"
    says: "One row per option the person picks from, each in one line, the recommended one among them."
  - name: recommendation
    kind: line
    required: true
    says: "The option the integrator recommends and why, in one line."
  - name: decides
    kind: case
    required: true
    cases:
      person: "The person decides; SE brings it to them."
      se: "SE decides: the choice is SE's own."
    says: "person where the choice belongs to the person (a rule, a design, a step only the person approves), se where SE makes it itself, such as re-scoping an issue a review declined."
example:
  fields:
    issue: "12"
    question: "Land the change that removes the old export, or keep both?"
    options:
      - option: "(a) land it: the old export goes"
      - option: "(b) keep both: the old export stays a release longer"
    recommendation: "(a): nothing reads the old export any more"
    decides: person
---
