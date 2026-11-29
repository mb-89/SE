---
name: decision-your-own-decisions
description: 'decision: Your own decisions.'
---

## Your own decisions

An agent decides its own questions with the same note, without the bless request. Where it prefers an
option the matrix does not pick, it sets `chosen` and states, in that option's `losses` or the
"What if" answer, the world that choice needs: the weights under which it would win.

If that world is nonsense, the preference is wrong: it takes the matrix's winner, or, where it may
not decide, sends the note up the [escalation ladder](../work/03-escalation-ladder.md). A
matrix that matches a decision only with weird or useless weights says the decision is not the
right one.
