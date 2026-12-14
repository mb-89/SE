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

**Bottom line.** A worker claims a package by pushing a new branch `work/<package>` with one empty claim commit.
The Git host takes the first push and refuses every later one, so exactly one worker holds a package, on any
machine. The second claimer gets a typed refusal that names the holder. No hub, no file, no new message.

**For the person:**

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
| C4 | Before the push, `Claim` fetches the remote. When `work/<id>` is there already and its claim commit names the same worker, `Claim` answers the claim again (`Again: true`) with no new commit and no push. When it names another worker, or has no claim trailer, it answers `*Taken`. | A worker that restarts after a crash must get its own package back, not a refusal. The early read also saves a commit and a push in the common refused case. The push in C3 stays the only decision. | Refuse the same worker too: a crash then strands the package. Skip the early read: the retry case needs it. |
| C5 | `*Taken` has `Package`, `Branch`, `By` (the claimer, "" when unknown) and `Commit` (the remote's tip). `By` comes from the newest commit on the remote branch with an `SE-Claim` trailer for this package. | The caller (the dispatcher, the person's queue) shows who holds it. The holder may have pushed work after the claim, so the tip is not always the claim commit. | Only the error text: the dispatcher needs the fields. |
| C6 | On a refusal, `Claim` leaves the worker as it found it: back on the branch it was on, the local `work/<id>` deleted. On success, the worker is on `work/<id>`. | A refused worker must take the next package from a clean state. A won claim is where the work starts. | Leave the local branch: a later claim of the same package by the same worker would see a stale local branch. |
| C7 | No expiry and no release in this package. | The card asks only for the claim. Release is the branch's delete after the merge (WQ4.2, WQ2.3); a stale claim is the dispatcher's take rule (WQ3.5). Smallest decision. | A time to live in the trailer: needs the clock port and a rule nobody asked for yet. |
| C8 | The hub's claims (DEC-U46) are not used for packages. | DEC-9c rejected the hub key-value and the hub work queue: a claim on one hub is not seen by takers on other machines (F57.d). DEC-U46 makes claims general for resources on one machine; a package is not such a resource. | Mirror the branch claim into a hub claim: two sources of truth that can disagree. |

## Interfaces

There is one way in. There is no CLI command, MCP tool, NATS subject or file of this package.

- **Who calls:** another module, in the same process: the dispatcher's take rule (WQ3.5) when a worker takes a
  package, and the worker's `se` program at the start of a package. The person never calls it directly.
- **Through what:** the Go function
  `push.Claim(vc sio.VersionControl, req ClaimRequest) (Claim, error)` in `se/internal/work/push`.
- **Request `ClaimRequest`:** `Package` (the package id, for example `WQ4.1`), `Worker` (the claimer: the worker's
  id from `session/events`, for example `w-12`), `Remote` (for example `origin`), `Base` (the ref the branch starts
  from, for example the dev branch).
- **Answer `Claim`:** `Package`, `Branch` (`work/<id>`), `Commit` (the claim commit's id), `Again` (true when the
  worker held it already, C4).
- **Errors:** `*Taken{Package, Branch, By, Commit}` when another holds it; `ErrBadPackage` for an id that is not a
  safe branch name; any other error of the Git port unchanged (a hook's refusal, no network).
- **Way out:** the Git port only (`sio.VersionControl`): `Fetch`, `Log`, `Branch`, `Checkout`, `CheckoutNew`,
  `CommitEmpty`, `PushWithLease`, `BranchDelete`. Through it, the Git host: the branch `refs/heads/work/<id>`.
- **Later users:** WQ4.2 pushes the package to `push.Branch(id)`; the `push/package` request (contracts.cue) is
  WQ4.2's, not this package's.

## Ports and message types

- Uses: `sio.VersionControl` (VC1.1, VC1.2), `*sio.Moved`, `sio.Trailers`.
- Gives: `Claim`, `ClaimRequest`, `Taken`, `ErrBadPackage`, `Branch(id)`.
- No message type and no contract row of its own (the card has no `names`).

## Tests

In `se/internal/work/push/claim_test.go`, on the Git fake with a bare fake remote. In memory, no network, no clock.

- T1 a first claim makes `work/<id>` on the remote with one claim commit and both trailers; the worker is on it.
- T2 the card's test: a second claim of the same package by another worker is refused with `*Taken`, `By` names
  the first worker, and the remote's branch is unchanged.
- T3 the race: both workers prepare the claim, the first push wins; the second (past the early read) gets
  `*Taken` from `Moved`, not a plain error.
- T4 the same worker claims again: `Again: true`, no new commit, no push.
- T5 claims of two different packages both pass.
- T6 a hand-made `work/<id>` with no claim trailer: `*Taken` with `By` "".
- T7 a bad id (`a..b`, `x.lock`, `-x`, `a b`, empty): `ErrBadPackage`, no Git call.
- T8 after a refusal the worker is back on its branch and has no local `work/<id>`.
- T9 a holder that pushed work after its claim: `By` still names it (C5).

## Open

- None for now. The stale claim (C7) is a point for WQ3.5.
