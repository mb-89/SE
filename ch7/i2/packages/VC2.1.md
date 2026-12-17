---
id: VC2.1
title: Checkpoint commit
group: VC2
serves: [F4.b, DEC-4b, Q19.a]
in: [VC1.1]
where: [se/internal/vc/checkpoint.go]
---
# VC2.1 Checkpoint commit

## What the package does

It commits a checkpoint on the work branch through the Git port (`sio.VersionControl`). The commit takes only the
step's own paths that changed. Every other change stays in the tree, and the answer lists it with its owner. The
message holds the step's title, the handover (open, done, next) and the trailers `SE-Step`, `SE-Inputs` and
`SE-Version`. A handover-only checkpoint (before a compaction or a clear) is an empty commit with no `SE-Step`. A
reader gives a checkpoint back from a commit, so a new session after a stop finds where the work stands (Q19.a).

The card was marked "port, person review" and "trivial". It was built without a person. See "What a person would
have had to decide" at the end.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| K1 | Take VC2 D1 to D3 as proposed. D4 (push at a gate) is VC2.3's card. | The cards split them. | Push here: it takes VC2.3's work and its test. |
| K2 | `vc.Commit(g, c, owner)`: `c` is a `Checkpoint` (step, title, owned paths, inputs hash, handover). `owner(path)` names the owner of a path left out. The caller gives both: the step's owned paths and the owner come from Process steps. | VC2 open point 1: VC2 must not read the process model. No request for the owned paths exists in `contracts.json`, and PS1 is not built. A function keeps the seam open for either. | Read `model.toml` as `state.Checkpoint` does: VC2 open point 1 rejects it. A new request in `contracts.cue`: the brief forbids a change there. |
| K3 | A path is the step's own when it equals an owned path or lies in an owned folder (`docs/` holds `docs/a.md`). The changed paths come from `Changed("HEAD")`. | The rule of `state.Step.owned`, kept. | Globs: no owned path today needs one. |
| K4 | A step with no own change is refused with Q5: "step 3.2 has no output; nothing committed". Changes of others alone do not make a checkpoint. | `state.Checkpoint`'s rule, kept. A commit with only the trailers would mark the step done with no output. | An empty commit: it lies about the output. |
| K5 | Work only on a work branch: on the default branch, or with no branch checked out, the checkpoint is refused. A repository with no commit yet is allowed (the first commit of a new project). | `state.onDefault` (C02 error 4), ported. Only the merge writes the default branch. | Leave the check to the caller: one missed check commits on main. |
| K6 | The message: line 1 the title (`3.2 requirements`), then the handover paragraph (`open: ...`, `done: ...`, `next: ...`, each `none` when empty), then the trailers in the order `SE-Step`, `SE-Inputs`, `SE-Version`. The handover keys are lower case. | VC2's example. Git reads trailers from the last paragraph only, so the handover lines are no trailers. A door test proves it on real Git. | The handover as trailers: it would be read by every trailer reader. Capitalized keys: they look like trailers to a person. |
| K7 | A handover-only checkpoint is `CommitEmpty` with `SE-Version` only; it takes no file, so the open step's files stay in the tree. | VC2 D2 and G3: no `docs/handover.md`, and the step stays open. | Write and commit a handover file (iteration 1): D2 drops it. |
| K8 | `vc.Read(commit)` gives the checkpoint back from a commit: step, inputs, version, title and handover. A commit with no `SE-Version` is no checkpoint. | Q19.a's test needs to read what a stopped worker left; VC2.2 builds its report on it. | Leave the reader to VC2.2: Q19.a could not be tested here. |
| K9 | The old `state.Checkpoint`, `state.Handover` and `se checkpoint` stay. | 196 old cases and the old step targets call them (RG1.2 Open 2). The process element will call `vc.Commit` when PS builds the step's end. | Delete them now: the old tests fail, and no caller of the new one exists yet. |

## Ports and message types

