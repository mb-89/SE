---
# The message a retro sends each live integrator and SE session at its start: write a field report
# with `se report` and keep working; no cleanup runs (guidance/work/05-friction-and-observation.md "Notes,
# reports and cleanup"). `se report request` writes one per session from the host's session list.
# Its schema is generated into scripts/interfaces/. scripts/templates.py's docstring owns this
# note's format.
name: report-request
version: 1.0.0
kind: interface
reader: fleet
says: "A retro's request to a live session: write a field report now and keep working."
tags: ["message", "report", "retro"]
message: "Field report requested for the retro {retro}: run `se report`, then keep working; do not clean up."
applies:
  actions: ["message.send"]
  marker_pattern: "Field report requested for the retro .+: run `se report`, then keep working; do not clean up\\."
rules:
  required: refuse
fields:
  - name: retro
    kind: line
    required: true
    says: "The retro's issue, its URL or `#<n>`."
example:
  fields:
    retro: "https://example.com/issues/40"
---
