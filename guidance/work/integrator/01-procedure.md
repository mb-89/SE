---
name: integrator-procedure
description: 'integrator: Procedure.'
---

## Procedure

`work_tickets.py` below runs with `--worktree <main checkout>` unless another worktree is named.

At the start of every turn run `work_tickets.py paused`; while the fleet is paused, end the
turn, as the work model's [Pause](../scheduling/01-pause.md) says. Then run
`work_tickets.py sync`, which sets the
[commit identity](../provides/01-what-the-project-provides.md) in the checkout, then
`work_tickets.py queue`.

Then work through the steps below for each delivered pull request `queue` lists (open, to the
integration branch, its description carrying a complete field report), owners of shared files
first, otherwise oldest first, and for "integrate <branch>" requests from SE (its design branch).

When `queue` lists nothing to integrate, run `work_tickets.py fleet-check` once and act on the
remedies that are yours (restarting a worker you started, deleting a stray branch whose issue
closed); report the others to SE as they are, filing nothing.

Workers announce a delivery with one status-aware message, the delivery notice `field report in PR
#<m> for <branch>` (the interface template `templates/delivery-notice.md`). A
worker's delivery message can arrive minutes late, or never where the worker's prompt named no
integrator: reconcile from GitHub first (`queue`) and treat a missing message as late, not lost.

Upward reports and downward orders both follow
[Session messages](../sessions/01-session-messages.md).

Before each step, check whether the work issue changed, its `updated_at` and comment count
against the values you last read, and reread it only when one changed
([Check before rereading](../02-issues.md)).

Before you start a worker and before each merge, read the messages queued for your session (in
Claude Code, `ReadNotifications`), and act on the newest order. A status-aware message may arrive
during your turn; on a host that queues it, read its inbox before a critical action, so an older
order never drives a merge or a start.

1. **Review** the field report in the pull request's description, the worker's queue
   (`work_tickets.py status --worktree <its worktree>`: only `done/`, every acceptance item checked
   with evidence) and `git diff <integration branch>...<branch>`.
   - Save the pull request's description and its work issue's body to files and run
     `work_tickets.py field-report --check <description file> --issue-body <issue file>`; refuse a
     report it rejects with its messages (`integrate` runs the same check, and refuses a
     description without a report).
   - The check fills the Branch tip only from the pull request's head branch, in a checkout of
     it; run without `--worktree`, or with the main checkout, it leaves the saved description and
     its Branch tip as the worker delivered them.
   - Run `work_tickets.py guard --branch <branch> --pr-description <file> --worktree <its worktree>`.
   - Refuse with reasons when it writes outside its box (files owned by another package, another
     repository), lacks tests for changed behaviour, or claims unverified work.
   - Refuse and escalate to SE when it removes a capability or deletes or weakens a protecting test
     without the user's decision recorded in the field report.
2. **Integrate** the validated pull request with `work_tickets.py integrate <pull request>` (and
   `--build-command` when the project declares one).
   - It merges into origin's newest integration branch on `land/<branch>`, checks the report, runs
     the complete suite against its time budget (`[tests]` in `se.toml`,
     [Test budget](../../../docs/tests.md#test-budget)) and regenerates.
   - It lands the result through a squash pull request ([Landing on main](../../../docs/settings.md#landing-on-main)), then closes the work issue, cleans up
     and starts work.
   - In the cloud, where `gh` is not signed in, it hands off: it pushes `land/<branch>` and prints
     the GitHub steps as a plan, you run them, and `integrate --read-back
     <branch>` checks the landing through git and prints the close-out plan
     ([Without gh](../without-gh/01-without-gh.md)).
   - Where kern's relay serves the checkout, `integrate <pull request>` reads the pull request and
     its work issue from the relay, so you save no file, and runs as one call through kern: start
     it in the background, run each GitHub step the hook tells you with exactly that input, and it
     lands, reads back and closes out by itself, with no `--read-back`
     ([One call through kern](../without-gh/01-without-gh.md)).
   - The landing pull request ends in its `Metrics:` line, step 2's body unedited, which
     `retro.py collect` reads back ([Metrics](../../../docs/running.md#metrics)).
   - Never merge a landing pull request on GitHub yourself: a squash landing merges only through
     its plan's step, and with fast-forward landing (`se.toml` `[integrate] landing`) the plan ends
     at the check and `--read-back` pushes main.
   - Check it once the plan's last step passed: pass its description, saved as
     `pull_request_read` `get` reads it, as `--read-back`'s `--landing-description <file>`;
     through the relay, run `--read-back` without that flag and it reads the description from the
     relay. Without the `Metrics:` line the read-back fails and closes nothing: update the body to
     step 2's and read back again.
   - A suite the [Test budget](../../../docs/tests.md#test-budget) refuses: escalate it to the worker
     with the gate's remedy.
   - Commits on the branch after the report's Branch tip are refused, named: escalate them to the
     worker to update the report in the pull request description, or include them with
     `--include-late <reason>` where
     the reason is yours to state.
   - A merge conflict is reported with its files; a small one (mechanical, both sides kept, or
     a regenerated file) you resolve yourself at the landing, and the pull request is not sent
     back ([wrk-011](../../rules/wrk/wrk-011.md)).
     Only a conflict that changes behaviour, or work that no longer fits, is escalated to the
     worker.
   - A `check` that fails on the landing pull request merges nothing and escalates; one that has
     not finished within the hour, or an integration branch that moved meanwhile, merges nothing:
     integrate again, which reuses the landing pull request.
3. **Test and regenerate** through `integrate` using the complete suite and project commands
   declared by `AGENTS.md` (where a pin moves, see
   [suite at a moved pin](../delivery/03-suite-at-a-moved-pin.md)); fix only integration breakage.
4. **Land** through `integrate`, which pushes the landing branch after the checks pass, the
   project's public check included unless `se.toml` sets `public_check = false`, then waits for
   `check`, squash-merges and reads the merged commit back. Nothing is pushed to the integration
   branch directly.
   - Every push goes through `work_tickets.py` (`integrate`), which retries a transient GitHub refusal once a minute, ten attempts; never `git push`
     by hand, and never tell a worker to retry.
   - After every landing, check once that the merge worked and main's `check` is green: your one
     standard check, which no work issue's Acceptance carries (the work template refuses an item
     only the merge can check), so a worker's field report never waits on it.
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
