---
id: VC1.1
title: Git port
group: VC1
kind: port
serves: [IF6.a, DEC28]
in: [MSG1.2, SP10]
where: [se/internal/io/git/]
---
# VC1.1 Git port

## What the package does

It narrows iteration 1's git module to one lean port, `VersionControl`, with one real adapter and one fake. The real
adapter keeps one `git cat-file --batch-command` process for object reads (SP10). Every other call starts a git
process, as before. One contract suite runs on both adapters. A small responder in `se/internal/vc` answers the
messages `vc/read` and `vc/write` over the port.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | The interface `Git` in `se/internal/io/io.go` becomes `VersionControl`. The adapters stay in `io/git`. No second interface stays. | VC1 open point 1: the smallest diff. The brief: narrow, do not keep two. | A new `vc` package for the interface: more moves, same result. |
| B2 | Drop `WorktreeAdd`, `WorktreeRemove`, `LogSince` and `TagTarget`. They have no caller outside the module. | VC1 D2. | Keep them for later. |
| B3 | Keep `Untracked`, `CommitEmpty`, `Unpushed`, `New`, `Push`, `Stash` and `Unstash`. Each has a caller today. | VC1 D2 says `Untracked` has no caller; `land/dev.go` calls it. D1 leaves out calls that land, learn and state use ("Settled inputs"). Callers change only where a call goes away. | D1's list exactly: it breaks callers and has no replacement for them. |
| B4 | `Identity` and `SetIdentity` move to a small door `sio.Identity`, with its real adapter in `io/git` and its fake as part of the git fake. `IO` gets a field `Identity`. | VC1 D4: only `install` calls them. The real adapter stays in `io/git`, because only `io/git` runs git (DEC28, VC1.3). | Keep them on the port. |
| B5 | `Remotes` gives each remote with its URL (`[]Remote`). | The contract example "the remotes" answers the URL of each remote. | Names only, then a second call per URL. |
| B6 | Add `Fetch(remote)`. Declare `PushWithLease(remote, branch, expect)` and the typed error `Moved{Remote, Branch, Now}`. The fake does both. The real `Fetch` runs `git fetch`; the real `PushWithLease` is VC1.2's (it answers "not implemented" until then). | The port's shape belongs here; `vc/write` "the remote moved" is a test of this package. The lease itself and SP10's lease finding belong to VC1.2 (card: `push.go`). | Build the real lease here: it takes VC1.2's card and its open question (merge first or a plain push). |
| B7 | The real adapter keeps one `git cat-file --batch-command` process for the object reads: `Show`, `Files`, and a ref to an id inside the adapter. It starts on the first read. A broken pipe restarts it once per call. `Close` ends it. `Log`, status, branch calls, writes and exchange start a process per call. | SP10's provisional pick, with its numbers: one read is 0.05 ms against 1.8 ms. `git log` stays a process because the kept process is 3.5 times slower for it. | go-git (SP10: slow on large trees, three port calls it cannot do). The kept process for `Log`. |
| B8 | The real adapter is `*Real` (pointer receivers), because it holds the kept process. `git.Real{...}` literals become `&git.Real{...}`. `Close` is a method of `*Real`, not of the port. `se` main closes it when it stops. | A value copy must not start a second process. Closing is the owner's job, not an element's. | `Close` on the port: every element could close the shared process. |
| B9 | The responder of `vc/read` and `vc/write` is `vc.Serve(port, ask []byte)` in `se/internal/vc`. It decodes the ask with `msg.Decode`, checks `assume`, calls the port and answers an `item`, an `answer` or a `*msg.Refusal`. | The contract tests of VC1.1 are responder tests on these two names. The door stays free of messages. `se/internal/vc` is the element's package (VC1.4 builds there too). No hub exists yet (HUB1.2), so the bytes are the entry point. | The responder inside `io/git`: a door would know the message types. |

## Ports and message types

