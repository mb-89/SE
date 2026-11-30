---
# The comment SE writes on a filed work issue to change its scope: the person's words, the
# requirements added or replaced by number, and the acceptance added.
# `work_tickets.py refresh` reads it as fields, so a worker and an integrator rereading the issue
# before their next step see what changed (the catch-up skill's hard rules). Its schema is
# generated into scripts/interfaces/. components/template's package doc owns this note's format.
name: scope-change
version: 1.0.0
kind: interface
reader: fleet
says: "A scope change of a filed work issue: the person's words with their date, the requirements added or replaced by number, and the acceptance added."
tags: ["comment", "scope", "scope-change"]
message: "Scope change (SE, {date}): {summary}\nThe person, {said}: \"{quote}\"\n{added}\n{replaced}\n{acceptance}"
applies:
  actions: ["message.send"]
  marker_pattern: "Scope change \\(SE, .+\\): .+"
rules:
  required: refuse
fields:
  - name: date
    kind: line
    required: true
    says: "The day SE made the change, such as `29 Nov`."
  - name: summary
    kind: line
    required: true
    says: "What changes, in one line."
  - name: said
    kind: line
    required: true
    says: "When the person said it, such as `29 Nov`."
  - name: quote
    kind: line
    required: true
    says: "The person's words the change carries out, word for word, in one line."
  - name: added
    kind: rows
    row: "Added requirement {number}: {text}"
    says: "One row per requirement the change adds: its number, after the issue's last, and its statement."
  - name: replaced
    kind: rows
    row: "Replaced requirement {number}: {text}"
    says: "One row per requirement the change replaces: its number and its new statement."
  - name: acceptance
    kind: rows
    row: "Added acceptance: {text}"
    says: "One row per acceptance item the change adds, each one checkable line."
example:
  fields:
    date: 27 Nov
    summary: "a hook refuses a session prompt without its template"
    said: 27 Nov
    quote: "Add a hook in front of session creation."
    added:
      - number: "4"
        text: "A hook in front of session creation refuses a prompt without the template's marker."
    replaced: []
    acceptance:
      - text: "A create_session call whose prompt is no session-prompt template is refused (test)."
---
