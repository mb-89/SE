---
id: WQ4.1
title: Claim by branch
group: WQ4
kind: feature
serves: [DEC-9c]
in: [VC1.2]
where: [se/internal/work/push/claim.go]
trivial: true
estimate_min: 45
---
# WQ4.1 Claim by branch

Outcome: two workers on different machines can no longer build the same package; the second learns who has it.

**Bottom line.** A worker claims a package by pushing a new branch `work/<package>` with one empty claim commit.
The Git host takes the first push and refuses every later one, so exactly one worker holds a package, on any
machine. The second claimer gets a typed refusal that names the holder. No hub, no file, no new message.

## For the person

- SE claims a package by pushing the branch `work/<package id>` to the project's remote (DEC-9c). The branch is
  also where the worker's package is pushed later (WQ4.2).
- The claim is an empty commit with the trailers `SE-Claim: <package>` and `SE-Claimer: <worker>`. The trailer
  makes each claim a different commit, so the host refuses the second one. A branch push of the dev tip alone
  would pass twice ("up to date", VC1.2 finding).
- I do not use the hub's claims (DEC-U46). DEC-9c rejected them for packages: a cloud worker or a colleague on
  another machine cannot see them. The hub claims stay for local resources.
- A claim does not expire. A worker that dies keeps its package until someone deletes its branch. Risk taken: a
  stuck package needs a hand. Release and stale claims are left to the dispatcher (WQ3.5) and the merge (WQ4.2).
