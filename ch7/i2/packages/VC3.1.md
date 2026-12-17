---
id: VC3.1
title: Issues through the host port
group: VC3
kind: port
serves: [IF6.b, DEC18]
in: [VC1.1, SP4]
where: [se/internal/io/forge/issues.go, se/internal/issues/once.go, se/internal/vc/issues.go]
estimate_min: 180
---
# VC3.1 Issues through the host port

## For the person

You bless these points. Everything after this list is technical and mine to decide.

1. **What SE gets:** one port through which SE's elements read and write GitHub issues. Work (the dispatcher) and
   Learn (field reports) call it with the message `host/issues`. It works only on the repository of the project's
   `origin` remote. A repeated read of an unchanged issue or list costs no rate (SP4).
2. **A write replaces the issue body, once.** SE reads the issue again just before it writes. If the issue changed
   since SE last read it, the write is refused with "read it again, merge, write". Rejected: a write as a new
   comment. Consequence: the contract example "field report on the package issue" replaces the whole body, so
   Learn (LN1) must send the body with its report added.
3. **Size:** a body above 65,536 characters is refused before it is sent (DEC-U43 size rule), although GitHub takes
   262,144 (SP4). Rejected: GitHub's real limit; it would hide a package that is too big.
4. **Token:** SE takes the GitHub token from `GH_TOKEN`, else `GITHUB_TOKEN`. With neither, every call is refused and
   says how to set one. Rejected: a token in a settings file (it can reach Git), and the `gh` program (one more
   install).
5. **No test writes to GitHub** (DEC-U40). One fake GitHub in memory serves the fake port and the real port's HTTP
   code. One read-only probe reads this repository's issues with `SE_REAL=1`. Risk: the first real write happens in
   real use.
6. **Not in this package: labels and comments.** The contract lets `host/issues` read and write only the body. The
   cockpit's state labels (CP1) need a contract change; I name it under "Open", for IS1.1 or WQ2.

## Changes at bless

The person blessed this design input with no change text, and with the naming rule DEC-U67: the door is the forge
door, `se/internal/io/forge/`, never `io/github`. IS1.1 built that door first (type `forge.Real`, port
`issues.Host`, fake `issues.Fake`). This package adds its calls to the same door; there is one forge door, not two.

## Bottom line

