---
# An overhaul draft's judged block, the JSON under `<!-- se:overhaul-yaml -->`: the Go engine's
# overhaul:judgment_problems checks it, and `retro.py overhaul-file` reads it through this note
# (`judged`, scripts/overhaul_run.py), which keeps its overhaul-number check and question_problems.
# components/template's package doc owns this note's format.
name: overhaul-judgment
version: 1.0.0
kind: block
reader: fleet
says: "An overhaul's judged block: a verdict on every rule, what it looked at, the findings and what went well, as JSON under its marker."
tags: ["overhaul"]
checker: overhaul:judgment_problems
adapter:
  json_after: <!-- se:overhaul-yaml -->
  when: retro:is_object
  result: problems
---
