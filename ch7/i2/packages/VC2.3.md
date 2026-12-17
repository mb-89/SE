---
id: VC2.3
title: Push at every gate
group: VC2
kind: feature
serves: [F4.b]
in: [VC2.1, VC1.2]
where: [se/internal/vc/gatepush.go]
estimate_min: 120
---
# VC2.3 Push at every gate

Outcome: when the person blesses a gate, the gate reaches the remote with no command, so a new machine starts from
the last gate; a push that fails shows as a finding and never fails the gate.

## For the person

1. Answer to your note: no new command and no changed command. The gate verdict's commit is pushed under the hood
   by `vc.PushGate`, with a lease. A failed push is a finding (on the status band), never a failed gate.
2. `se checkpoint` is removed, with every text that names it: the agent file, the step usage texts, the remedies
   of the Git check and of `se push dev`, and its tests and cases.
3. Choice: `se <step>` still commits a step's output when its files changed (the step target). Without it no step
   would ever be "done" in `se state`. A step commits and never pushes, a gate step neither (DEC-U82). The push
   happens at the gate's bless. Rejected: drop that commit too, and let the agent use `git commit` (the steps then
   lose their `SE-Step` trailer).
4. Choice: the "not pushed" finding is derived, not stored: it holds while the remote lacks the gate's commit and
   goes by itself after a later push passes. Rejected: a finding that some code must clear.
5. Risk: the bless that calls `vc.PushGate` is PS5.2 (gate verdict), not built yet. Until it is, nothing pushes at
   a gate. Rejected: build a stand-in verdict here; it would be a second path for PS5.2 to remove.

## Versions

- Initial version: push after a gate step's checkpoint, inside `se checkpoint`.
- Changed after send-back: the push moves to the gate verdict with no command, a failed push becomes a finding,
  and `se checkpoint` is removed.
- Blessed with a change: steps commit and never push; only a gate pushes (DEC-U82).
- Design implemented: `vc.PushGate` and its derived finding are built, no step pushes, and `se checkpoint` is gone.

## Changes at bless

The person: "in general, i dont want steps to push. commit: ok push: no. gates push" (DEC-U82). Applied: For the
person 3 and G8 now say that a step commits and never pushes, and that the push happens at the gate's bless. The
errors follow DEC-U81: each cause of the finding has its own rule ID (G6).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | `vc.PushGate(g, gate)` pushes the current branch after the caller committed the gate's verdict. The caller is the gate verdict (PS5.2). | The person: the bless pushes under the hood. VC2.1 K2: vc does not read the process model, so the caller names the gate. | A push inside the checkpoint (the first version). A new command. |
| G2 | The remote is the one `DefaultBranch` names (the upstream remote, else the only remote). The branch is the current branch. | The rule of today's `state.push`, ported. | A remote named by the caller: no caller has one. |
| G3 | The lease is `refs/remotes/<remote>/<branch>`, read with `Log`. No such ref: an empty lease (a new branch). | A lease push moves that ref (VC1.2 P1), so it is the id this machine last saw. | A plain push (VC1 D3 asks for the lease). A force push: it loses another machine's commits. |
| G4 | On `Moved`, one second try with `Moved.Now` as the lease. `PushWithLease` refuses it with `ErrNotMerged` when this branch does not hold that id. | A missing or stale tracking ref must not block a safe fast-forward. VC1.2 L1 keeps the second try safe. | Give up at once: a false finding. A fetch first: it changes the caller's refs. |
| G5 | `vc.GateFinding(g, gate, id)` derives the finding: none while the remote branch holds `id`, else a warning with cause, expectation and remedy (Q5). `PushGate` answers the same finding. | The person: a failed push is a finding, never a failed gate. The person's rule: state is derived, never stored. A later push clears it. | A stored finding. A refusal of the bless. |
| G6 | One finding per gate (`id` `vc/gate-not-pushed:<gate>`), severity `warning`, `step` is the gate. Its `rule` is the ID of the cause (DEC-U81): `vc/gate-not-pushed/no-remote`, `/moved` (another machine pushed), `/not-merged` (this branch lacks the remote's commits), `/refused` (the remote's reason), `/failed` (any other error). | One id per gate, so the status band counts it once. A code search finds each cause; each has its own remedy. | One rule for every cause: the cause has no ID a search finds. |
| G7 | `se checkpoint` goes: the command, its old help line, the agent file's instruction, the usage texts "then se checkpoint --step", the remedies in `checks/git.toml` and `se push dev`, its tests and its cases. | The person's direction; DEC-U52: port, then remove. No story uses it; the registry lists it as dropped. | Keep it until PS ends steps (VC2.1 K9): grandfathering. |
| G8 | The step target `se <step>` keeps its commit of the step's output, now a private function of `state`. A step never pushes (DEC-U82): the old push after a gate step's commit goes, and the gate's bless pushes (G1). Its texts say "then se <step>". | `se state` derives "done" from the `SE-Step` trailer. With no commit by SE, no step would ever be done. | Drop the commit and tell the agent to use `git commit`: `se state` breaks. Port the target to `vc.Commit` here: that is the Process steps package that ends a step, and it changes many old cases. |
| G9 | The vcs door's fake: a `Bare` keeps the commits pushed to it, and `Clone(url)` makes a new fake from a bare, as `git clone` does. The door stays `io/git` (DEC-U67: a later package renames it). | The card's test needs a second machine. | Check only the bare's branch id: it does not show that a new machine can read the gate. |