A new door `se/internal/io/forge` with the port `sio.Issues` (get, list, write), its real adapter on GitHub's REST
API and its fake. One contract suite runs on the fake, and on the real adapter against the fake's HTTP side. The
element Version control answers `host/issues` over the port, as it answers `vc/read` and `vc/write` (VC1.1). Reads
are conditional (ETag, no local HTTP cache). A write reads again first and is refused if the issue changed.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The port `sio.Issues` in `se/internal/io/io.go`: `Get(n)`, `List()`, `Write(n, body)`. The adapters `Real` and `Fake` are in `se/internal/io/forge/`, the HTTP code in `issues.go` (card). | Same shape as VC1.1: the contract in `io.go`, the module below it, one suite on both (C9). | One port for issues and pull requests now: VC3.2 adds pull requests to the same door. |
| D2 | The repository comes from the URL of the `origin` remote, through `VersionControl.Remotes` (VC1.1). `issues.RepoOf(url)` accepts `https://github.com/o/r[.git]`, `git@github.com:o/r.git` and the session proxy's form `http://…/git/o/r`. Any other host is refused. | One truth for "which repository": the clone. It also keeps tests and agents on the repository they cloned (SB1 finding). | A setting `host.repo`: a second place that can disagree with the clone. |
| D3 | The token comes from `GH_TOKEN`, else `GITHUB_TOKEN`, read once when the adapter is made. It goes only to the API base. No token: each call is refused with cause, expectation and remedy. | Both names are the common ones; cloud sessions set them. | The token in `se.toml` or the state folder: it can reach Git. Running `gh auth token`: a program dependency. |
| D4 | Every read sends `If-None-Match` with the ETag of the last read of the same thing. The adapter keeps the ETags and the last answers in memory. A 304 gives the kept answer and costs nothing. `http.Client` has no cache; the adapter ignores `Cache-Control: max-age=60`. A weak and a strong ETag of the same value both match. | SP4 findings 1, 4 and 6. | The client's HTTP cache: it can serve a 60-second-old list. |
| D5 | `List()` gives the open and closed issues with the label `se:package`. The first call reads all pages (`per_page=100`). Each later call sends SP4's head probe (`sort=updated&direction=desc&per_page=1` with `If-None-Match`). On 304 it gives the kept list; on 200, one `since=` read of the changed issues, merged into the kept list. | SP4: 0 points with nothing changed, 2 with a change. The label keeps pull requests out (CP1 protocol). | A full listing at each poll (5 points for 500). The events API (it lags minutes). |
| D6 | Write once: `Write(n, body)` reads issue `n` again with the ETag of SE's last read of it. On 304 it sends the `PATCH`. On 200 it refuses with the typed error `Changed{Number}` and writes nothing. With no earlier read, the read just before the write is the first, and the write goes on. | GitHub has no `If-Match` on issues (SP4 finding 7). The window is one round trip. The contract's write has no "hash I read" field, so the port keeps it. | Write blind. A refusal with no earlier read: the contract example writes with no read before it. |
| D7 | A body above 65,536 characters (Unicode characters, not bytes) is refused before any request, with `ErrTooLong`. | DEC-U43 size rule. GitHub cuts above 262,144 silently (SP4 finding 2), so a check before the write is the only check. | 262,144: it allows packages DEC-U43 calls too big. |
| D8 | Errors: 404 is `ErrNotFound`; 401 is refused "the token was refused"; 403 or 429 with `Retry-After` or `X-RateLimit-Remaining: 0` is the typed error `Limited{Reset}`, with the time from the header. The port reads no clock. | Q5 refusals need a cause and a remedy; the caller decides when to ask again. | A retry loop in the door: it would need the clock and hide the limit. |
| D9 | The answer of `host/issues` is an `item` per issue: `path` `issues/<n>`, `template` `issue`, `hash` the SHA-256 of the body in hex, `fields` {number, title, state, labels, blocked_by, updated_at, author, app}, `body` the raw body. `read` with no number gives one item per package issue. | The hash is the cockpit's `body_sha256` (CP1 D7), so a worker can check a bless against this answer. | The ETag as the hash: it changes with a label or a comment. |
| D10 | The responder is `vc.ServeIssues(port, ask []byte)` in `se/internal/vc/issues.go`. It decodes, checks `assume`, calls the port and answers items or a `*msg.Refusal`. | The contract names `vc` as the answerer of `host/issues`. Same entry shape as `vc.Serve` (VC1.1 B9) for the hub binding. | A second element for the host: the contract has none. |
| D11 | The fake is a GitHub in memory: issues, labels, the dependency summary, ETags (weak on 200, strong on 304) and a rate counter (200 costs 1, 304 costs 0). It is the fake adapter, and its `Handler()` is the HTTP side for the real adapter's tests (`httptest`, loopback only). | One fake for both runs of the suite: "the fake passes the same suite" (card). | A second, HTTP-only stand-in: two fakes that can disagree. |
| D12 | No test writes to GitHub. The real probe (`SE_REAL=1` and a token) reads the list of SE's own repository twice: the second answer is a 304 and `X-RateLimit-Used` does not move. | DEC-U40. SP4 proved the write side on the sandbox. | A write probe on `mb-89/se-sandbox`: SP4's bless allowed it for the spike only. |

## Interfaces

**In: the message `host/issues`** (contract `contracts.cue`).

- Who calls: the element Work (port `work.issues`: the dispatcher, WQ2) and the element Learn (port `learn.issues`:
  `notes/collect` writes the field report). An agent or a person does not call it directly.
- Through: the hub. The `vc` instance answers on its port `vc.issues`; the subject is `se.<workspace>.host.issues`
  (HUB1.2). Until the hub runs `vc` (HUB1.4), the entry is the Go function `vc.ServeIssues(port, ask []byte)`.
- Request: `{type: request, kind: host/issues, v: 1, args: {op: read | write, number?: int > 0, body?: string},
  actor, session}`. `write` needs `number` and `body`; `read` takes no `body`.
- Answer: one `item` per issue (D9). A write answers the issue as it is after the write.
- Refusal (Q5): `{cause, expectation, remedy, detail}`. Causes: outside `assume`; a newer major version; "issue
  <n> changed since it was read" (detail: number); "the body is longer than 65,536 characters" (detail: length);
  "no GitHub token"; "the token was refused"; "the rate limit is used up" (detail: reset); "no issue <n>"; "the
  remote origin is not on GitHub".

**In: the Go port `sio.Issues`.** For a door test and a later module that holds the port: `Get(n int) (Issue,
error)`, `List() ([]Issue, error)`, `Write(n int, body string) (Issue, error)`. `Issue` has `Number`, `Title`,
`State`, `Labels`, `BlockedBy`, `Updated`, `Author`, `App`, `Body`, and `Fresh` (false when the answer came from a
304).

**Out: GitHub's REST API** (`https://api.github.com`, only from `se/internal/io/forge`).

- `GET /repos/{o}/{r}/issues/{n}`, `GET /repos/{o}/{r}/issues?labels=se:package&state=all&sort=updated&direction=desc&per_page=1|100[&since=…][&page=…]`, `PATCH /repos/{o}/{r}/issues/{n}` with `{"body": …}`.
- Request headers: `Authorization: Bearer <token>`, `Accept: application/vnd.github+json`, `X-GitHub-Api-Version:
  2022-11-28`, `If-None-Match` on reads.
