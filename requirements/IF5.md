---
id: IF5
template: se-std/item/requirement
kind: requirement
type: interface
phases: [5a]
from: [UC15, UC17]
---

Colleagues. SE shall exchange work with people who do not use SE through files and branches they can handle without SE:

a. Review: the review copy goes out and comes back as one HTML file, by any channel (F59).

b. Fill in: a template form goes out as one HTML file; the colleague fills it in offline in a browser and returns the saved file; SE checks the answers against the template (IF4.c).

c. Take: a taken package comes back as a branch of the project's repository (F57.d).

As defined in chapter 6.1.

## Verification

a, b. Demonstration with a browser only, offline

c. Test: a package branch from a colleague enters the queue

## Why

A team works with SE even where only one person runs it

## Adds

The files and branches exchanged with colleagues

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `7903d5091` (21 December) splits sentences in the text (b). Only punctuation, the order and small words differ.
- `280ab2b08` (22 December), From: UC17, UC15. The commit says of itself that the person did not bless it.
