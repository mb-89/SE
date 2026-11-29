---
name: worktrees-local-tickets-and-notes
description: 'worktrees: Local tickets and notes.'
---

## Local tickets and notes

A worker splits its work issue into local tickets in its worktree:

```text
.se/work/{todo,held,done,notes}/
```

- `.se/` is ignored, worktree-local state and never merges. `work_tickets.py` moves the same
  ticket file between `todo/`, `held/` (in progress) and `done/`; there is no second task list.
  A ticket goes from `todo/` to `done/` in one move, with the same checks; `held/` is optional.
- `intake` names each ticket by its work issue's and requirement's number,
  `<issue>-r<n>-<words>` and `<issue>-delivery`, so the tickets of several work issues taken by
  one worker never collide.
- A work issue labelled `discovery` is a read-only research package: its acceptance is evidence
  (findings, proposed tickets or probe results), not test-command wording. Its intake creates the
  ignored `.se/work/probe/evidence.md` index. `intake --discovery` also creates that index for an
  existing standard issue.
  - A project that needs another ignored root declares it in its worker command with
    `--probe-root <relative-path>`.
  - `work_tickets.py probe --command <command> --output <path>` appends the command and its output
    to the index; where no intake ran ([Without gh](../without-gh/01-without-gh.md)), the first probe creates the
    default index. `field-report --draft` links that index in Delivered.
  - A discovery package that changes no file still delivers a branch: it commits its report as a
    doc under `docs/` on its branch (the findings and evidence a reader needs, never its notes), so the pull
    request has a commit to carry its field report. After landing, the integrator removes that
    doc in its next integration where nothing links it and no work issue names it as input.
- Test-driven: regression first, then the change, then focused checks and the affected real
  command. Check an acceptance item only with evidence; move a ticket to `done/` only when every
  item is satisfied. A ticket that cannot be finished stays in `held/` with the attempts and
  failure evidence, and the field report states it as not delivered with exact next steps.
- One command writes a ticket: `create` makes it, and `move` writes its evidence and checks its
  items on the way (`--evidence <line>`, `--checked <n>`, each repeatable).
  - A direct write to a ticket, a queue record or a generated file meets the queue's guard
    (components/queue, docs/scripts-become-components.md "The rule"): it warns after the write
    and, from the landing that raises its level, refuses it, naming the command to use.
- An acceptance item of the form "`git grep X` finds nothing" excludes the history records
  `docs/retro-*`, which quote what was true when they were written.
- A partial-delivery blocker is only work outside the worker's box: another package's file, a
  user decision, or missing access. Tests of the package's own code are never blockers, including
  failure paths exercised with the doors' fakes.
- **Workers never open issues.** A worker keeps its findings in local notes, puts them into its
  field report (future work as a ticket under "Tickets for other repositories", or under "Not
  delivered"), and messages one level up, its integrator; SE alone files issues from them.
  - Notes are scratch: never committed. A note is resolved by a local `Disposition:` line stating
    the decision. Only unresolved notes block worktree removal.
- Rebuilds use the latest integrated state through the project's build command; every integrated
  package that changes output includes a fresh build and a check of the affected output.
