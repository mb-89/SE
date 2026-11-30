---
# A session's field report where no pull request carries it: an integrator's, SE's, a retro's or a
# reviewer's, which `se report` posts on the last issue the session closed (an SE, retro or
# reviewer session that closed none: the last it filed or commented on), after the public check
# passed on its text. A worker's field report is its pull request's description. The retro reads
# these as it reads field reports (guidance/work/05-friction-and-observation.md "Notes, reports and cleanup").
# Its schema is generated into scripts/interfaces/. scripts/templates.py's docstring owns this
# note's format.
name: session-report
version: 1.0.0
kind: interface
reader: fleet
says: "A session's field report on an issue: its kind, its session, its date and what it brings to the retro, one row each."
tags: ["message", "report"]
message: "Field report of the {kind} session {session}, {date}:\n{notes}"
applies:
  actions: ["message.send"]
  marker_pattern: "Field report of the .+ session .+, [0-9]{4}-[0-9]{2}-[0-9]{2}:"
rules:
  required: refuse
fields:
  - name: kind
    kind: line
    required: true
    says: "The session's kind: integrator, se, retro or reviewer."
  - name: session
    kind: line
    required: true
    says: "The session's id, as its host names it."
  - name: date
    kind: line
    required: true
    says: "The day the report was written, YYYY-MM-DD."
  - name: notes
    kind: rows
    row: "- {note}"
    says: "One row per note the session wrote with `se note`, oldest first: what it brings to the retro."
example:
  fields:
    kind: integrator
    session: session_0123
    date: "2026-11-29"
    notes:
      - note: "A landing waited ten minutes on a check that had already passed."
---
