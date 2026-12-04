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

   Before any work, take your inputs, including the output's template: the issue and its
   comments, the field-report template and the checks it must pass
   ([gen-006](../../rules/gen/gen-006.md)).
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
   - Tests follow the work model's [test rules](../06-tests.md). A worker
     never runs the suite to time it: the integrator's landing measures it against its budget.
   - A new test that builds a path follows the guidance note
     [`test-paths-on-windows`](../../pull-request/field-report/test-paths-on-windows.md).
   - Before delivery, run the suite once with an empty home and no system git config
     (`HOME=$(mktemp -d) GIT_CONFIG_NOSYSTEM=1`), as CI's runner has neither: a test that commits
     or merges without setting its own identity passes locally and fails there.
   - No routine full battery: `work_tickets.py suite` runs the impact-selected tests delivery
     needs, even where an older acceptance names the complete suite (where a pin moves, see
     [suite at a moved pin](../delivery/03-suite-at-a-moved-pin.md)).
     Draft the field report with its Component kinds before that run: the release guard beside
     the suite reads them, and a branch that changes the se binary fails it without them.
   - Before `deliver`, run `work_tickets.py suite --worktree <worktree>` on the commit you deliver,
     main merged: `deliver` never runs it and refuses at once where that tree has no passing
     verdict, naming it; with one, the push and the pull request take seconds.
   - Where the container allows it, run the affected real command once against the real outside
     service, not only against its fake: only the real call shows what the service refuses.
   - Record evidence in the ticket and check its acceptance items only with evidence, both
     through the move: `move --id <ticket> --to done --checked <n> --evidence <line>`, the last
     two repeatable.
   - Never edit a ticket by hand: the queue's guard refuses it. Then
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
5. **Learn from the run**, before delivering the last pull request
   ([wrk-013](../../rules/wrk/wrk-013.md)):
   - list everything that went wrong in the run: a review refusal, a failed gate, a wrong
     assumption, a retried command, lost time;
   - turn each one that teaches something into a learning on your branch, a rule or a guidance
     note in this repository, at most three sentences, right against wrong; one for another
     repository goes under "Tickets for other repositories";
   - the field report's Learnings lists each learning added and each small fix made.
