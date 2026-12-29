---
id: IF2
template: se-std/item/requirement
kind: requirement
type: interface
phases: ["4", "6", "8"]
from: [UC1, UC8, DEP2]
---

Package managers. SE shall need on the machine only the system package manager on Linux:

a. Install: the RUNME script installs every other dependency through a tool installed from there.

b. Upgrade: only after the person confirms the list (F1.c).

c. Remove: SE removes what it installed (F17).

As defined in chapter 6.1.

## Verification

Demonstration on a clean Linux machine that has only apt

## Why

The bare host: nothing to install by hand

## Adds

Only the system package manager is needed

## Decided since 21 December

29 December, said in a chat; Git shows only this note: nothing requires SE to run on Windows. The words before:

- the text: "SE shall need on the machine only winget on Windows or the system package manager on Linux"
- the verification: "Demonstration on a clean Linux machine that has only apt; on Windows (only winget) through F1.d"
- the Adds: "Only winget or the system package manager is needed"

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `280ab2b08` (22 December), From: UC1, UC8, DEP2, Efficiency; c: UC8. The commit says of itself that the person did not bless it.