- Answer headers read: `ETag`, `Link` (next page), `X-RateLimit-Used`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`,
  `Retry-After`.

**Out: the Git port.** `VersionControl.Remotes()` once, for the URL of `origin` (D2).

**Environment:** `GH_TOKEN`, `GITHUB_TOKEN` (D3). `SE_REAL=1` turns on the real probe.

## Tests

Contract suite, `se/internal/io/forge/contract_test.go`. Each row runs on the fake, and on the real adapter against
`httptest` with the fake's handler.

- H1 `Get` gives the protocol fields of an issue: number, title, state, labels, blocked_by, updated, author, app,
  body.
- H2 a second `Get` of an unchanged issue sends `If-None-Match`, gives `Fresh` false, and the rate count does not
  move (the card's test).
- H3 a weak and a strong ETag of the same value both give 304.
- H4 `List` of 250 package issues and 3 pull requests: all 250 issues, no pull request. A second `List` with no change
  costs 1 call and 0 points. After one change: 2 calls, 1 point, and the list holds the change.
- H5 write once: `Get`, then `Write` sets the body. After an outside change, `Write` gives `Changed` and the body is
  unchanged.
- H6 `Write` with no earlier read reads, then writes.
- H7 65,536 two-byte characters are written; 65,537 ASCII characters give `ErrTooLong` and no request.
- H8 a missing issue gives `ErrNotFound`; a 401 gives "the token was refused"; a 403 with `X-RateLimit-Remaining: 0`
  gives `Limited` with the reset of the header.
- H9 real adapter only: the handler answers `Cache-Control: max-age=60`; an outside change right after a read shows
  in the next read.
- H10 real adapter only: no token gives a refusal and sends nothing; the token goes to the API base only.
- H11 `RepoOf` reads the three URL forms of D2 and refuses another host.

Real probe, `se/internal/io/forge/real_test.go`, with `SE_REAL=1` and a token: R1 two reads of the list of SE's own
repository; the second is a 304 and `X-RateLimit-Used` does not move. No write.

Responder, `se/internal/vc/issues_test.go`, on the fake, with the kit:

- V7 example "the field report on the package issue": an item `issues/12`, template `issue`, the hash of the new
  body, the body "field report of WP-12".
- V8 a newer major version is refused, and nothing is written.
- V9 outside `assume` is refused (op `close`, number 0, a write with no body); a changed issue gives the Q5
  refusal of D6.
- V10 `read` with no number gives one item per package issue.
- V11 a new port between two asks gives the same answers (DEC-U46 restart test).

## Open

1. **Labels and comments are not in the contract.** `host/issues` takes `op`, `number` and `body` only. The cockpit
   protocol (CP1) needs state labels set by the worker and the dispatcher. Provisional: this package builds the
   body only. Finding for the contract owner and IS1.1, WQ2: add label and comment ops, and a `hash` arg so a write
   names what the caller read.
2. **The write example of Learn.** With D6 the field report replaces the body. Provisional: as D6; LN1 sends the
   whole body. The person can choose "write adds a comment" at the bless.

## Red

The tests ran first against stubs: `Host.Get` on both adapters, `issues.Once` and `vc.ServeIssues` answered "not
implemented", and `forge.New` read only `GH_TOKEN`. Each failed for its own reason:

- H1 `TestGetGivesTheIssue` (fake and real): `contract_test.go:181: not implemented`.
- H8 `TestGetMissingIsNotFound`: `want ErrNotFound, got not implemented`.
- H5 `TestWriteOnce`, H5b `TestWriteOnceIgnoresLabels`, H6 `TestWriteWithNoReadBefore`, H7
  `TestWriteRefusesALongBody` (fake and real): `not implemented`.
- H2 `TestUnchangedIssueCostsNoRate`: `contract_test.go:293: not implemented`.
- H9 `TestNoLocalCache`: `contract_test.go:322: not implemented`.
- H10 `TestTokenFromEither`: `GITHUB_TOKEN: refused: no GitHub token in GH_TOKEN.`
- R1 `TestUnchangedIssueCostsNoRateReal` (`SE_REAL=1`): `real_test.go:40: not implemented`.
- V7 `TestIssuesFieldReport`: `issues_test.go:39: not implemented`.
- V8 `TestIssuesNewerIsRefused`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error
  not implemented`.
- V9 `TestIssuesOutsideAssume`: the same kit line, then `map[number:12 op:close] passed`, one line per ask.
- V10 `TestIssuesReadAll`, V11 `TestIssuesRestartBetweenAsks`: `not implemented`.

