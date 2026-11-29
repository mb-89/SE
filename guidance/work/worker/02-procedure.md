---
name: worker-procedure
description: 'worker: Procedure.'
---

## Procedure

`work_tickets.py` below runs with `--worktree <worktree>`.

1. **Setup and sync**: in a fresh clone, first run the project's setup command that installs its
   hooks (the project's `AGENTS.md` names it), so its
   [public check](../provides/01-what-the-project-provides.md) runs on every commit
   and push.

   Run `work_tickets.py sync` before intake and before every ticket; it sets the
   [commit identity](../provides/01-what-the-project-provides.md) in the checkout and
   fetches and merges the newest [integration branch](../delivery/01-integration-branch.md)
   without rebasing a pushed branch.

   Before the first commit, check the worktree's identity with
   `work_tickets.py identity --worktree <worktree>`: without `--worktree` it sets that of the
   checkout the session started in, not the worktree's.
2. **Intake**: `work_tickets.py intake --issue <n>` writes one ticket per numbered requirement plus a
   `delivery` ticket into `.se/work/todo/` and lists the issue's comments. Read every comment: a
   comment from SE changes the requirements; edit or add tickets to match.

   Without gh, `intake --issue-body <file> --comments-file <file>` does the same from files
   ([Without gh](../without-gh/01-without-gh.md)).

   For an explicitly authorized fix with no work issue, skip intake. Before delivery, write its
   field report with `field-report --draft <file> --authorized-fix`; the report must state exactly
   `Work issue: none, authorized fix`, be complete, and have `None` under Not delivered.

   Delivery refuses without that report. The same guard, public
   check, suite and review rules apply.

   A ticket created by hand (`work_tickets.py create`) gets its acceptance items with
   `--acceptance <text>`, one per item, so `move --to done` needs no hand edit.
3. **Before each ticket**: check whether the issue changed, its `updated_at` and comment count
   against the values you last read
   ([Check before rereading](../02-issues.md)); reread it only when one
   changed.

   Then `work_tickets.py refresh` reads the
   issue's body (with its "Changes after filing") and its comments and reports what changed; apply
   the changes to the tickets (`intake` again adds tickets for added requirements), run
   `work_tickets.py sync`, then move the ticket to `held`, or from `todo` straight to `done` once
   its acceptance and evidence are in.

   After reading and addressing refreshed comments, explicitly record
   `work_tickets.py comments-read --count <current count> --newest <current newest id> --worktree <worktree>`.
   Keep the unread-comment gate: acknowledging comments never replaces addressing them.
4. **Work the ticket**:
   - Build first: where the acceptance names a real build (a module at a new pin, an output a
     project command regenerates), build it at that pin before writing code, so a failure that is
     not yours shows before your change.
   - Then regression test first, then the change, then the focused tests and the affected real
     command, and what the issue's acceptance names. No backwards compatibility, no bookkeeping
     files.
   - The focused tests are those of what changed plus every one the project's `AGENTS.md` names
     for the kind of file changed (in se, the docs build for published Markdown), so a rule a
     check enforces fails in the focused step, not first in the complete suite.
   - Right: treat a red integration branch as the most urgent work and deliver only after every
     check reports zero failures, zero errors and zero warnings. Wrong: "fails at base too, so the
     branch is fine"—a failure at base still blocks delivery; use
     [`flake-at-base`](../../pull-request/field-report/flake-at-base.md) to diagnose it,
     never to excuse it.
   - Tests follow the work model's [test rules](../05-tests.md). A worker
     never runs the suite to time it: the integrator's landing measures it against its budget.
   - A new test that builds a path follows the guidance note
     [`test-paths-on-windows`](../../pull-request/field-report/test-paths-on-windows.md).
   - Before delivery, run the suite once with an empty home and no system git config
     (`HOME=$(mktemp -d) GIT_CONFIG_NOSYSTEM=1`), as CI's runner has neither: a test that commits
     or merges without setting its own identity passes locally and fails there.
   - The complete suite: run the complete suite only where the acceptance names it, otherwise the
     integrator does (where a pin moves, see
     [suite at a moved pin](../delivery/03-suite-at-a-moved-pin.md)).
   - Where the container allows it, run the affected real command once against the real outside
     service, not only against its fake: only the real call shows what the service refuses.
   - Record evidence in the ticket and check its acceptance items only with evidence, both
     through the move: `move --to done --checked <n> --evidence <line>`, each repeatable.
   - Never edit a ticket by hand: the queue's guard warns about it and will refuse it. Then
     commit as the work model's
     [commit identity](../provides/01-what-the-project-provides.md), with the
     environment's [`commit_trailer`](../provides/01-what-the-project-provides.md) if
     it sets one. Commits carry no attribution trailers
     ([pub-003](../../rules/pub/pub-003.md)).
   - Commit each requirement as soon as it is done, while working; never reconstruct commits at
     the end. One commit per requirement, with two exceptions: requirements that change one
     function together share one commit, and where one requirement's behaviour cannot be separated
     from another's code, its test may be a test-only commit. The field report names each such
     grouping.
5. **Deliver**:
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
       the work model's [Tests](../05-tests.md) says (`Moved: <folder> to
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
