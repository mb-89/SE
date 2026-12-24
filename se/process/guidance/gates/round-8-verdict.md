---
name: round 8 verdict
description: Round 8 of a gate review. Say in one line whether the gate can go to the person.
kind: rule
tags: [review]
---

The person decides. Say what you found in a line `Verdict: <word>, by <your role>`, with one of these words:

- `passed`: the gate goes to the person.
- `passed with fixes`: small repairs come before the person sees the gate. Write a line `Fix: ...` for each, with its place.
- `failed`: the work very likely misses its goals, or it is too incomplete to judge. Name the repairs that block.

After the last two the chapter is repaired and handed over again. Then a reviewer with a fresh context reviews the whole chapter.
