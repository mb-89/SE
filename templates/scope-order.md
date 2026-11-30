---
# The message SE sends an integrator to change what it runs (src/agents/se.md, Sessions): the
# issues added or removed, the order they land in and which issue owns which files. It relays the
# person's instruction in their own words with its date, and says how the person still reviews
# the change. The integrator reads its fields with `work_tickets.py message read scope-order`. Its
# schema is generated into scripts/interfaces/. components/template's package doc owns this
# note's format.
name: scope-order
version: 1.0.0
kind: interface
reader: fleet
says: "SE's scope order to an integrator: the order, the issues added and removed, the file ownership, the person's words with their date, and how the person still reviews the change."
tags: ["message", "scope", "order"]
message: "scope order: {order}\n{added}\n{removed}\n{owns}\nThe person, {said}: \"{quote}\"\nReview: {review}"
applies:
  actions: ["message.send"]
  marker_pattern: "scope order: .+"
rules:
  required: refuse
fields:
  - name: order
    kind: line
    required: true
    says: "The order the integrator lands the issues in, `#<n>` each, first to last."
  - name: added
    kind: rows
    row: "Added: #{issue}"
    says: "One row per issue the order adds to what the integrator runs, digits alone."
  - name: removed
    kind: rows
    row: "Removed: #{issue}"
    says: "One row per issue the order takes out of what the integrator runs, digits alone."
  - name: owns
    kind: rows
    row: "Owns: {path} by #{issue}"
    says: "One row per file or folder and the one issue whose worker may change it, so two workers never write one file."
  - name: said
    kind: line
    required: true
    says: "When the person said it, such as `29 Nov`."
  - name: quote
    kind: line
    required: true
    says: "The person's instruction this order relays, word for word, in one line."
  - name: review
    kind: line
    required: true
    says: "How the person still reviews the change: the field report that names it, the retro that collects it, or the decision deck that brings it to them."
example:
  fields:
    order: "#12, #13"
    added:
      - issue: "13"
    removed: []
    owns:
      - path: scripts/work_tickets.py
        issue: "12"
    said: 29 Nov
    quote: "Land the template sweep before the release."
    review: "each landing's field report, collected by the next retro"
---
