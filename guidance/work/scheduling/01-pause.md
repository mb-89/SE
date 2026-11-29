---
name: scheduling-pause
description: 'scheduling: Pause.'
---

## Pause

The owner's pause switch stops the fleet: while an issue labelled `pause` is open in the
repository, nothing is started, landed or routed. Only the owner opens or closes it, from the
GitHub app as well; no role sets, closes or works it.

- `work_tickets.py paused` reads it: exit code 1 naming the issue while one is open, 0 while none
  is. [Without gh](../without-gh/01-without-gh.md) it prints the same search as a plan for the host's GitHub tools
  (exit code 2).
- `queue`, `start`, `integrate` and `route` refuse while paused, naming the issue and how to
  resume; read-only commands still run.
  - `integrate`'s landing plan runs the same search as its first step, so a pause set while the
    suite runs lands nothing; a pause is no failure and escalates nothing.
- SE's and the integrator's turns start with `paused`. On exit code 1 (or an issue the plan
  lists) the turn starts, lands, routes and dispatches nothing and ends, so a session a scheduled
  task fires does no work either.
- On a pause SE lists the live sessions and interrupts the working ones, as its agent's
  [Pause](../../se/03-pause.md) says.
- Resuming is closing the pause issue; nothing else is reset.
