---
# The comment that claims a work issue for its worker: `work_tickets.py claim` or `start` posts it
# before any worktree or label, and the oldest one after the last `Claim undone:` answer holds the
# claim (src/skills/work-model/references/worktrees.md "Worktrees"); fleet-check's lease counts from it. Its
# schema is generated into scripts/interfaces/, which claim writes it through; the readers find it
# by its prefix, `Started:`. components/template's package doc owns this note's format.
name: started-comment
version: 2.0.0
kind: interface
reader: fleet
says: "A work issue's Started comment, its claim: the branch its worker works on and the main commit it starts from."
tags: ["message", "start"]
message: "Started: worker session on branch `{branch}` at `{commit}`"
applies:
  actions: ["message.send"]
  marker_pattern: "Started: worker session on branch `.+` at `[0-9a-f]+`"
rules:
  required: refuse
fields:
  - name: branch
    kind: line
    required: true
    says: "The work branch, named like the work issue's title."
  - name: commit
    kind: line
    required: true
    says: "The commit of the integration branch the worker starts from, which tells a claim in flight (at the newest main) from an unused one (behind it)."
example:
  fields:
    branch: templates-interfaces
    commit: 0123456789abcdef0123456789abcdef01234567
---
