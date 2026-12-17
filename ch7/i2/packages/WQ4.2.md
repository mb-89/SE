---
id: WQ4.2
title: "Merge, gate, push"
group: WQ4
kind: feature
serves: [C1.b, C13, DEC-9a, DEC26]
in: [WQ4.1, CK1.2, CK3.1]
do: "Merge dev, gate the merged tree, push to push.Branch(id) with the remote's id as lease, or retry; squash or keep the empty claim commit (WQ4.1)."
out: package push
where: [se/internal/work/push/push.go]
names: [push/package]
estimate_min: 110
---
# WQ4.2 Merge, gate, push

Outcome: a worker hands in its package with one `se push`: SE merges the latest base into it, checks the merged
tree, and pushes it to the package's own branch; two workers never lose each other's change, and no CI runs.

## For the person

1. `se push` (the agent's push) merges the base branch into the package branch, asks `checks/verdict` for the
   merged tree, and pushes the package branch `work/<id>` with the remote's id as the lease. A refused verdict
   pushes nothing and names the finding.
2. **The package goes to its own branch, not to the base.** You review the output before it is merged (the brief:
   "Only an accepted output is merged"). Rejected: push onto the base branch, as the `push/package` contract
   examples still say ("merges onto main"). See Open 1.
3. When the remote branch moved (another push to the same package), SE fetches, merges again, checks again and
   pushes again, up to three times; then it stops with a refusal that names the remote's commit. Nothing is forced.
4. The empty claim commit of WQ4.1 is kept, not squashed. It records who claimed the package; a squash would
   rewrite a pushed branch. Cost: one commit with no change in the history of the package.
5. `se push` is a gate: it is the one place in a package where SE pushes (DEC-U82). No CI: the check runs on the
   worker's machine (DEC-7e, C13).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | `push.Package(vc, checks, id) (Verdict, error)`: check the branch is `work/<id>`; `Fetch` the base and the package branch; `Merge` the base into HEAD; ask `checks/verdict` for the merged commit (`target: dev`); on allow, `PushWithLease(remote, work/<id>, <remote id seen at fetch>)`. | The card. The lease is the id this machine fetched, as VC2.3's gate push does. | `Push` without lease: a second worker's commit on the branch would be lost. |
| P2 | A merge conflict stops the push: the merge changes nothing (port rule) and the answer names the paths, with the remedy "resolve, commit, push again". | No half-merged tree is gated. | Merge with a strategy that picks a side: hides a conflict. |
| P3 | Retry on `*Moved`: fetch the package branch, merge it into HEAD, merge the base again, verdict again, push with the new lease. At most three tries. | DEC26: retest after any move. Three bounds a loop with two busy pushers. | No retry: the worker does by hand what SE can do. Retry forever: no end. |
| P4 | The verdict is asked once per tree; the pre-push hook reuses it for the same tree (DEC-U24). | One verdict per tree runs the slow part once. | Run the checks again in the hook. |
| P5 | Keep the claim commit (For the person 4). | WQ4.1 finding; no force push. | Squash on push: needs a force push of a shared branch. |
| P6 | The answer is a `#Verdict`: `allow: true` with reason `pushed <id> to work/<id> at <commit>`, or `allow: false` with the finding's cause, expectation and remedy. | The contract's guarantee. | |
| P7 | The Work module answers `push/package`; its Git calls go through `vc/write` (`merge`, `fetch`, `push`) as the contract's calls name them, with `op: "push"` taking `branch` and `lease`. | DEC-U24; the contract calls. | Call the Git door directly from work: not its port. |
| P8 | Wrong branch (not `work/<id>`, or no package in the session): refused before any merge. | One package per branch (WQ4.1). | Push whatever branch is checked out. |

## Interfaces

- **Agent → Work (new).** Who: the worker agent. Through: hub request `push/package`, command `se push`. Request
  `{args: {}, actor: "agent", session}`; the package comes from the session's start event (`session/events`).
  Answer `#Verdict{allow, reason, cause, expectation, remedy}`.
- **Work → Version control.** Through: `vc/write`.
  - `{op: "fetch", remote, branch}` for the base and `work/<id>`.
  - `{op: "merge", ref: <base>}` into HEAD; answer the merge commit, or a refusal with the conflicting paths.
  - `{op: "push", branch: "work/<id>", lease: <id>}`; refusal `the remote moved` with `detail.now`.
- **Work → Checks.** Through: `checks/verdict`, request `{tree: <commit>, target: "dev"}`, answer `#Verdict`.
- **The person.** No new command for the person. The branch `work/<id>` on the remote is what they review.

## Tests

In memory with the fake Git, fake hub and a fake verdict; a door test on real Git with two clones and a bare remote.

- P-T1 `two workers push in turn without a lost change` (card): two clones push to one package branch in turn;
  the second is moved, retries, and the remote holds both changes.
- P-T2 `no CI`: no call other than the local verdict decides; the fake remote gets one push and no other request.
- P-T3 `a refused verdict pushes nothing`: an open error finding gives `allow: false` and no push call.
- P-T4 `a merge conflict stops`: the conflicting paths are named; HEAD is unchanged.
- P-T5 `three moves stop`: the third `*Moved` gives a refusal with the remote's commit.
- P-T6 `the claim commit is kept`: the pushed history holds the `SE-Claim` commit.
- P-T7 `the wrong branch is refused`.
- Contract cases of `push/package`: claimed only after Open 1 is settled.

## Open

1. **The contract says "merges onto main" and pushes `main`** (`push/package` examples). The card and the review
   rule say the package goes to `work/<id>`. I follow the card. Finding for the integrator: a contract change
   (DEC-U75) to `into: <base>` on the package branch and `push, branch: work/<id>`. Until then the three contract
   cases of `push/package` fail by design, and I do not claim them.
