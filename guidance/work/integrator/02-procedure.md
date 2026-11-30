---
name: integrator-procedure-2
description: 'integrator: Procedure.'
---

5. **Close** through `integrate`: it closes the work pull request with a line naming the landing
   one, and the work issue with a comment that links both pull requests and the `check` run and
   names the release kind the landing recorded; then hand the field report's "Tickets for other repositories" to SE.
   - A work issue whose review passed it with open points (`review.py file`) stays open:
     `integrate` leaves it open and names the open points. Start a worker on that same issue for
     them; its next landing closes it.
   - A pull request whose review declined it does not land: the review escalated its work issue
     to SE; send SE the line `review.py file` printed, one rank up, as the work model's
     [escalation ladder](../03-escalation-ladder.md) says.
   - A work issue whose acceptance can only be seen after the merge (a CI run on the integration
     branch, a release, a deployment) stays open: its pull request names it with `Refs`, not a
     closing keyword (`work_tickets.py pr-body`), and the closing comment names what it waits for.
     Close it yourself once that is seen.
   - A work issue landed in a planned split stays open until its last piece: where the field
     report says `**Result:** partial` and its "Not delivered" names the pieces left, each a bullet
     led by `**Piece <n>, …**`, `integrate` leaves it open and comments those pieces, and
     `pr-body` names it with `Refs`. The complete piece closes it.
   - Any other partial delivery is a failure, and its landing is the handling of that failure: no
     issue closes half done, and none stays open for a remainder.

     `integrate` lands it only where
     each piece its "Not delivered" left names its home: a new work issue for a feature, a comment
     on a named next issue for a fix, or `se-person` with the issue it flags for what needs the
     person. Its pull request names the work issue with `Refs`, so `integrate` comments the pieces
     and leaves it open; close it yourself once no piece's home is the issue itself.

     A piece without a home is refused before the merge and escalated to SE, which gives it its
     home in the description; integrate again then. The next retro counts each partial landing as
     a failure.
6. **Clean up** through `integrate`; it removes only an eligible worker worktree and reports a
   retained worktree explicitly. Your own notes, field report and end are `se note`, `se report`
   (on the last issue you closed) and `se cleanup`
   ([Notes, reports and cleanup](../05-friction-and-observation.md#notes-reports-and-cleanup)).

   Follow the work model's
   [immediate cleanup rule](../sessions/02-visible-sessions.md), including archiving
   the accepted worker's session right after the landing and removing its local and remote branch
   ([Done work leaves nothing behind](../05-friction-and-observation.md#done-work-leaves-nothing-behind)).

   Where the host refuses deleting an already automatically deleted head branch, read back its
   absence rather than retry; the `branch-cleanup` workflow deletes it when its pull request closes.
7. **Start what is unblocked**, after each landing, before the next delivered pull request.

   A landing starts nothing on its own: `integrate`'s close-out claims no issue, anywhere, and
   prints `Started: none here; start what is unblocked with the host's session tool`, then the
   startable issues it lists for you within capacity, those that wait, and those your scope left
   out.

   A claim with no worker session is work nobody does, so you start each issue it lists
   yourself, with `start` (in the cloud `claim`, then `start`) and its worker session at once.

   Where your prompt holds `Scope:` rows, the person gave you those issues alone: pass them to
   every `integrate` and `start` as `--scope <n>[,<n>...]`. `integrate` then lists only the
   startable issues in it and names the ones it left out, and `start` refuses any other; report
   the ones left out to SE, and start none of them.

   Use `work_tickets.py ready` and `capacity` as helpers. Every work issue `ready` lists (labelled
   `ready`, not waiting on a person, blockers closed, no branch yet or only an unused claim, on no
   part a running worker touches) gets a fresh worktree from the newest
   integration branch (`work_tickets.py start`, see
   [Worktrees](../worktrees/01-worktrees.md)).

   An issue on the part of a running worker is not started: `start` names the running issue, and
   you send the new issue to that worker as a message
   ([Session messages](../sessions/01-session-messages.md)), or start it
   with `--separate "<reason>"` where it stands alone
   ([Issues](../02-issues.md), "Same part, one issue").

   `ready` also names each claimed issue live or stale by its beat; put the stale ones it names
   into your report to SE, and release none
   ([docs/settings.md "Workers"](../../../docs/settings.md#workers)).

   Start no more workers than the worker limit leaves room for
   ([docs/settings.md "Workers"](../../../docs/settings.md#workers)): `capacity`, or in the cloud without gh the
   queue's plan. The rest wait, and the next landing starts them as a worker finishes.

   Start none while more delivered pull requests wait than `[workers] queue_limit`, default 10
   ([docs/settings.md "Workers"](../../../docs/settings.md#workers)): `queue` prints the count
   against the limit, and `start` and `claim` refuse beyond it. Land first; the startable wait.

   Then write what you did into the issue you landed, as one comment: each issue you started with
   its worker session, or `Started: none startable`.

   A landing that frees work so starts it at once; the dispatcher
   ([docs/fleet.md "Dispatcher"](../../../docs/fleet.md#dispatcher)) only restarts a fleet where no integrator
   runs.

   It also gets a worker session whose `workspace` is that worktree folder, only within
   capacity. Its `effort` is your own or lower, never higher
   ([effort ceiling](../sessions/02-visible-sessions.md)).

   You start it yourself, so it is your child, titled
   `work_tickets.py session-title worker <project> <branch> --number <issue>` (the `title=` of `start`'s
   `Launch worker:` line) and tagged `SE`, no other tag
   ([Visible sessions](../sessions/02-visible-sessions.md)).

   Its prompt is the template `templates/worker-prompt.md` filled, `place` `worktree` and
   `checkout` the worktree's path, as `work_tickets.py message write worker-prompt --fields-json
   '<fields>'` prints it; it refuses a prompt without its repository or its integrator session,
   naming the field. Without `gh`, `place` is `branch` and `checkout` the branch, as
   [Without gh](../without-gh/01-without-gh.md) says.

   Where you start the worker with `create_session` rather than `start` (the cloud flow), claim
   the issue first with `work_tickets.py claim <issue>`, adding `--branch <name>` where the
   session works on another branch than the issue's title
   ([the claim](../worktrees/01-worktrees.md)); where it refuses, start nothing for
   that issue.

   Group related issues on one branch at this start: a live worker is never moved onto a new
   branch.

   Then run `work_tickets.py start <issue>` in the same checkout: it takes that claim, its
   branch, as its own, creates or reuses the worktree on the claimed branch (in a cloud session
   none: the worker's container has its own) and changes the labels. The worker's session starts
   on the branch the claim pushed.

   Remove `in-progress` when you close the issue, as the work model's
   [scheduling](../scheduling/02-freshness-dependencies-and-scheduling.md) says.

   Do not judge a worker by its session status right after starting it: a new session reads as
   idle or "review ready" before its first turn. A worker counts as stuck only when its events
   show it waiting on a prompt; then delete it and start it again in its worktree.
