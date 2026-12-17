---
id: VC1.2
title: Push with lease
group: VC1
kind: feature
serves: [IF6.a]
in: [VC1.1]
where: [se/internal/io/git/push.go]
---
# VC1.2 Push with lease

## What the package does

It builds `PushWithLease(remote, branch, expect)` on the real Git adapter. The push goes through only when the
remote's branch is at `expect` and the local branch holds `expect`. A stale lease gives the typed error `Moved`
with the remote's id now. The remote stays unchanged. The fake does the same, and one contract suite runs on both.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | Before the push, the adapter checks that `expect` is in the local branch (`git merge-base --is-ancestor`). When it is not, it refuses with `ErrNotMerged` and does not push. An empty `expect` (a new branch) skips the check. | SP10's finding: `--force-with-lease` with a matching lease is a force push. It overwrites the commit at `expect` when the caller did not merge it. The scratch run in this package showed it again. | Trust the caller to merge first: one missed merge loses another worker's commit. |
| L2 | Then one push: `git push --porcelain --force-with-lease=refs/heads/<b>:<expect> <remote> <b>:refs/heads/<b>`. | The lease makes the check and the update one step on the remote, so a push by another worker between them is refused. After L1 the push is always a fast-forward. | A plain push (VC1 D3 "otherwise a plain push"): it refuses a moved remote too, but it does not hold the lease, so a caller's `expect` would mean nothing. A `ls-remote` check and then a plain push: a race. |
| L3 | The adapter reads the `--porcelain` lines, not git's English text. A line `!` with `[rejected]` (`stale info`, `fetch first`, `non-fast-forward`) is `Moved`. `[remote rejected]` (a hook) is a plain error with the remote's reason. | Porcelain is git's stable machine format. Neither refusal is typed (SP10). | Match the English of stderr: it changes with the git version and the locale. |
| L4 | `Moved.Now` comes from `git ls-remote <remote> refs/heads/<b>` after the refusal; "" when the branch is gone. | The refused push does not tell the id. The caller needs it for its next lease. | A fetch: it changes the caller's refs as a side effect. |
| L5 | `ErrNotMerged` is a new sentinel in `se/internal/io` (wrapped with the branch and the id). It is not `Moved`. | The remote did not move; the caller's flow is wrong. The remedy is the same (fetch, merge, retest), but the cause is not. | Answer `Moved` with `Now == expect`: a lie about the remote. |
| L6 | The fake's `Push` refuses a push that is not a fast-forward, with git's text, and leaves the remote unchanged. The fake's `PushWithLease` does L1 and L5. | The brief and VC1.1's finding: the fake must agree with the real adapter. Today the fake's `Push` overwrites. | Keep the fake loose: a caller's test could pass on the fake and lose a commit on the real one. |
| L7 | The plain `Push` keeps its plain error (C26: the remote's reason, unchanged). It does not answer `Moved`. | Its callers show the reason to the person. A typed answer is the job of the lease push. | Map a plain push's refusal to `Moved` too: it changes the text that C26 keeps unchanged. |

## Ports and message types

- Port: `sio.VersionControl.PushWithLease`, the error `*sio.Moved`, the new sentinel `sio.ErrNotMerged`.
- Messages: none new. `vc/write` op `push` (VC1.1) calls the port; its refusal "the remote moved" stays as it is.

## Tests

Contract suite (`se/internal/io/git/contract_test.go`), on the fake always and on the real adapter with `SE_REAL=1`.
Local bare repositories only. The rig gets `elsewhere(remote, branch, message)`: another worker's commit on the
remote's branch.

- P1 a lease that holds: the remote takes the branch, and `refs/remotes/<remote>/<branch>` moves.
- P2 a stale lease (the card's test): `Moved` with the remote's new id; the remote is unchanged.
- P3 a lease that matches, but the local branch does not hold it (SP10): `ErrNotMerged`, not `Moved`; the other
  worker's commit stays on the remote.
- P4 after a fetch and a merge, the same push goes through.
- P5 a new branch with an empty lease is made; a second empty lease on it gives `Moved`.
- P6 a hook that refuses: a plain error with the remote's reason, not `Moved`.
- P7 a plain push that is not a fast-forward is refused, and the remote is unchanged (fake fix, L6).

## Red

The tests ran before the build. The real `PushWithLease` answered "not implemented", nothing returned
`ErrNotMerged`, and the fake's `Push` had no fast-forward check. Each failure has its own reason:

- Fake P3: `contract_test.go:476: the lease matched but main does not hold it: want ErrNotMerged, got <nil>` and
  `contract_test.go:479: another worker's commit is gone from the remote: ["mine" "start"]`. This is SP10's finding,
  seen in the fake: it forced the push.
- Fake P7: `contract_test.go:538: a push that is not a fast-forward passed`.
- Real P1, P4, P5: `git.push with lease: not implemented (VC1.2)`.
- Real P2: `want *Moved, got git.push with lease: not implemented (VC1.2)`.
- Real P3: `want ErrNotMerged, got git.push with lease: not implemented (VC1.2)`.
- Real P6: `got git.push with lease: not implemented (VC1.2)`.

Passed before the build, and why: fake P1, P2, P4, P5 and P6 (VC1.1's fake already checked the lease); real P7 (git
itself refuses a push that is not a fast-forward). P7 guards the fake fix; P2 and P6 guard the fake's types.

## Design output

**Built.**

- `se/internal/io/git/push.go`: `Push` (moved from `real.go`, unchanged) and `PushWithLease` on `*Real`. It checks
  `merge-base --is-ancestor <expect> refs/heads/<branch>`, then runs one
  `push --porcelain --force-with-lease=refs/heads/<b>:<expect>`. A porcelain line `!` with `[rejected]` becomes
  `*sio.Moved`, with `Now` from `ls-remote`. Every other failure is git's error, unchanged.
- `se/internal/io/io.go`: the sentinel `ErrNotMerged`; the doc of `PushWithLease` names it and the empty lease.
- `se/internal/io/git/fake.go`: `Push` refuses a push that is not a fast-forward, with git's text, and leaves the
  remote unchanged. `PushWithLease` refuses with `ErrNotMerged` as the real module does, and answers "up to date"
  as git does.
- `se/internal/io/git/contract_test.go`: the rig's `elsewhere` (another worker's push: a clone of the bare remote
  for the real suite, a commit on the bare side for the fake) and P1 to P7. One suite runs on both adapters.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. With `SE_REAL=1` all suites pass, the git door also with
`-race`. No `cat-file` process stays after the tests.

**Differences from the design input.**

- VC1 D3 says "a lease when `expect` is the last fetched id, otherwise a plain push". The adapter always uses the
  lease, with the merge check before it (L1, L2). A plain push would make `expect` meaningless to the caller.
- The design input has no `ErrNotMerged`. SP10's finding needs a refusal that is not `Moved` (L5).
- During the build P5 failed on the real adapter once: `want *Moved at 131b94f…, got <nil>`. Git answers "up to
  date" and does not look at the lease when there is nothing to send. The fake now does the same, and P5 tests it.

**Findings for later packages.**

- WQ4 (the worker's push): on `Moved` or `ErrNotMerged`, fetch, merge `<remote>/<branch>` into the branch, retest,
  and push again with the new remote id as the lease. `Moved.Now` is that id; `refs/remotes/<remote>/<branch>` is
  not updated by a refused push, so fetch before the merge.
- The fake's `Push` now refuses a push that is not a fast-forward. `land`, `state` and `learn` tests still pass, so
  no caller relied on the old overwrite.
- `vc/write` op `push`: `ErrNotMerged` reaches the asker as the generic "push failed: …" refusal. Its text holds the
  remedy, but the refusal has no own cause and remedy fields.
- A push with nothing to send passes whatever the lease. A caller must not read "no error" as "my lease held".

## Open

1. **ErrNotMerged in `vc/write`.** Provisional decision: the responder gives the generic "push failed" refusal.
   Question for the person: should `contracts.cue` get an error case "the branch is not merged" for `vc/write`, with
   the remedy "fetch, merge, retest"? I did not change the contracts (brief).
2. **Plain `Push` stays untyped (L7).** Provisional decision: its refusal keeps git's text (C26). Question: should
   `land`'s push to main also take a lease, so that it gets `Moved` too? That is WQ4's or VC2.3's choice.
3. **IF6.a's sentence is wider than this package.** The verification sentence names GitHub, ETags and issues. This
   package covers only the Git facet: the push with a lease against a local bare remote. The GitHub facets belong to
   VC3.1 and later. No test here runs against GitHub (no network).
4. **Locale.** The porcelain status words (`[rejected]`, `[remote rejected]`) are not translated by git today. The
   real suite runs with the machine's locale. Question: should `Real` set `LC_ALL=C` for every git call, to be sure?
