---
name: round 8 verdict
description: Round 8 of a gate review. Say in one line whether the gate can go to the person.
kind: rule
tags: [review]
---

The person decides, by the bless of the issue of the gate. Where the project has no issues they type their yes in the chat or in their own terminal. Say what you found in a line `Verdict: <word>, by <who>`, such as `by a fresh agent`, with one of these words:

- `passed`: the gate goes to the person.
- `passed with fixes`: small repairs come before the person sees the gate. Write a line `Fix: ...` for each, with its place: the item that it changes, such as F1, or its file or folder. SE tells the person of each change that no fix names.
- `failed`: the work very likely misses its goals, or it is too incomplete to judge. Name the repairs that block.

What follows a verdict stands here alone:

- After `passed with fixes`, the author applies each fix once and ends the gate preparation again. Then the author writes behind each line
  `Fix:` of the report `Done: <proof>` or `Not done: <reason>`, and ends the gate. A proof is a test, a place in the text or another thing that
  the person can look at. Nobody reviews again: the person comes next.
- After `failed`, the author repairs the chapter and makes a new gate preparation. That is a new gate, with a new reviewer.
  When a second review in a row fails, the author asks the person: repair again, or see it as it is (`se <gate> --as-it-is`).
