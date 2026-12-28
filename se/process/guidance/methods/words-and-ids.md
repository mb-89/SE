---
name: words and ids
description: "Words and IDs (the prose scan checks both)"
kind: rule
tags: [words-and-ids]
---

**Words and IDs** (the prose scan checks both)
- Words we do not use, because they say too little: "land" and "landing" (say "merge into `main`", or "release"); "graft" (say "combination"). A word goes on this list when a reader has to ask what it means.
- IDs are unique, never renamed and never reused; gaps are fine. An entry's state says what became of it (open, accepted, closed, merged into, superseded by). An entry that is no longer relevant can be deleted; its ID stays used (backlog: "Link model").
- Views such as the heat map and the open list are derived by a tool, never kept by hand (`tools/raid.py` for the RAID register).