Port: `sio.VersionControl` (`Changed`, `Commit`, `CommitEmpty`, `Log`, `Branch`, `DefaultBranch`). No hub message:
no contract of `contracts.json` names a checkpoint (the packages table: "no command: VC2.1 checkpoints at the end of
every step"). The verification row lists no contract test for VC2.1.

## Tests

In `se/internal/vc/checkpoint_test.go`, on the Git fake:

- K-1 `TestOtherChangesStayOut` (card): two changed files of two steps and one of no step; one checkpoint commits the
  step's file only; the two others are still changed in the tree, and the answer lists each with its owner.
- K-2 `TestMessageHoldsHandoverAndTrailers`: the message is title, handover, trailers; `Log` gives exactly the three
  trailers; `Read` gives the checkpoint back.
- K-3 `TestNoOwnChangeIsRefused`: only another step's change: a refusal with Q5; no commit.
- K-4 `TestHandoverOnly`: a commit with no file and no `SE-Step`; the open step's file stays changed.
- K-5 `TestDefaultBranchIsRefused`: on `main` a refusal; on a work branch the commit; with no commit yet the commit.
- K-6 `TestStopAndResume` (Q19.a): a worker writes its output and half of another file, checkpoints, and stops. A
  new session reads the last commit: step, next step and the inputs hash; the half-written file is still in the tree.
  A worker that stops before a checkpoint loses no file either.
- K-7 `TestReadSkipsOtherCommits`: a commit with no `SE-Version` is no checkpoint.

In the door suite `se/internal/io/git/contract_test.go` (fake always, real with `SE_REAL=1`):

- D-1 "a commit of named paths leaves another path's staged change out, and staged": real Git's `commit -- <paths>`.
- D-2 "a body of key-like lines before the trailers is not read as trailers".

The boundary check of VC1.3 (`TestGitOnTodaysTree`) must stay green: `se/internal/vc` runs no git.

## Red

The tests ran first against a stub: `Commit` gave "not built", `Read` gave no checkpoint.

- K-1 `TestOtherChangesStayOut`: `Commit: not built`.
- K-2 `TestMessageHoldsHandoverAndTrailers`: `Commit: not built`.
- K-3 `TestNoOwnChangeIsRefused`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error
  not built`.
- K-4 `TestHandoverOnly`: `Commit: not built`.
- K-5 `TestDefaultBranchIsRefused`: the same kit line twice, and `the first commit of a new project: not built`.
- K-6 `TestStopAndResume`: `Commit: not built`.
- K-7 `TestReadSkipsOtherCommits` passed on the stub, which reads no commit as a checkpoint. It guards `Read`.
- D-1 and D-2 passed on both adapters before the build (`SE_REAL=1` too): the port already commits named paths only
  (`git commit -- <paths>` leaves another path's staged change staged), and git reads trailers from the last
  paragraph only. They guard what VC2.1 relies on.

Mutation checks after green: with the owned-path filter off, 6 failure lines (K-1, K-4); with the branch check off,
K-5 fails on `main` and on a detached HEAD (the detached case first passed for a wrong reason, the step's own
refusal; the test now checks the cause).

## Design output

**Built.**

- `se/internal/vc/checkpoint.go`: `Checkpoint`, `Handover`, `Left`, `Result`, `Commit` (own paths only, others
  listed with their owner, Q5 refusals, the work-branch rule) and `Read` (a checkpoint from a commit).
- `se/internal/vc/checkpoint_test.go`: K-1 to K-7, on the Git fake.
- `se/internal/io/git/contract_test.go`: the door cases D-1 and D-2, and the rig's `stage`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. With `SE_REAL=1` the Git door
suite, `vc` and the boundary check pass. `se/internal/vc` runs no git, so `TestGitOnTodaysTree` stays green.

**Differences from the design input.**

- VC2 "How" says to move checkpoint and handover out of `se/internal/state`. The new code is in `vc`; the old code
  stays (K9) until the process element calls `vc.Commit`. The `Stash` caller in `land` is not touched: it is the push
  to dev (C18), not a checkpoint.
- VC2 D1's warning is the `Left` list of the result. The caller writes it; `vc` prints nothing.
- VC2 D4 (push at a gate) is VC2.3.
- The story's resume report ("3.2 done, 3.3 next") is VC2.2's. `Read` gives it the data.

**Findings for later packages.**

- VC2.2: find the last checkpoint with `Log("HEAD")` and the first commit that `Read` accepts. A handover-only
  checkpoint has no `Step`; its `Handover.Open` names the open step.
- VC2.3: push after `Commit` when the step is a gate. The result's `ID` is the commit to push. `state.push` shows
  the old warning text.
- WQ1.1: `SE-Inputs` is the trailer key (`vc.TrailerInputs`), as in iteration 1 (`state.inputsTrailer`).
- PS (the step's end): call `vc.Commit` with the step's owned paths and an owner function, and show `Left` as a
  warning with each owner. Then `state.Checkpoint` and `state.Handover` can go.
- The handover lines start with lower-case `open:`, `done:`, `next:`. A tool that reads trailers from the whole
  message, not the last paragraph, would take them for trailers. Git does not (D-2).

## Open

1. **Where the owned paths and the owners come from (K2).** Provisional decision: the caller passes them.
   `contracts.json` has no request for a step's owned paths. Question for the person: should `steps/resolved` carry
   each step's owned paths, so that VC reads them as a value (VC2 open point 1)?
2. **New files that SE writes (VC2 open point 2).** Not built here: a file of `se new` is owned by the first step
   only if the process says so. Question: does the first step own `se.yaml` and the first items?
3. **The old `se checkpoint` command.** Provisional decision: it stays, with its old rule (refuse while other
   changes are in the tree). Question: replace its body with `vc.Commit` now, which changes old cases, or wait for PS?

## What a person would have had to decide

Little. The design input's decisions D1 to D3 settle the behaviour, and the old code gives the rest. The points a
person could have taken are K2 (who gives the owned paths: Open 1) and K9 (keep the old command). The "port"
mark fits only because the commit goes through the Git port; the door suite needed two guard cases, not new code.
The "trivial" mark was right.
