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

## Red

The tests were written first, against stubs that answered "not built". The failure lines:

- Git suite, case "merge into" (fake and real Git): `the first merge: "" [] not built; want release made at <id>`.
- M-1 `TestWorkGoesOnDuringMerge`: `Run ended before the merge started: not built`.
- M-2 to M-4, M-6, M-7: `not built`.
- M-5 `TestSecondStartRefused`: `the start: [] refused: no responder answers release/start.`
- `TestReleaseRunMerges` (app): `se: refused: unknown command release-run; remedy: use release`.
- After the first green build, M-5 failed again: `checks reads release/status, but no port of checks is bound to
  it`. The fix is the reader port `phase` (see "Differences").

The four contract tests in `contract_test.go` were written after the code, not before it.

## Design output

### For the person

**Done for the merge.** `se release` answers at once. SE merges the committed default branch into the release branch
in the background. Your branch, your files and your uncommitted work are not touched. Two things are left, for other
packages. CK5.2 runs the release suite on the merged tree. HUB1.4 starts the Checks element in a running SE.

1. **Changed: no worktree.** SE merges with `git merge-tree`, which needs no checkout at all. There is no
   `.se/release/` folder. I rejected the worktree: Git's port cannot put an existing release branch into one, and
   nothing in it is needed for the merge.
2. **Risk: Git 2.38 or later.** `git merge-tree --write-tree` came in Git 2.38. An older Git fails the run with
   `release.merge-failed`. CK5.2 needs files on disk for the suite; it makes its tree from the merged commit.
3. **A conflict** leaves the release branch as it was. `release/status` then says "merge conflict between main and
   release in <files>: merge main into release by hand, then se release".
4. **A second `se release`** while the phase is "merged" or "suite running" is refused: "a release is running".
   Until CK5.2 moves the phase on, the phase stays "merged" until the hub restarts.
5. **The quiet time of CK3.3 does not apply here.** Your `se release` is the trigger, not a change of files. The
   merge reads only committed work, so edits during the run cannot disturb it.
6. Nothing is pushed. The merge commit is only on your machine (DEC-U82).

### What was built

- `se/internal/io/io.go`, `se/internal/io/git/worktree.go`: a new port call `MergeInto(branch, into, message,
  trailers)`. It merges with no checkout: `git merge-tree`, `commit-tree`, and `update-ref` with the old id. It
  refuses an `into` that is checked out in any working tree. A missing `into` starts at the tip of `branch`. The
  fake does the same merge on its trees. One new case of the Git contract suite runs against the fake, and against
  real Git with `SE_REAL=1`.
- `se/internal/release/merge.go`: `Starter` answers `release/start` as the instance `checks`. It checks the ask and
  the phase, calls `Programs.Detach(["release-run"])` and answers "release started; see release/status". `Run`
  reads `release.branch` (project or default only, Q9), merges, and writes `release/status`.
  Every refusal has an ID (DEC-U81): `release.bad-ask`, `release.running`, `release.no-start`,
  `release.conflict`, `release.merge-failed`, `release.no-default-branch`, `release.bad-status`,
  `release.newer-status`.
- `se/internal/app/release.go`: the hidden command `se release-run`, which the detached process runs.
- `se/internal/registry/manifests/checks.yaml`: the parameter `release.branch` (text, default `release`). The two
  default fixtures were written again with `-update`.
- Contract change (wiring only): the reader port `phase: in state` on `checks`, bound to `release/status`, in
  `ports.yaml` and `wiring.yaml` and their copies. `contracts.md`, `verification.md` and `cases.json` were
  generated again. `contracts.cue` did not change.
- A fixture `state/a-failing-release.yaml` for the reader test.
- Tests: M-1 to M-7 in `merge_test.go`; in `contract_test.go` the cases `release/start.4` and
  `release/status.3` to `.5`; `TestReleaseRunMerges` in `se/internal/app/release_test.go`.

### Differences from the design input

- **R1:** no worktree. The merge needs no checkout (`MergeInto`). Rejected: a worktree, because `AddWorktree` only
  makes a new branch, and the Git fake cannot merge inside a worktree.
- **Interfaces, merge:** the run calls the Git port, not the hub's `vc/write`. The `merge` of `vc/write` checks out
  its target in the person's tree; test V3 of `vc` asserts it. That would break F15.a.
- **Interfaces, the default branch:** from the Git port too; `vc/read` has no operation for it.
- **R2:** the hidden command is `se release-run`, not `se release run`. The manifest command `release` takes no
  arguments, so `run` would be refused there.
- **R4:** needs the reader port `phase` on `checks`. A writer may not read its own value.
- **R5:** no abort is needed. A conflict changes nothing, because nothing was checked out.
- **R7 not done:** old `se push release` keeps its own merge until CK5.2 to CK5.4 replace the rest of it. Then the
  old file goes (DEC-U52).
- **Contract rows:** the three examples of `release/start` also hold the suite's `programs/run` and the result
  "waiting for the person". They wait for CK5.2.

### Findings for later packages

1. **HUB1.4:** start `release.Starter{Detach: x.Programs.Detach}.Serve(port)` on the `checks` port.
2. **CK5.2:** take the phase from "merged" to "suite running" and on. Make the tree for the suite from the release
   tip, for example a worktree with no branch. Claim the three `release/start` examples.
3. **VC / contracts:** `vc/write` has no merge without a checkout. Add one, or let the release keep the Git port.
4. **Installation:** SE needs Git 2.38 or later for the release merge. The dependency check should name it.
5. **Old code (DEC-U52):** the old `toRelease` of `se push release` still checks out the release commit in the
   person's tree.

### Time

- **Work:** 70 minutes: the port call with its suite case, the element, the command, the tests, this output.
- **Overhead:** 20 minutes: reading in, the base merge, fixtures, the full checks, the report.
- **Lost:** 15 minutes: a test that hung on the stub, two package-level variables, the writer that could not read
  its own value.
