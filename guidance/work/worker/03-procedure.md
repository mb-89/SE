---
name: worker-procedure-2
description: 'worker: Procedure.'
---

6. **Deliver**:
   - Complete the field report in `.se/work/field-report.md`. This command writes it from the
     template, between the markers the integration reads; without gh, add `--issue-body <file>`:

     ```sh
     work_tickets.py field-report --draft .se/work/field-report.md --worktree <worktree>
     ```

     For an authorized fix without a work issue, add `--authorized-fix`; do not pass an issue body.
   - Where the issue asks for "not slower", run `work_tickets.py suite --compare <integration
     branch>` and quote its verdict line in the evidence table.
   - Where the acceptance names the public check, run it on the branch's commits with
     `public_check.py --repo <worktree> --range origin/<integration branch>..HEAD`: the base is
     the integration branch as `sync` fetched it, since a cloud clone's local integration branch
     may be stale.
   - Before delivering, walk every numbered requirement and every acceptance line of the work issue.
     For each, add one evidence-table row with one quoted evidence line: command and output, file
     and line, or measurement. A requirement the worker narrowed or did not meet is listed under
     "Not delivered", never as a "decision". A worker may decide only what the issue leaves open.
   - Check it with `work_tickets.py field-report --check .se/work/field-report.md` (add
     `--issue-body <file>` without intake's snapshot; it also refuses comments and a body edit that
     arrived on the work issue after step 3 last recorded them as read, naming the remedy) and fix
     it until it passes.
     - The check and `deliver` read the work issue again and check the report against its body
       as it is now, not as intake saved it, naming each requirement added since intake.
     - In the worktree the check, and `deliver` before it pushes, also runs `integrate`'s guard
       against the branch: it refuses, as the landing would, a report whose "Removed behaviour,
       deleted or weakened tests, and authored prose" does not name each test and authored
       sentence the branch deletes or rewrites, and nothing is pushed or posted.
     - A sentence that stands with the same words in another file the branch tracks, its link
       targets aside, is no deletion: a section moved to another page needs no naming.
     - Quote each replaced authored sentence contiguously as `<path>: <sentence>` under
       "Removed behaviour, deleted or weakened tests, and authored prose"; do not split its words
       across lines or replace them with a paraphrase.
     - A folder the branch moves with its tests to another repository is named there once, as
       the work model's [Tests](../06-tests.md) says (`Moved: <folder> to
       <repository> at <commit>`), never test by test.
   - **Platform code**: a branch that changes code Windows or macOS runs differently is
     delivered as the guidance note
     [`platform-code-legs`](../../pull-request/field-report/platform-code-legs.md) says,
     after its own `kern-platforms` legs pass.
   - Then run `work_tickets.py deliver`; it merges current main first, checks the report and runs
     the guard again against the merge, pushes, creates or updates the pull request with the field
     report as its description (as `work_tickets.py pr-body` prints it), files no issue, and prints
     the integrator notification.
     - A commit after delivery changes the Branch tip: check and deliver again, which updates the
       description in place.
     - Delivering on current main ([Integration branch](../delivery/01-integration-branch.md))
       spares the landing a round: a merge it reports bringing commits gets the focused tests again;
       a conflict stops it, naming the files, to resolve after `work_tickets.py sync`.
7. **Finish the work.** Unsure is no reason to stop: take the good solution and name it under
   Decisions. Never claim unfinished work complete; a ticket only what is outside your box keeps
   from done is handled as the work model's
   [Local tickets and notes](../worktrees/02-local-tickets-and-notes.md) says.

   **Never end your turn without delivering.** Your turn ends only after step 8; an idle session
   with no field report is a failure.

   The plugin's Stop hook holds you to it ([docs/fleet.md "Stop hook"](../../../docs/fleet.md#stop-hook)): it
   refuses your turn's end until an open pull request carries a field report that passes the check
   at the branch tip, and its refusal names what is missing.
8. **Notify the integrator**, as the last delivery step and only once: a worker whose prompt names
   an integrator session sends it the delivery notice `deliver` prints after `Notify <session>:`
   as it stands, using [Session messages](../sessions/01-session-messages.md):
   the integrator chat's status picks the mode, then verify delivery once.

   It is `field report in PR #<m> for <branch>`, the interface template
   `templates/delivery-notice.md`. No questions, no other messages. A worker whose prompt names
   none sends nothing: the integrator's `queue` lists the delivered pull request.

   What you want the retro to read goes in your field report; `se note` keeps a note until you
   write it there. Your session's end runs `se cleanup` (the SessionEnd hook), which removes what
   you left ([Notes, reports and cleanup](../05-friction-and-observation.md#notes-reports-and-cleanup)).

Every push goes through `work_tickets.py push` (`deliver` runs it): it runs the public check's push
gate and retries a transient GitHub refusal once a minute, ten attempts. Never `git push` by hand.

It publishes only the work issue's branch. Where a work issue asks for a second branch, deliver
its content as a commit on the work branch, and give the exact recipe that makes the second branch
from it in the field report (its name, its base, the commits or paths it takes, the commands), for
the integrator to run.

Never merge your pull request, close issues, publish releases or remove worktrees: the integrator
does that.
