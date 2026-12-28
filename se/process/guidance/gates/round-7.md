---
name: round 7
description: Round 7 of a gate review.
kind: rule
tags: [review]
---

7 Rate every finding
Each finding from 1 to 6 gets its impact and difficulty, and a proposed fix with its place. A finding about a later chapter is a note for that chapter's review; it does not count in this verdict. The gate changes nothing: it only writes its report.

Each point is rated: impact and difficulty; blocking is impact H, or M with difficulty H. A blocking point is a listed fix. An open point is carried, with where, and does not stop the pass. Agents always find something, so most findings are open points.

How SE takes it: below the heading "Listed fixes" a line `Fix: ...` for each, with its place. Below the heading "Open points" the table `| ID | Point | Impact | Difficulty | Fix | Where |`, with the IDs OP1, OP2 and so on. Where is an issue (`#12`), a later chapter (`chapter 6`), `backlog`, or another place. A finding about a later chapter is a row with that chapter and its true rating: a note for that chapter's review. Write `none` where there is nothing.
