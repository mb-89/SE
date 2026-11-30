---
name: worktrees-every-piece-is-the-worker-s
description: 'worktrees: Every piece is the worker''s.'
---

## Every piece is the worker's

A worker may split its work into pieces as it likes, and delivers every piece itself: its own
split never leaves a piece for another box.

The person, 29 Nov: "A worker itself can organize its work however it wants. If it wants to split
work into 7 pieces, it can do that. But it still has to do all of them itself. It does not split
work into 7 pieces and then only do one of them. That's illegal."

- A piece is left only where something outside the worker's issues blocks it: another open
  issue's work, a user decision, or missing access. Size, convenience, a planned order and tests
  of the package's own code (failure paths through the doors' fakes included) never block one.
- The worker names such a piece under "Not delivered" with its outside blocker. SE files the
  issue that holds the piece's work, natively linked as blocked by that blocker, and names it in
  that piece of the description ([Unblock others first](../scheduling/05-unblock-others-first.md)).
- That issue is the piece's one home: open, other than the work issue and the issues its pull
  request closes, and natively blocked by an open issue outside them. An issue the work issue
  blocks, its parent, an issue its body names, a closed issue, a comment and a label are no home.
- The description says `Fixes` all the same (`work_tickets.py pr-body`), so the landing closes
  the work issue; `integrate` refuses, before the merge, a partial delivery whose piece left has
  no home, and the next retro counts each partial landing as a failure.
