---
id: CK5.1
title: Release branch in the background
group: CK5
kind: feature
serves: [F15.a]
in: [CK1.2, VC1.1]
do: "Merge dev into the release branch locally while work goes on."
out: release merge
where: [se/internal/release/merge.go]
test: "work goes on during the merge"
names: [release/start]
estimate_min: 90
---
# CK5.1 Release branch in the background

Outcome: The person starts a release with one command and goes on working at once. SE merges the committed dev branch
into the release branch on the side.

## For the person

1. `se release` (or `/se:release`) answers at once: "release started; see release/status". Your checkout, your
   branch and your uncommitted files are not touched.
2. SE merges the committed default branch into the release branch in its own Git worktree, `.se/release/`. The
   branch is `release`, or the one the project setting `release.branch` names. A chat value is ignored (Q9).
3. At the first release, the release branch starts from the default branch.
4. The result shows in `release/status`: phase "merged", or a fail "merge conflict in <files>" with the remedy.
   CK5.2 then runs the suite on that tree.
5. Main choice: a separate worktree. Rejected: old SE's checkout of the release commit in your own tree, which
   stopped all work and refused uncommitted changes.
6. The merge commits only on your machine. Nothing is pushed: the push comes at the confirmed release (DEC-U82).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | The merge runs in a Git worktree at `.se/release/` on the release branch (`AddWorktree` of the port). The worktree stays for later runs. | F15.a "while work goes on": the work tree is never checked out. | Old `toRelease`: `Checkout(tip)` in the work tree. A temporary tree with no branch. |
| R2 | The responder of `release/start` checks, answers at once, and starts the run with `Programs.Detach([]string{"release", "run"})`. The hidden subcommand `se release run` does the merge. | The answer must not wait; a goroutine dies with a one-process call (hub off). Same pattern as CK3.3. | A goroutine in the responder. |
| R3 | Only committed work goes in: the merge source is the default branch's tip. Uncommitted files are no reason to refuse. | F15.a "committed work". | Old refusal on a dirty tree. |
| R4 | A second `release/start` while the phase is "merged" or "suite running" is refused: "a release is running", remedy "wait for release/status". | One release tree; a status check, not a lock (DEC-U85). | Queue the second start. |
| R5 | A conflict aborts the merge in the worktree and writes `release/status` fails `merge conflict between main and release in <files>`, remedy "merge main into release by hand, then se release". | Q5, DEC-U81 (ID `release.conflict`). | Leave the worktree in a conflicted state. |
| R6 | `release.branch` is registered in the Checks manifest (text, default `release`). The run reads `settings/effective` and takes only the sources `project` and `default`. | Q9, F15.a; ST1.1 R2. | Old `land.Settings` map. |
| R7 | Port the merge part of old `land.toRelease` into `merge.go`. Old `se push release` calls `release.Merge` for that step until CK5.2 to CK5.4 replace its rest; then the old file goes (DEC-U52). | Reuse; one merge path. | Two merge paths. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Start | person | CLI `se release`; session `/se:release` | hub `release/start`, `args: {}`, `actor: person`, `proof: typed command` | `#Answer {text: "release started; see release/status", needs_person: false}`, or a refusal (R4) |
| Start | agent | MCP tool of the command `release` (`agent.release-start`) | `release/start` | the same |
| Run | this package | hidden CLI `se release run`, started by `Programs.Detach` | - | exit 0 or 1; result in `release/status` |
| Merge | this package | hub `vc/write` `{op: "merge", branch: <default>, into: <release>}` in the worktree; `vc/write {op: "branch"}` at the first release | `request` | `#Answer` with the merge commit, or a refusal with the conflict files |
| Status | this package, read by `pages` and the shell | hub value `release/status` | - | `#State {kind: release, values: {phase, passes, fails}}` |
| Setting | this package | `settings/effective`, key `release.branch` | - | `{value, source}` |

## Tests

Element tests in `se/internal/release/merge_test.go`, with the Git fake and the programs fake. No wall clock: the
fake merge waits on a channel.

- M-1 `TestWorkGoesOnDuringMerge` (the card): the merge is held; a commit on the work branch and a file edit in the
  work tree succeed; the work tree's branch and files are unchanged; then the merge ends with phase "merged".
- M-2 `TestFirstReleaseStartsFromDev`: no release branch: it is made from the default branch's tip.
- M-3 `TestOnlyCommittedWorkMerged`: an uncommitted file is not in the release tree; the start is not refused.
- M-4 `TestConflictFails`: the fake gives a conflict: fails name the files; the worktree is clean again.
- M-5 `TestSecondStartRefused`: phase "suite running": the second start is refused with the remedy.
- M-6 `TestChatBranchIgnored`: a session `release.branch` is ignored; the project value is used.
- M-7 `TestNothingPushed`: the run calls no `vc/write {op: push}`.
- Contract, as the instance `checks`: the four `release/start` rows (the examples "/se:release" and "se release"
  give the calls `vc/write` merge into `release` and then `programs/run`; the second belongs to CK5.2, so this
  package plays it from the fake).

## Open

- Finding for the contracts: the examples of `release/start` put the merge and the suite in one call list. CK5.1
  builds only the merge; the contract test needs CK5.2 for the full row, or a fake suite until then.