- Port: `sio.VersionControl` (record, read, branch, combine, exchange) and `sio.Identity`.
- Messages: `request` (the ask), `item` (the answer of `vc/read`), `answer` (the answer of `vc/write`), refusal (Q5).

## Tests

Contract suite of the port (`se/internal/io/git/contract_test.go`, on the fake always, on the real adapter with
`SE_REAL=1`, local repositories only):

- G1 the old cases still pass on the narrowed port; the cases of dropped calls go.
- G2 `remotes` gives the name and the URL of each remote.
- G3 `fetch` brings a commit of the remote into `refs/remotes/<remote>/<branch>`.
- G4 freshness: a commit made outside the adapter is seen at once by `Show` and `Files` after an earlier read.
- G5 `Show` of a path that is not there gives `ErrNotFound`, after an earlier read too.

Real adapter only (`kept_test.go`, `SE_REAL=1`):

- K1 the first read starts one kept process; more reads use the same one.
- K2 a killed kept process is restarted once, and the read still answers.
- K3 `Close` ends the kept process; a read after `Close` starts a new one.

Identity door (`TestFakeIdentity`, `TestRealIdentity`): the old cases, now on `sio.Identity`.

Responder (`se/internal/vc/serve_test.go`, on the fake, with the kit):

- V1 `vc/read` example "the remotes": an item whose `fields.remotes` names origin and its URL; the answer passes
  `kit.Sends`.
- V2 `vc/read` refuses a newer major version (`kit.Newer`, `kit.Refused`).
- V3 `vc/write` example "merge WP-12 onto main": an answer whose text is the merge commit; main holds wp-12.
- V4 `vc/write` error "the remote moved": a refusal with the cause, expectation, remedy and detail of the case;
  the remote is unchanged.
- V5 `vc/write` refuses a newer major version.
- V6 an ask outside `assume` (an unknown op; a push without `expect`) is refused.

## Red

The tests ran first against the narrowed port with stubs: the new real and fake calls answered "not implemented",
the real module had no kept process, and `vc.Serve` answered nothing. Each test failed for its own reason:

- G2 `remotes` (fake and real): `contract_test.go:362: [] not implemented`.
- G3 `fetch` (fake and real): `contract_test.go:385: not implemented`.
- K1 `TestKeptStartsOnFirstRead`: `no kept process after the first read`.
- K2 `TestKeptRestartsOnceWhenItsPipeBreaks`: `os: process not initialized` (no process to kill).
- K3 `TestKeptEndsOnClose`: `a read after Close: 0`.
- V1 `TestReadTheRemotes`: `vc/read answers an item (guarantee #Item), got <nil>`.
- V2 and V5 `TestNewerIsRefused`: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- V3 `TestWriteMergeWP12OntoMain`: `vc/write answers an answer (guarantee #Answer), got <nil>`.
- V4 `TestWriteRefusesTheRemoteMoved`: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- V6 `TestOutsideAssumeIsRefused`: `vc/read map[op:blame] passed` (one line per ask).

G4 (freshness) and G5 (a missing file) passed before the build: the process per call already gave both. They
guard the kept process, which could serve stale answers or lose `ErrNotFound`. The checkout case and the
`ErrNoRepo` lines for `Show` and `Files` were added during the build, after the kept process was in.

## Design output

**Built.**

- `se/internal/io/io.go`: the port `VersionControl` in five groups, `Remote`, the typed error `Moved`, and the door
  `Identity`. `IO` has the field `Identity`. The interface `Git` is gone.
- `se/internal/io/git/kept.go`: the kept `git cat-file --batch-command` process, ported from the SP10 bench. It
  serves `Show`, `Files` and the commit id after a write. It starts on the first read, restarts once on a broken
  pipe, and ends on `Close`. A folder with no repository gives `ErrNoRepo`, as before.