H4 `TestListGivesThePackages` passed before the build: IS1.1 had built `List` with ETags per page.

## Output

### For the person

1. **Outcome reached:** an SE element can read a package issue and replace its body without losing a change made
   in between. A repeated read of an unchanged issue costs no GitHub rate. Shown on GitHub, read only: the second
   read of an issue gave 304, and the rate count stayed at 1525.
2. **As blessed:** a write replaces the body, once. If the body changed since SE last read it, the write is refused
   with "read the issue again, merge, write". A body above 65,536 characters is refused before it is sent.
3. **One change from the design:** only a changed body blocks a write. A label or a comment from the cockpit or the
   dispatcher does not. Rejected: the issue's ETag, which a label change also moves.
4. **Token:** `GH_TOKEN`, else `GITHUB_TOKEN`; with neither, SE refuses and says which to set.
5. **Risk, as blessed:** no test writes to GitHub. The first real write of a body through this port is in real use.

### What was built

- `se/internal/issues/host.go`: the port `issues.Host` gets `Get(repo, number)` and the error `ErrNotFound`.
- `se/internal/io/forge/issues.go`: `Real.Get` sends `If-None-Match` with the ETag of its last 200 and gives the
  kept answer on a 304. A 404 is `ErrNotFound`. `forge.New` takes `GITHUB_TOKEN` when `GH_TOKEN` is empty.
- `se/internal/issues/fake.go`: `Fake.Get` is the port call and counts a read. The test helper that peeked at an
  issue is now `Fake.Now`, so the port call and the peek do not share a name; IS1.1's tests use `Now`.
- `se/internal/issues/once.go`: `Once` reads and writes once (D6, D7), with the errors `Changed` and `TooLong`.
- `se/internal/vc/issues.go`: `vc.ServeIssues(once, repo, ask)` answers `host/issues` (D9, D10). Errors become Q5
  refusals with cause, expectation and remedy.
- Tests: `se/internal/io/forge/contract_test.go` (H1 to H10, each port case on the fake and on the real door over
  the fake's HTTP side), `real_test.go` (R1), `se/internal/vc/issues_test.go` (V7 to V11), and the kit fixture
  `item/the-field-report-on-the-package-issue.yaml`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass after the merge of the base. With `SE_REAL=1` the forge,
issues and vc suites pass; R1 ran against this repository with `SE_PLAN_REPOS`, read only.

### Differences from the design input

- **Write once compares the body hash, not the ETag** (point 3 above). The hash is the same SHA-256 as the item's
  `hash` and the cockpit's `body_sha256`.
- **No head probe in `List`.** IS1.1's `List` already reads each page with its own ETag: an unchanged list costs 0
  points, at one call per 100 issues. The head probe of D5 saves calls, not rate; WQ2 can add it if the call count
  matters.
- **Fields of the answer:** number, title, state, labels, blocked_by. `updated_at`, the author and the app are left
  out: no caller needs them yet (DEC-U62).
- **The session proxy's URL form** is not added to `RepoOf`. This session's `origin` is a plain GitHub URL.
- **The fake's HTTP side** is a test file over `issues.Fake`, not a `Handler()` on the fake. IS1.1 put the fake in
  `se/internal/issues`, which must not know HTTP.
- **H3 (weak and strong ETags)** is not a new test: IS1.1's R1 covers it on lists, and `Get` uses the same code.
- **A 401** is refused with GitHub's own text ("GitHub answered 401: Bad credentials"), not a separate cause.

### Findings for later packages

1. **Contract: labels, comments and a hash.** `host/issues` takes only `op`, `number` and `body`. The worker and
   the dispatcher set state labels (CP1). The port has `AddLabels` and `Comment` already (IS1.1); the contract
   needs ops for them and a `hash` arg, so a write names the body it read across a restart.
2. **Restart and write once (DEC-U46).** `Once` keeps the body hashes in memory. After a restart, a write with no
   kept hash goes on, so a change in between is not caught. V11 shows equal answers when nothing changes outside.
   The `hash` arg of finding 1 closes this.
3. **LN1:** the field report replaces the body. Learn must send the whole body with the report added.
4. **HUB1.4:** `vc.ServeIssues` is the entry for the hub binding. The binding resolves the repository once from
   `origin`; `issues.RepoOf` reads the URL.
5. **Boundary check:** only `se/internal/io/forge` calls the network for issues. A check like VC1.3's for net/http
   is not built.


### Time

- Work: 40 min (design input, tests, build, output).
- Overhead: 25 min (reading the records, CP1, SP4 and IS1.1's door; merging the base twice; reports).
- Lost: 5 min (the container was reset, so the branch was restored from the remote; a too-wide test filter ran a 90-second dry run).
