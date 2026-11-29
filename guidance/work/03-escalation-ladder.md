---
name: work-escalation-ladder
description: 'The work model: Escalation ladder.'
---

## Escalation ladder

Issues carry work between boxes. A decision a box may not take climbs a ladder: worker, then
integrator (integrators may nest, each escalating to the one that started it), then SE,
then person. Every level decides, and writes what it sends up, as the
[decision skill](../decision/00-decision.md) says.

- **One rank at a time**: what does not work goes up one rank, never two. A worker that cannot
  proceed goes to its integrator; an integrator that cannot resolve it, or a review that declines
  a pull request ([Work commands](../../docs/work-commands.md#work-commands), `review.py file`),
  goes to SE; SE goes to the person. A rank is skipped only where the rank below cannot act at
  all, as for [steps only the person approves](03-escalation-ladder.md#steps-only-the-person-approves).

- **One level per loop**: a loop climbs one level each time it would repeat. A point that has gone
  around once at one level (a merge refused and sent back, the same open point raised again) goes
  to the next level up instead of around again.
- **How each level sends it up**: a worker in its field report's "Not delivered"; an integrator
  with `work_tickets.py escalate` (label `escalated`, the decision note linked in the comment)
  and, at the top level, one message to SE. The answer comes back as an issue comment
  or a new request, never as a reply anyone waits for.
- **A need from another module**: a worker that needs behaviour another module does not
  provide yet stops at its box and reports it; the integrator passes it to SE, which owns the
  designs ([Expectations between modules](scheduling/03-expectations-between-modules.md)).
- **Marked for the person**: a level that is sure a person must decide (a one-way decision, a
  removed capability) may mark it "for the person"; it still goes up one rank, and the levels
  above pass it on without deciding it. That is allowed, not preferred.
- **The person gets decisions as a deck, not as issues**: SE brings the person the open
  decision notes together as one deck. Not everything that reaches the person is an escalated
  issue: a decision from SE's own discussion with the person joins the deck directly.
  Until the deck command exists, SE shows the notes one after the other.

### Steps only the person approves

The person talks only to SE ([dec-012](../rules/dec/dec-012.md)). A host
counts a person's approval only in the session it was given, so a step that needs one is run in
SE's session, never in a worker's or an integrator's: those roles prepare it and escalate it, and
no procedure but SE's sends the person to a session.

- **One-way ref changes** (force-updating or deleting a branch, moving or deleting a tag) go
  through the repository's `ref-maintenance` workflow, as triples `<old-sha> <new-sha> <ref>`.
  Accepted work-branch cleanup follows [Visible sessions](sessions/02-visible-sessions.md) instead; it needs
  no new approval.
  1. The integrator pushes the commits the new refs point to, writes the triples to a file and
     runs `work_tickets.py refs request <issue> --triples-file <file>`: it posts the triples on
     the issue, runs the workflow's dry run, posts its output and labels the issue `escalated`.
     It prints the one line the integrator sends SE as its escalation message.
  2. SE presents that line to the person. On the person's yes, SE runs `work_tickets.py refs
     apply <issue>`, which runs the workflow for real with the posted triples, reads the refs back
     from origin and posts the result; SE sends the integrator the line it prints.
  3. The integrator verifies the refs (`git ls-remote origin`) and closes out.

  Without a signed-in `gh` both commands hand their GitHub steps to the session as a plan and
  read the refs back with `--read-back` ([Without gh](without-gh/01-without-gh.md)).
- **Every other step only the person may approve** (a setting, an environment, a permission, a
  push to a protected branch; never a release, which [follows the work](01-roles-and-flow.md)) is
  escalated the same way: the escalation names the step and its exact command or setting. SE runs
  it on the person's yes, or names the one setting the person changes.