- A branch `work/<id>` that a person made by hand counts as a claim too, with "holder unknown" (IF5.c: a
  colleague's branch enters the queue).

## What the package does

It gives one function, `push.Claim`, in `se/internal/work/push/claim.go`. The caller names the package, the
worker, the remote and the base. `Claim` makes the package branch at the base, adds the claim commit, and pushes
the branch with an empty lease (`PushWithLease(remote, branch, "")`, VC1.2). The host decides: one push makes the
branch; every other push gets `*sio.Moved`. `Claim` turns `Moved` into `*Taken` and reads the holder from the
claim commit on the remote.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | The branch name is `work/<package id>`, for example `work/WQ4.1`. The id must match `[A-Za-z0-9][A-Za-z0-9._-]*` and must not end in `.lock` or hold `..`; else `Claim` refuses before any Git call. | One name per package is what makes two claims meet on the host. The check keeps a branch name safe for Git and the shell (DEC-U28). | A name per worker or session (today's night-run branches): two workers never meet, so nothing is claimed. A free-form name from the caller: two callers can spell one package two ways. |
| C2 | The claim is one empty commit (`CommitEmpty`) on the base, message `Claim <id>`, trailers `SE-Claim: <id>` and `SE-Claimer: <worker>`. | The claimer in the commit makes each claim a new commit, so the second push is not a fast-forward and the host refuses it. Without a new commit both pushes send the base tip, and git answers "up to date" twice (VC1.2 finding). The trailer also tells who holds it. | Push the bare base tip: both claims pass. A claim file in the tree: it shows up in the package's diff and must be removed before the merge. |
| C3 | The push is `PushWithLease(remote, "work/<id>", "")`: an empty lease means "the branch must not exist yet". `*sio.Moved` becomes `*Taken`. | VC1.2 made the empty lease and the typed `Moved`. The host's ref update is atomic, so exactly one of N claimers wins (DEC-9c probe: 1 of 20). | A check with fetch, then a plain push: a race between the two steps. |
| C4 | Before the push, `Claim` fetches the remote. When `work/<id>` is there already and its claim commit names the same worker, `Claim` answers the claim again (`Again: true`) with no new commit and no push. In every other case the push decides (C3). | A worker that restarts after a crash must get its own package back, not a refusal. A fetch does not prune, so a tracking ref can name a holder whose branch is gone; it must not refuse a claim. | Refuse the same worker too: a crash then strands the package. Refuse on the tracking ref: a released package stays blocked. |
| C5 | `*Taken` has `Package`, `Branch`, `By` (the claimer, "" when unknown) and `Commit` (the remote's tip). `By` comes from the newest commit on the remote branch with an `SE-Claim` trailer for this package. | The caller (the dispatcher, the person's queue) shows who holds it. The holder may have pushed work after the claim, so the tip is not always the claim commit. | Only the error text: the dispatcher needs the fields. |
| C6 | On a refusal, `Claim` leaves the worker as it found it: back on the branch it was on, the local `work/<id>` deleted. On success, the worker is on `work/<id>`. | A refused worker must take the next package from a clean state. A won claim is where the work starts. | Leave the local branch: a later claim of the same package by the same worker would see a stale local branch. |
| C7 | No expiry and no release in this package. | The card asks only for the claim. Release is the branch's delete after the merge (WQ4.2, WQ2.3); a stale claim is the dispatcher's take rule (WQ3.5). Smallest decision. | A time to live in the trailer: needs the clock port and a rule nobody asked for yet. |
| C8 | The hub's claims (DEC-U46) are not used for packages. | DEC-9c rejected the hub key-value and the hub work queue: a claim on one hub is not seen by takers on other machines (F57.d). DEC-U46 makes claims general for resources on one machine; a package is not such a resource. | Mirror the branch claim into a hub claim: two sources of truth that can disagree. |

## Interfaces

There is one way in. There is no CLI command, MCP tool, NATS subject or file of this package.

- **Who calls:** another module, in the same process: the dispatcher's take rule (WQ3.5) when a worker takes a
  package, and the worker's `se` program at the start of a package. The person never calls it directly.
- **Through what:** the Go function
  `push.Claim(vc sio.VersionControl, req ClaimRequest) (Held, error)` in `se/internal/work/push`.
- **Request `ClaimRequest`:** `Package` (the package id, for example `WQ4.1`), `Worker` (the claimer: the worker's
  id from `session/events`, for example `w-12`), `Remote` (for example `origin`), `Base` (the ref the branch starts
  from, for example the dev branch).
- **Answer `Held`:** `Package`, `Branch` (`work/<id>`), `Commit` (the claim commit's id), `Again` (true when the
  worker held it already, C4).
- **Errors:** `*Taken{Package, Branch, By, Commit}` when another holds it; `ErrBadPackage` for an id that is not a
  safe branch name; any other error of the Git port unchanged (a hook's refusal, no network).
- **Way out:** the Git port only (`sio.VersionControl`): `Fetch`, `Log`, `Branch`, `Checkout`, `CheckoutNew`,
  `CommitEmpty`, `PushWithLease`, `BranchDelete`. Through it, the Git host: the branch `refs/heads/work/<id>`.
- **Later users:** WQ4.2 pushes the package to `push.Branch(id)`; the `push/package` request (contracts.cue) is
  WQ4.2's, not this package's.

## Ports and message types

- Uses: `sio.VersionControl` (VC1.1, VC1.2), `*sio.Moved`, `sio.Trailers`.
- Gives: `Claim`, `ClaimRequest`, `Held`, `Taken`, `ErrBadPackage`, `Branch(id)`, the trailer names.
- No message type and no contract row of its own (the card has no `names`).

## Tests

In `se/internal/work/push/claim_test.go`, on the Git fake with a bare fake remote. In memory, no network, no clock.

- T1 a first claim makes `work/<id>` on the remote with one claim commit and both trailers; the worker is on it.
- T2 the card's test: a second claim of the same package by another worker is refused with `*Taken`, `By` names
  the first worker, and the remote's branch is unchanged.
- T3 the host decides, not the last fetch: a released claim (branch deleted on the remote) is taken again,
  although the stale tracking ref still names the old holder.
- T4 the same worker claims again: `Again: true`, no new commit, no push.
- T5 claims of two different packages both pass.
- T6 a hand-made `work/<id>` with no claim trailer: `*Taken` with `By` "".
- T7 a bad id (`a..b`, `x.lock`, `-x`, `a b`, empty): `ErrBadPackage`, no Git call.
- T8 after a refusal the worker is back on its branch and has no local `work/<id>`.
- T9 a holder that pushed work after its claim: `By` still names it (C5).
- T10 a local `work/<id>` that the remote does not hold is not deleted: the claim stops with a plain error.

## Red

The tests ran against a stub `Claim` that answered "not implemented". Failure lines:

- T1, T2, T3, T4, T5, T8, T9: `claim_test.go:<n>: claim WQ4.1 by w-1: claim: not implemented (WQ4.1)` (the
  first claim of each test).
- T6: `claim_test.go:171: want *Taken, got claim: not implemented (WQ4.1)`.
- T7: `claim_test.go:190: id "a..b": want ErrBadPackage, got claim: not implemented (WQ4.1)`, the same for each
  of the ten bad ids.
- T10 passed before the build: the stub's plain error is what T10 wants. It guards that a leftover is not deleted.

## Design output

### For the person

- Built as blessed. A worker claims a package by pushing `work/<id>` with one empty claim commit. A second worker
  is refused and told who holds it. The outcome is reached in the tests, and once by hand against real Git.
- One change from the design input: a stale fetch never refuses a claim. Only the push decides (C4), so a
  package whose branch was deleted can be claimed again at once.
- Risk unchanged: a claim does not expire. A dead worker's package needs its branch deleted (WQ3.5).

### What was built

- `se/internal/work/push/claim.go`: `Claim`, `ClaimRequest`, `Held`, `Taken`, `ErrBadPackage`, `Branch`, and the
  trailer names `SE-Claim` and `SE-Claimer`. It uses only the Git port.
- `se/internal/work/push/claim_test.go`: T1 to T10 on the Git fake, one fake for all workers.
- `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. No door was changed, so this package has no
  `SE_REAL` suite. A throwaway test with real Git ran once (two clones of one bare remote). The second claim gave
  `package WQ4.1 is taken: w-1 holds work/WQ4.1 at faaba2f…`, and a third clone of w-1 got `Again`. The test was
  removed: only doors meet the real world.

### Differences from the design input

- The answer type is `Held`, not `Claim`: Go does not allow a type and a function of one name in one package.
- C4: the early read decides only `Again`. Another holder is found by the push (`Moved`), not by the tracking ref.
  The reason: `Fetch` does not prune, so a deleted branch stays in the tracking refs. T3 now tests this.
- New T10 and its rule: a local `work/<id>` that the remote does not hold stops the claim with a plain error. It
  may hold work, so `Claim` does not delete it.
- `Again` with a local branch: the branch is kept as it is, since it may hold unpushed commits. A missing one is
  made at the remote's tip.

### Findings for later packages

- WQ3.5 (take rule): call `push.Claim` per take; a `*Taken` is "a second take is refused". A stale claim needs a
  rule there (C7).
- WQ4.2: push the package to `push.Branch(id)` with the remote's id as the lease. The claim commit is empty, so
  the merge into dev carries a commit with no change. Squash or keep it is WQ4.2's choice.
- The `vcs` port: `Fetch` does not prune. A caller that reads tracking refs as the remote's truth is wrong after a
  branch delete. This package does not rely on them.
- The port is still named `VersionControl` in `io/git`; DEC-U67 names doors by role (`vcs`). Not renamed here: it
  is not this package's code (a finding, DEC-U52).

## Open

- None. The stale claim (C7) is a point for WQ3.5.
