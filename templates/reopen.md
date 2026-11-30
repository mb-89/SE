---
# The comment SE writes on a work issue it reopens for one follow-up: the follow-up and when
# it closes.
# `work_tickets.py refresh` reads it as fields, so a worker and an integrator rereading the issue
# before their next step see what changed (the catch-up skill's hard rules). Its schema is
# generated into scripts/interfaces/. components/template's package doc owns this note's format.
name: reopen
version: 1.0.0
kind: interface
reader: fleet
says: "A reopened work issue: the one follow-up it is reopened for, and when it closes."
tags: ["comment", "scope", "reopen"]
message: "Reopened (SE, {date}) for one follow-up: {follow_up}\nCloses when: {closes}"
applies:
  actions: ["message.send"]
  marker_pattern: "Reopened \\(SE, .+\\) for one follow-up: .+"
rules:
  required: refuse
fields:
  - name: date
    kind: line
    required: true
    says: "The day SE made the change, such as `29 Nov`."
  - name: follow_up
    kind: line
    required: true
    says: "The one follow-up the issue is reopened for, in one line."
  - name: closes
    kind: line
    required: true
    says: "When it closes: the checkable state that ends the follow-up."
example:
  fields:
    date: 24 Nov
    follow_up: "the docs page names the new command"
    closes: "docs/work-commands.md lists `message` and its build passes"
---
