---
name: small review of a change
description: How a fresh reviewer reviews only what changed since the last review.
kind: rule
tags: [review]
---

This is only for a later review. Your task then begins with "Review the change of". For the first review of a chapter leave this out, and do rounds 1 to 8.

1. Read the old text and the new text of each thing that changed. Read nothing else of the chapter.
2. Ask what the change breaks in the rest of the chapter. Write one finding per line, with its place and a repair.
3. Write "no finding" when the change is sound.
4. When the change overturns a decision of the gate, write "failed" and ask for the review of the whole chapter.
5. A small repair goes on a line `Fix: ...` with the item or the place that it changes, such as F1 or `ch3/reqs/r.md:3`. What no fix names is
   no fix, and the person is asked again.