## Interfaces

**In: the gate push.**

- Who calls: the gate verdict (PS5.2, Process steps module), after the person's Bless in the cockpit and after
  the verdict's commit. Nobody else; no person or agent calls it directly.
- Through: the Go call `vc.PushGate(g sio.VersionControl, gate string) vc.Pushed`. No hub message: no contract in
  `contracts.json` names a gate push. `vc/write` op `push` (VC1.1) stays as it is; it takes its lease from the
  asker.
- Answer `vc.Pushed`: `Remote` ("" when none), `Branch`, `ID` (the pushed commit, "" when not pushed), `Finding`
  (a `*msg.Finding`, nil when pushed).

**In: the derived finding.**

- Who calls: the Process steps module, when it derives `findings/process` (it knows the last gate's commit).
- Through: the Go call `vc.GateFinding(g sio.VersionControl, gate, id string) *msg.Finding`.
- Answer: a `msg.Finding` with `id` (`vc/gate-not-pushed:<gate>`), `rule` (the cause's ID, G6), `severity`
  (`warning`), `step` (the gate), `cause`, `expectation`, `remedy`, `link`. It reaches the status band through
  `findings/process`, as every process finding does.

**Out: the vcs door** (`sio.VersionControl`, package `io/git`), with no hub message: `Branch`, `DefaultBranch`,
`Log("refs/remotes/<remote>/<branch>")`, `Unpushed`, `PushWithLease(remote, branch, expect)`. The errors read:
`*sio.Moved`, `sio.ErrNotMerged`, every other error as the remote's reason.

**Removed:** the shell command `se checkpoint --step <id>`. After this package `se checkpoint` answers as an
unknown command.

**Test only:** the fake's `Clone(url)`.

## Tests

In `se/internal/vc/gatepush_test.go`, on the vcs fake:

- P-1 `TestNewMachineGetsLastGate` (card, F4.b): machine A commits steps S1 and G1, `PushGate(G1)`, then S2. A
  clone of the remote on machine B reads G1 as its last checkpoint. S2 is not on B.
- P-2 `TestKilledSessionLosesNothing` (F4.b): after the S2 commit the session stops. A new port on the same
  repository finds S2 in the log; the remote is unchanged.
- P-3 `TestLeaseFromTrackingRef`: a second gate push takes the first push's id as its lease and passes.
- P-4 `TestRemoteMovedIsAFinding`: another machine pushed the branch. The answer is a finding "the remote moved";
  the remote keeps the other machine's commit; the local commit stays.
- P-5 `TestStaleTrackingRefRetries`: no tracking ref, and the remote's branch is an ancestor of the local one. The
  second try with `Moved.Now` pushes, with no finding.
- P-6 `TestNoRemoteIsAFinding`: a finding "no remote"; the commit stays.
- P-7 `TestHookRefusalIsAFinding`: the finding's cause holds the remote's reason.
- P-8 `TestFindingIsDerived`: `GateFinding` answers the finding while the remote lacks the gate, and nil after a
  later push passes.

In `se/internal/app`:

- R-1 `se checkpoint --step a` answers "unknown command", like any other name SE does not know.
- R-2 the step usage (`se 6.1 --help`) and the step target's "run" answer end with "then se 6.1".
- R-3 no shipped text names `se checkpoint`: the agent file, the check manifests and the answers of `se push dev`.

Removed: `TestGateCheckpointPushes` and the command's own tests in `state/checkpoint_test.go`. The old cases that
run `se checkpoint` (`C02`, `C42`, `RF`, `S2`, `S3`, `S3.2`, `UC3`) run `se <step>` where the answer is the same;
a case that tests only the command goes.

In the vcs door suite `se/internal/io/git/contract_test.go` (the fake always, real Git with `SE_REAL=1`):

- D-3 "a clone of the remote after a lease push holds the pushed commit with its trailers": the fake's `Clone`
  agrees with `git clone`.

## Open

1. PS5.2 (gate verdict) must call `vc.PushGate` after it commits the verdict, and its card should list VC2.3 in
   `in`. Until PS5.2 is built, no gate is pushed. I do not change the plan; the integrator decides.
2. `findings/process` says it holds "a step output missing, a template version out of date". The gate push
   finding is a third kind. No contract change is needed (a set of findings), but the text could name it.

## Red

The tests ran first against stubs: `PushGate` answered a finding "not built", `GateFinding` answered none, and the
fake's `Clone` answered "clone: not built (VC2.3)".

- P-1 `TestNewMachineGetsLastGate`: `gate push: {Remote: Branch: ID: Finding:0xc0001368f0}`.
- P-3 `TestLeaseFromTrackingRef`: `first: {… Cause:not built …}`.
- P-4 `TestRemoteMovedIsAFinding`: `clone: not built (VC2.3)`.
- P-5 `TestStaleTrackingRefRetries`: `retry: {Remote: Branch: ID: Finding:0xc000137380}`.
- P-6 `TestNoRemoteIsAFinding`: `want a warning vc/gate-not-pushed/no-remote for G1 with cause, expectation and
  remedy, got {… Cause:not built …}`.
- P-7 `TestHookRefusalIsAFinding`: the same line with `vc/gate-not-pushed/refused`.
- P-8 `TestFindingIsDerived`: `while the remote lacks G1: <nil>`.
- P-2 `TestKilledSessionLosesNothing` passed on the stub, which pushes nothing. It guards DEC-U82: a step never
  pushes.
- R-1 `TestCheckpointCommandIsGone`: `se checkpoint: 2 "se: refused: step kickoff has no output; nothing
  committed; …"` (the old command still ran).
- R-2 `TestStepTextsNameTheStep`: `se 6.1 --help: 0 "usage: se 6.1\nstep 6.1 Interfaces: write ch6/contracts.json,
  then se checkpoint --step 6.1\n"`.
- R-3 `TestNoTextNamesCheckpoint`: nine lines `<file> names se checkpoint` (app.go, old.go, target.go, se.md,
  git.yaml, dev.go, checkpoint.go, inputs.go, and status.go, which was a false match of `case checkpoint`; the
  pattern now needs a word start).
- D-3 fake: `contract_test.go:1026: clone: not built (VC2.3)`. D-3 real passed before the build: `git clone`
  already does it. D-3 guards that the fake agrees.

Mutation check after green: with the second try (G4) off, P-4 and P-5 fail.

## Design output

### For the person

Outcome: reached for the version control part. `vc.PushGate` pushes a gate with a lease, and a new machine gets the
last gate (P-1). A failed push is a derived finding, never a failed gate. No step pushes (DEC-U82). `se checkpoint`
is gone. The bless itself does not call it yet: that is PS5.2, not built.

1. A step commits and never pushes, a gate step neither. `se step done` of a gate does not push either: it pushed
   before, and DEC-U82 removes that too.
2. `se checkpoint` and every text that named it are gone. Its rules (only the step's paths, the work branch, the
   inputs hash) stay in `se <step>`, which commits once the output is written.
3. A step done before with nothing new to commit used to get a refusal from `se checkpoint` naming `se step done`.
   `se <step>` now gives the same hint in its "run" answer, with exit 0 (case C42.e4b).
4. Risk: until PS5.2 calls `vc.PushGate`, no gate reaches the remote. Before this package, a gate step's commit
   pushed.

### What was built

- `se/internal/vc/gatepush.go`: `PushGate` (lease from the tracking ref, one second try with `Moved.Now`), and
  `GateFinding` (derived from `Unpushed`). Six rule IDs, one per cause: `vc/gate-not-pushed/no-remote`, `/moved`,
  `/not-merged`, `/refused`, `/failed`, `/missing`. The finding id is `vc/gate-not-pushed:<gate>`, severity
  `warning`.
- `se/internal/vc/gatepush_test.go`: P-1 to P-8.
- `se/internal/io/git/fake.go`: a `Bare` keeps the commits pushed to it; `Fetch` brings them; `Clone(url, tree)`;
  `Bare.Accept` and `DropRef` for tests. `contract_test.go`: the rig's `clone` and D-3, on both adapters.
- `se/internal/state/checkpoint.go`: `Checkpoint(x, args)` is now `CommitStep(x, id)`, called only by the step
  target. `push` is gone, and with it the push of `se step done`.
- Removed: the `checkpoint` command (`app.go`) and its old help line (`old.go`). Texts changed: the step usage and
  the target's answer ("then se <step>"), the agent file, the remedy in `checks/git.yaml` and in `se push dev`, the
  reason in `registry/old-tools.yaml`.
- Tests: `app/gate_test.go` (R-1 to R-3). `TestGateCheckpointPushes` became `TestStepsNeverPush`. The state tests
  call `CommitStep`. The old cases run `se <step>`. F5.vc now checks that a gate step does not push. S3.r5c names
  `se <step>`. C42.e4b wants the hint in the answer.

Checks: `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. With `SE_REAL=1` the vcs door suite, `vc`,
`state`, `app` and `land` pass. The case runner: 148 pass, 0 fail.

### Differences from the design input

- G6: a sixth cause, `/missing`, for the derived finding (no push was tried, so the cause is not known).
- G7: `se step done` lost its gate push too. The design input did not name it; DEC-U82 covers it.
- The design input said "a case that tests only the command goes". None went: each case got the same meaning
  through `se <step>`, three with changed wants (F5.vc, S3.r5c, C42.e4b).
- The step target's hint for a step done before (point 3) is new. It ports the old refusal's remedy (DEC-U52).
- `cli/line_test.go` still checks that the line does not take the word `checkpoint`. It is true and harmless; I
  left it.

### Findings for later packages

- PS5.2 (gate verdict): commit the verdict, then call `vc.PushGate(g, gate)`. Show `Pushed.Finding` and derive it
  again with `vc.GateFinding(g, gate, id)` into `findings/process`. Its card should list VC2.3 in `in`.
- The status band counts the finding only once PS5.2 publishes it in `findings/process`.
- `HANDOVER.md` and `changes/CR-13.md` still name `se checkpoint`. They are records of the past, so I left them.
- `msg.Refusal` has no ID field yet (DEC-U81). The new errors here are findings, whose `rule` is the ID.

### Time

- Work: 85 min (design rework, tests, code, the removal across cases and texts, this write-up).
- Overhead: 30 min (reading the brief and records, two merges of the base, reports).
- Lost: 10 min (the container came back on the base branch, so I restored my branch; a compile slip in the rename;
  R-3's false match).
