---
name: worker-procedure-2
description: 'worker: Procedure.'
---

6. **Finish the work.** Unsure is no reason to stop: take the good solution and name it under
   Decisions. Never claim unfinished work complete; a ticket only what is outside your box keeps
   from done is handled as the work model's
   [Local tickets and notes](../worktrees/02-local-tickets-and-notes.md) says.

   **Never end your turn without delivering.** Your turn ends only after step 7; an idle session
   with no field report is a failure.

   The plugin's Stop hook holds you to it ([docs/fleet.md "Stop hook"](../../../docs/fleet.md#stop-hook)): it
   refuses your turn's end until an open pull request carries a field report that passes the check
   at the branch tip, and its refusal names what is missing.
7. **Notify the integrator**, as the last delivery step and only once: a worker whose prompt names
   an integrator session sends it the delivery notice `deliver` prints after `Notify <session>:`
   as it stands, using [Session messages](../sessions/01-session-messages.md):
   steer, never queue, then verify delivery once.

   It is `field report in PR #<m> for <branch>`, the interface template
   `templates/delivery-notice.md`. No questions, no other messages. A worker whose prompt names
   none sends nothing: the integrator's `queue` lists the delivered pull request.

Every push goes through `work_tickets.py push` (`deliver` runs it): it runs the public check's push
gate and retries a transient GitHub refusal once a minute, ten attempts. Never `git push` by hand.

It publishes only the work issue's branch. Where a work issue asks for a second branch, deliver
its content as a commit on the work branch, and give the exact recipe that makes the second branch
from it in the field report (its name, its base, the commits or paths it takes, the commands), for
the integrator to run.

Never merge your pull request, close issues, publish releases or remove worktrees: the integrator
does that.