- `se/internal/io/git/real.go`: `*Real` with pointer receivers; `Remotes` with URLs, `Fetch`, `CheckoutNew`;
  `RealIdentity` for the identity door. `PushWithLease` answers "not implemented" (VC1.2).
- `se/internal/io/git/fake.go`: `Remotes` with URLs, `Fetch`, `PushWithLease` with `Moved`. The four dropped calls
  are gone from both adapters.
- `se/internal/io/git/contract_test.go`, `kept_test.go`: G1 to G5 and K1 to K3. The cases of the dropped calls are
  gone.
- `se/internal/vc/serve.go`, `serve_test.go`: the responder of `vc/read` and `vc/write`, V1 to V6, and two kit
  fixtures: `item/the-remotes.yaml`, `answer/merge-wp-12-onto-main.yaml`.
- Callers: `sio.Git` became `sio.VersionControl`; `install` uses `x.Identity`; `se` and `runme` main build one
  `*git.Real` per repository and close each one when SE stops.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. With `SE_REAL=1` all suites pass, the git door also
with `-race`. No `cat-file` process stays after the tests.

**Differences from the design input.**

- D1 lists fewer calls than SE uses. `CommitEmpty`, `Untracked`, `Unpushed`, `New`, `Push`, `Stash` and `Unstash`
  stay, because they have callers. D2 is wrong about `Untracked`: `land/dev.go` calls it.
- D3 (the lease) is declared, and the fake does it. The real lease is VC1.2's.
- `CheckoutNew` is new on the real adapter. D1 names it, and the fake had it.
- The responder is in `se/internal/vc`, not in `io/git`, so the door stays free of messages.

**Findings for later packages.**

- VC1.2: build `PushWithLease` on `*Real` in `push.go` and add a lease case to the contract suite. The fake refuses
  when the remote's branch is not at `expect`. It then pushes as a plain push does, so it does not model SP10's
  finding that a lease push is a force push. The fake's `Push` also overwrites the remote's branch without a
  fast-forward check.
- VC1.3: the git calls are in `io/git` only. `RealIdentity` runs git there too.
- IT1.1: `Show` and `Files` go through the kept process. A caller that reads many files gets SP10's speed with no
  change. `Log` is still a process per call.
- HUB1.2: `vc.Serve(port, bytes)` is the entry point a hub binding can call. It decodes and checks the ask itself.
- Every `*git.Real` keeps a process after its first read. A test that builds many of them should close each one,
  as `real(t, ...)` does in the git suite. `tests/real_test.go` does not close them. They end when the test
  process ends.

## Open

1. **Calls D1 leaves out.** Provisional decision: keep each call that has a caller (B3). Question for the person:
   should VC2 or a later package remove `CommitEmpty`, `Unpushed` and `Untracked` from their callers, as D1 wants?
2. **The real lease waits for VC1.2.** Provisional decision: the port declares `PushWithLease` and `Moved`, the
   fake does them, the real adapter answers "not implemented". The real suite has no lease case yet. Question:
   is this split right, or should the port shape and the lease be one package?
3. **`vc/write` init.** The contract lists `init`. With a repository there, the responder gives the case's refusal.
   Without one, it refuses "init is not built yet", because the port's `New` makes a repository in a folder below,
   not here. Question: does VC1.4 own init?
4. **SHA-256 repositories.** The kept process reads tree entries with 20-byte ids. A SHA-256 repository gives an
   error in `Files`. Question: does SE need SHA-256 repositories?
5. **The asks name no remote.** The responder pushes to and fetches from `origin`. Question: should the asks take a
   remote, or should the default branch's remote count?
6. **Item fields of `vc/read`.** The contract fixes only `remotes`. The responder chose `log`, `files`, `changed`
   and, for `show`, `ref` and `path` with the file in the body. The path of the item is `git:<op> <ref>`. These are
   not in `contracts.cue`.
7. **The reference machine.** SP10 asks to run its bench there before VC1.1 merges. That was not possible at night.
