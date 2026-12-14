---
id: VC2.3
title: Push at every gate
group: VC2
kind: feature
serves: [F4.b]
in: [VC2.1, VC1.2]
where: [se/internal/vc/gatepush.go]
estimate_min: 70
---
# VC2.3 Push at every gate

## Bottom line

After the checkpoint commit of a gate, SE pushes the work branch with a lease (VC1.2), so a new machine gets the
state of the last gate. Other checkpoints stay on this machine (VC2 D4). A push that fails never undoes the
checkpoint: the commit stays, and the answer warns "not pushed" with the cause and the remedy.

For the person:

1. `se checkpoint --step <gate>` pushes with a lease, no longer with a plain push. When the remote branch moved
   (another machine pushed it), SE does not overwrite it and does not merge on its own. It warns "not pushed: the
   remote moved", with the remedy "fetch, merge, checkpoint again".
2. New: a gate checkpoint in a repository with no remote warns "not pushed: no remote; a new machine does not get
   this gate". Today SE says nothing in that case. This adds a warning line to every gate of a project with no
   remote.
3. Rejected: push every checkpoint (noise on the remote, VC2 D4); fetch and merge on our own when the remote moved
   (a merge conflict at a gate is for the person or WQ4, not a side effect of a checkpoint).
4. Risk taken: the old `se checkpoint` command gets the new push. Its answer texts stay ("; pushed to origin",
   "not pushed: the checkpoint stays local (…)"), so the old cases stay green.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | A separate call `vc.PushGate(g, r)` after `vc.Commit`. The caller says the step is a gate. | VC2.1 K2: vc does not read the process model. The gates come from `steps/gates` (Process steps). | A `Gate` field on `Checkpoint`: it mixes the commit with the exchange. vc reads `gate = true` from the model: VC2 open point 1 rejects it. |
| G2 | The remote is the one `DefaultBranch` names (the upstream remote, else the only remote). The branch is the current branch. | The rule of today's `state.push`, kept. | A remote named in the call: no caller has one to give. |
| G3 | The lease is the remote-tracking ref `refs/remotes/<remote>/<branch>` (read with `Log`). No such ref: the lease is empty (a new branch). | A push with a lease moves that ref (VC1.2 P1), so it is the id this machine last saw. | A plain push (today): it refuses a moved remote too, but VC1 D3 asks for the lease. A force push: it loses another machine's commits. |
| G4 | On `Moved`, one second try with `Moved.Now` as the lease. `PushWithLease` refuses it with `ErrNotMerged` when this branch does not hold that id. | A missing or stale tracking ref (a deleted ref, a push from another tool) should not block a safe fast-forward. VC1.2 L1 keeps the second try safe. | Give up at once: a false "not pushed". Fetch first: it changes the caller's refs, and it needs the network twice. |
| G5 | A refused push is a warning, never a failure. The checkpoint commit stays. The warning is a `msg.Refusal` (cause, expectation, remedy, Q5). | F4.b first half: a killed or refused session loses nothing on this machine. | Fail the checkpoint: the person sees an error for a commit that holds. |
| G6 | No remote: a warning "not pushed: no remote; a new machine does not get this gate". | F4.b second half fails silently today. The person should know. | Silence (today's `state.push`). |
| G7 | `state.push` calls `vc.PushGate` and keeps its texts. | One push rule, not two. VC2.1 K9 keeps the old command until PS calls `vc.Commit`. | Leave the old plain push: two rules for one gate. |
| G8 | The fake's `Bare` keeps the commits that are pushed to it, and the fake gets `Clone(url)`: a new fake from a bare, as `git clone`. | The card's test needs a second machine. Today a fake bare holds the branch ids only, not the commits. | Check only the bare's branch id: it does not show that a new machine can read the gate. |

## Interfaces

**In: the gate push.**

- Who calls: today the old `se checkpoint --step <id>` (the agent or the person in the shell) when the step has
  `gate = true`. Later the Process steps element at a step's end, when `steps/gates` holds the step.
- Through: the Go call `vc.PushGate(g sio.VersionControl, r vc.Result) vc.Pushed`. `r` is the answer of
  `vc.Commit`. No hub message: no contract in `contracts.json` names a checkpoint or a gate push. The hub request
  `vc/write` op `push` stays as it is (VC1.1); it takes its lease from the asker.
- Answer `vc.Pushed`: `Remote` (the remote, "" when none), `Branch`, `ID` (the pushed commit, "" when not pushed),
  `Warning` (a `*msg.Refusal`, nil when pushed).
- Shell answer of `se checkpoint --step G1`: `committed 3a9f01: step G1 (1 file); pushed to origin`, or the same
  line with a warning `not pushed: <cause>` and its remedy.

**Out: the Git port** (`sio.VersionControl`), with no hub message: `Branch`, `DefaultBranch`,
`Log("refs/remotes/<remote>/<branch>")`, `PushWithLease(remote, branch, expect)`. The errors read: `*sio.Moved`,
`sio.ErrNotMerged`, every other error as the remote's reason.

**Test only:** the fake's `Clone(url)` and the door suite's clone of a bare remote.

## Tests

In `se/internal/vc/gatepush_test.go`, on the Git fake:

- P-1 `TestNewMachineGetsLastGate` (card, F4.b): machine A checkpoints S1, gate G1, then S2. A clone of the remote
  on machine B reads its last checkpoint: G1, with its handover. S2 is not on B.
- P-2 `TestKilledSessionLosesNothing` (F4.b): after the S2 checkpoint the session stops. A new port on the same
  repository finds S2 in the log; the remote is unchanged.
- P-3 `TestLeaseFromTrackingRef`: a second gate push takes the first push's id as its lease and passes.
- P-4 `TestRemoteMovedKeepsCheckpoint`: another machine pushed the branch. The gate push warns "the remote moved";
  the remote keeps the other machine's commit; the local checkpoint stays.
- P-5 `TestStaleTrackingRefRetries`: no tracking ref, and the remote's branch is an ancestor of the local branch.
  The second try with `Moved.Now` pushes.
- P-6 `TestNoRemoteWarns`: no remote: a warning, nothing pushed, the commit stays.
- P-7 `TestHookRefusalWarns`: the remote refuses: a warning with the remote's reason.

In `se/internal/state/handover_test.go`: `TestGateCheckpointPushes` stays green unchanged (G7), and one new case:
a gate with no remote warns (G6).

In the door suite `se/internal/io/git/contract_test.go` (the fake always, real Git with `SE_REAL=1`):

- D-3 "a clone of the remote after a lease push holds the pushed commit with its trailers": proves the fake's
  `Clone` agrees with `git clone`.

## Open

1. The verdict of a gate (`gate/verdict`, the person's Bless) writes `steps/gates`. Is the verdict a file that
   gets its own checkpoint and push? This package pushes the gate step's checkpoint only. Proposal: the package
   that records the verdict calls `vc.PushGate` after its commit.
