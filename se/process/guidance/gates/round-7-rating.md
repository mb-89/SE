---
name: round 7 rating
description: Round 7 of a gate review. Rate each finding.
kind: rule
tags: [review]
---

Give each finding of rounds 1 to 6 its impact and its difficulty (H, M or L), and a proposed repair with its place.
Blocking is impact H, or impact M with difficulty H. Any other finding is an open point: it does not stop the pass.
Write the open points into a section "Open points", or the word none. The section has the table of the issues:

`| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |`

- Problem starts with how much the point matters: `Criticality: high.`, `medium` or `low`, for impact H, M or L.
  SE takes no high point in a review that passes, for it blocks. SE does not see the difficulty: block an impact M with difficulty H yourself.
- Needs is `decision`, `mechanism`, `access` or `design`.
- Disposition is where the point goes: an issue (`#12`), a later chapter (`chapter 6`), `backlog`, or `person`. A chapter
  passes only when no point says `person` or nothing: the author asks the person, and writes a place as their own choice. SE brings a point for a later chapter back at the gate of that chapter, and
  takes no chapter that is not later or has no gate.

Give each point of an earlier gate that the preparation leaves open a row again, with its name and a new place to go.
Give each finding that blocks a row too, also when the review fails.
Give each open question of the notes a row there, with the name of its note: SE takes a sentence elsewhere for no answer.
