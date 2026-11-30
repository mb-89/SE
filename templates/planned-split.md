---
# The comment SE writes on a filed work issue it splits before work starts: the pieces, each
# with its issue and branch, in the order they land.
# `work_tickets.py refresh` reads it as fields, so a worker and an integrator rereading the issue
# before their next step see what changed (the catch-up skill's hard rules). Its schema is
# generated into scripts/interfaces/. components/template's package doc owns this note's format.
name: planned-split
version: 1.0.0
kind: interface
reader: fleet
says: "A planned split of a filed work issue: the pieces, each with its issue, its branch and what it takes, in the order they land."
tags: ["comment", "scope", "planned-split"]
message: "Planned split (SE, {date}): {summary}\n{pieces}"
applies:
  actions: ["message.send"]
  marker_pattern: "Planned split \\(SE, .+\\): .+"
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
  - name: pieces
    kind: rows
    required: true
    row: "Piece {order}: #{issue} on `{branch}`: {what}"
    says: "One row per piece, in the order they land: its place, its issue number, its branch and what it takes."
example:
  fields:
    date: 24 Nov
    summary: "the engine first, then its callers"
    pieces:
      - order: "1"
        issue: "20"
        branch: template-engine
        what: "requirements 1 and 2"
      - order: "2"
        issue: "21"
        branch: template-callers
        what: "requirement 3"
---
