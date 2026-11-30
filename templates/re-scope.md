---
# The comment SE writes on a work issue it re-scopes, mostly before closing it: what landed,
# what moved to which issue, and what is dropped and why.
# `work_tickets.py refresh` reads it as fields, so a worker and an integrator rereading the issue
# before their next step see what changed (the catch-up skill's hard rules). Its schema is
# generated into scripts/interfaces/. components/template's package doc owns this note's format.
name: re-scope
version: 1.0.0
kind: interface
reader: fleet
says: "A re-scope of a work issue: what landed, what moved to which issue, and what is dropped and why."
tags: ["comment", "scope", "re-scope"]
message: "Re-scope (SE, {date}): {summary}\nLanded: {landed}\n{moved}\n{dropped}"
applies:
  actions: ["message.send"]
  marker_pattern: "Re-scope \\(SE, .+\\): .+"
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
  - name: landed
    kind: line
    required: true
    none_ok: true
    says: "What landed of the issue, its pull requests `#<n>` with the requirements they met, or None."
  - name: moved
    kind: rows
    row: "Moved: {what} to #{issue}"
    says: "One row per part moved to another issue: the part and that issue's number."
  - name: dropped
    kind: rows
    row: "Dropped: {what}: {why}"
    says: "One row per part dropped: the part and why."
example:
  fields:
    date: 24 Nov
    summary: "requirement 3 moves, the rest landed"
    landed: "#40 met requirements 1 and 2"
    moved:
      - what: "requirement 3"
        issue: "41"
    dropped: []
---
