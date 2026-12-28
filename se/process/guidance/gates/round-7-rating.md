---
name: round 7 rating
description: Round 7 of a gate review. Rate each finding.
kind: rule
tags: [review]
---

Give each finding of rounds 1 to 6 a number such as F1, and rate it with H, M or L: its impact (what goes wrong when it stays) and its difficulty (how
hard the repair is). Propose a repair with its place. A finding blocks with impact H, or with impact M and difficulty H.

One finding that blocks makes the review `failed`. Where the findings go hangs on the verdict:

- `failed`: each repair is a row of the table with `now`, a small one too. The other points name their place.
- `passed with fixes`: each small repair is a line `Fix:` (round 8), and no row. What stays open is a row with its place.
- `passed`: what stays open is a row with its place.

Write the table into a section "Open points", or the word none:

`| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |`

- ID is `OP1`, `OP2` and so on. The number of the finding is no ID here.
- Point is one sentence or question in plain words, for the person reads it: no path, and no ID but the old name of a point.
- Problem starts with how much the point matters: `Criticality: high.`, `medium` or `low`, for impact H, M or L.
  SE takes no high point in a review that passes, for it blocks. SE does not see the difficulty: block an impact M with difficulty H yourself.
- Needs is `decision` (somebody has to choose), `mechanism` (a tool or a check is missing), `access` (somebody has to look or let you in) or `design`
  (it has to be found out, thought out or written).
- Why not you says why the reviewer cannot settle it here.
- Disposition is the place where the point goes: `now` in a review that says `failed`, an issue (`#12`), a later chapter (`chapter 6`), or `backlog`. Name
  the place that you think is right: the person sees it at the gate and can change it. SE brings a point for a later chapter back at the gate of that
  chapter. When there is no such gate it says so.

Each open question in the section Handover gets a row too, with the name of its note when it has one, such as `n-12`: SE takes a sentence elsewhere for
no answer. So does each point of an earlier gate that the preparation leaves open: a new ID, and its old name such as `gate-5 OP1` in the cell Point.
