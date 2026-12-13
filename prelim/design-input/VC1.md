---
id: VC1
title: The version control port
status: preliminary
element: Version control
serves: [IF6.a, Q17, DEC28]
in: [MSG1]
review: SE agent
---
# VC1 The version control port

## Bottom line

Today's git module is already the only code that runs git, but its interface has 28 calls, 6 of them unused
outside it, and no push with a lease. This package narrows it to a lean version control port that every element
uses, adds fetch and push with a lease (needed by workers pushing to dev, WQ4), and keeps the real and fake
adapters on one contract suite.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The port has five groups and nothing else: **record** (`Commit(msg, trailers, paths)`), **read** (`Log`, `Show`, `Files`, `Changed`), **branch** (`Branch`, `Branches`, `Checkout`, `CheckoutNew`, `DefaultBranch`, `BranchDelete`), **combine** (`Merge`, `FastForward`), **exchange** (`Fetch`, `PushWithLease`, `Tag`, `Tags`) | A lean interface: elements say what, never how (the person; DEC28) | Keep all 28 calls: every element can reach git details |
| D2 | Drop from the port: `Untracked`, `WorktreeAdd`, `WorktreeRemove`, `LogSince`, `TagTarget` (no caller outside the module). `Remotes` stays: Installation finds components on the clone's remotes (DEC-U11); `Stash` and `Unstash` stay only until VC2 removes their one caller | No caller, no call (Rules pull their weight) | Keep them "for later" |
| D3 | `PushWithLease(remote, branch, expected)` runs `git push --force-with-lease=<branch>:<expected>` only when `expected` is the remote branch's last fetched id, and otherwise a plain push; a refused push returns a typed error `Moved{Remote, Branch, Now}` | Git's push is the lock for workers (DEC26); the caller must tell "moved" from "failed" | A plain push and parse git's English output |
| D4 | `Identity` and `SetIdentity` move to Installation's own door (they are set once at install) | Only `install` calls them | Keep them on the port |

## Open points

1. **Name of the port package.** Problem: `io/git` holds the adapter; the port could live in `io` (as today) or in
   a new `vc` package. Risk: low. Confidence: medium. Proposal: keep the interface in `se/internal/io` as
   `VersionControl`, keep the adapter in `io/git`; no new package, smallest diff.
2. **jj colocation.** Problem: UN1 puts jj beside Git; the adapter must not trip over jj's refs. Risk: low.
   Proposal: SP3 says whether anything is needed; the contract suite gets one case with a colocated repository.

## What this package covers

Declared: the `VersionControl` port, `Moved` error. Reused: the existing `io/git` real adapter and fake, and their
contract suite (C9).

## Settled inputs

- Version control owns the one Git port; no other element calls Git (5.5, DEC28).
- Today's callers: land (commit, log, files, changed, branch, default branch, stash, push, checkout, merge,
  fast-forward, tags), state (commit, log, changed, new), learn (log, branch, branch delete, branches, unpushed,
  new), testsel (log, files, changed), install (identity).
- DEC26: workers push to dev with a lease.

## Story

A worker's `se` merges dev into its branch, runs the checks and calls `PushWithLease("origin", "dev", id)`. Another
worker pushed first, so the port returns `Moved`; the worker fetches, merges and retests, then pushes again.

## Example

```go
err := vc.PushWithLease("origin", "dev", lastSeen)
var moved *sio.Moved
if errors.As(err, &moved) { /* fetch, merge, retest */ }
```

## Goals and non-goals

- G1: every element compiles against the narrowed port; a search of the code finds no `exec.Command("git"` outside
  the adapter and no call of a removed method.
- G2: the contract suite passes on the real and the fake adapter, including fetch and push with a lease.
- G3: a push with a stale lease returns `Moved` with the remote's new id; the remote is unchanged.
- Non-goals: checkpoints (VC2); the worker's push flow (WQ4).

## How

Edit `se/internal/io/io.go` (interface), `se/internal/io/git/real.go`, `fake.go` and the suite; move identity to
`se/internal/install`. Callers change only where they used a removed call.

## Test plan

- G1: `go vet ./...` and a test that greps the source tree for git calls outside `io/git`.
- G2, G3: the contract suite gains fetch, push with a lease (accepted and moved) against a bare remote, run on both
  adapters.

## Builds on

- **quack5 src/modules/git (door plus FakeRepo), spec/design_output/doors.md "the git door carries writes".** The git door with its fake and contract tests.
- **se1 internal/io (git port, 28 methods).** Compare method lists; keep the smaller one.

## Sources

DEC-4b, DEC26, DEC28, IF6.a, Q17, `se/internal/io/io.go` (Git interface), `se/internal/io/git/`.
