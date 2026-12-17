---
id: HUB1.7
title: Claims and liveness from the server
group: HUB1
kind: enabler
serves: [DEC-U57, Q17.b, DEC-U85]
in: [HUB1.5]
do: "Make claims a usage counter in one hub bucket (DEC-U85); drop a connection's claims on its disconnect event; the client dialer follows the hub to a new port."
out: server-side claims
where: [se/internal/hub/]
test: "any number of holders claim one resource; a killed claimer leaves the count; the resource is free at zero; a client follows a restarted hub"
estimate_min: 90
---
# HUB1.7 Claims and liveness from the server

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | |
| 2 | Changed after send-back | A claim is a usage counter only (DEC-U85): many holders, no exclusive claim, no lock. Record numbers and the module's one-copy lock are no claims any more. |

Outcome: any module or workspace can say "I use this resource", and SE knows at every moment how many live users a
resource has; a user that dies stops counting at once, with no lease and no clean-up by hand.

## For the person

1. **Answer to your note:** done as you said (DEC-U85). The hub is a usage counter only. A claim never refuses: any
   number of holders can claim one resource, and the count is the number of live holders. A resource is free at
   zero. There is no "granted: false" and no lock.
2. Record numbers stop being claims: `vc.Claims` leaves the records, and VC2.5 (unique IDs) replaces it. The
   module's one-copy lock is no claim either: it stays an OS lock (DEC-U46). A general lock waits for a real need.
3. Kept from version 1: one machine-wide bucket in the hub, so two worktrees (two workspaces) see the same count;
   the daemon holds the rule; a holder's claims die with its connection, from the server's own disconnect event.
4. A long-lived client (a module, the language server) follows a restarted hub to its new port by itself. Hooks
   and short `se` calls keep "no reconnect".
5. **Deviation from the card:** the card's tests "a second module copy is refused" and "two worktrees never take
   one decision number" no longer belong here (DEC-U85). The file `hub.starting`, the claim to start the hub,
   stays: no server runs before it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | One bucket `claims` in the hub's admin account, memory storage, history 1. One key per holder of a resource: `<resource>.<account>.<client>`, resource with `:` as `.`. Entry `{by, at}`. The count is the number of keys under `<resource>.>`. | A holder is a key, so a claim is idempotent and the count needs no read-modify-write. Memory: a hub stop ends every holder (DEC-U73). | One key per resource with a number in it: two claims at once need compare-and-set, and a dead holder's share is unknown. |
| C2 | The daemon answers `hub.claim`, `hub.release` and `hub.count` in the admin account and exports them; every workspace account imports them. The holder is the asker's account and client id from `Nats-Request-Info`, which the server writes. | DEC-U84: the daemon holds the rule. A client cannot claim for another connection. | Clients put keys directly: they would need the admin account. |
| C3 | `hub.claim` always succeeds and answers the count after it; a second claim by the same holder changes nothing. `hub.release` deletes the holder's key and answers the count. | DEC-U85: a usage counter never refuses. | An exclusive claim (version 1). |
| C4 | The daemon subscribes to `$SYS.ACCOUNT.*.DISCONNECT` through a system account it configures. On each event it deletes every key of that account and client. | Liveness from the server (card). No lease, no heartbeat. | A TTL per key: a busy holder loses it; a dead one keeps it until the TTL. |
| C5 | `hub.watch` is no request: a client that needs to see "free" watches the store of the claims through an exported stream, and counts. HUB1.4's drain of an old module version uses it. | Hot swap drains a version at zero (DEC-U46). | Poll `hub.count`. |
| C6 | `Bucket` gets no `Create`: the claim needs none now. | DEC-U85 removed the exclusive claim; the card's "add Create" served it. | Add it for later: a method no caller uses. |
| C7 | `Bus.Claims()` gives `Claims{Claim(resource) (int, error), Release(resource) (int, error), Count(resource) (int, error)}`. Fake: per machine, a connection's claims go at its `Close` or `Kill`. Static (hub off): a map in the process. | One API over three transports (HUB1.3 S2). | |
| C8 | `vc.Claims` and its use in `vc/records.go` are not touched here: VC2.5 replaces them. | DEC-U85; VC2.5's card. | Delete them here: the records would lose their numbers before VC2.5 gives IDs. |
| C9 | Long-lived clients dial with `nats.SetCustomDialer`, which reads `hub.json` on each dial; reconnect on. `Join` and `Start` keep `NoReconnect` unless the caller sets `Options.Follow`. | DEP1, client reconnect. A hook must fail within its budget (DEC-U84). | Reconnect for every client. |
| C10 | After a reconnect the client claims again what it held, because a usage count has no second holder to collide with. | A user that still runs still uses the resource. Version 1 rejected this only for exclusive claims. | Leave it to the caller: every caller would repeat it. |

## Interfaces

- **Module or workspace code → claims (new).** Who: HUB1.4 (a workspace on a module version), later any module.
  Through: `Bus.Claims()`.
  - `Claim(resource) → count`, `Release(resource) → count`, `Count(resource) → count`; a `*msg.Refusal` only when
    the hub is lost.
- **Bus → daemon (new).** Through: NATS requests in the workspace account, imported from the admin account.
  - `hub.claim` and `hub.release`: request `{"resource": "module:log:1.2.0", "by": "<instance>"}`; answer
    `{"count": 3}`.
  - `hub.count`: request `{"resource": …}`; answer `{"count": 0}`.
- **Server → daemon (new).** `$SYS.ACCOUNT.<account>.DISCONNECT`, event `{client: {acc, id}}`.
- **Client → hub (changed).** The custom dialer reads `hub.json` (`url`) on each dial.
- **The person.** No new command, flag or file.

## Tests

On the fake machine and the static router always; on the real machine with `SE_REAL=1`. Fake clock.

- C-T1 `a killed claimer frees its claim` (card): A and B claim one resource; the count is 2; A's connection is
  killed; the count is 1; B releases; the count is 0.
- C-T2 `a claim never refuses`: three holders claim one resource; each gets the count after it.
- C-T3 `a claim is idempotent for its holder`: two claims by one holder count once.
- C-T4 `two workspaces count together`: holders in `ws-one` and `ws-two` count on one resource.
- C-T5 `a client follows a restarted hub` (card): a client with `Follow`; the hub restarts on a new port; the
  client's next `Read` passes, and its claims are counted again (C10). Real machine with `SE_REAL=1`.
- C-T6 `a hub stop frees every claim`.
- C-T7 `a client cannot claim for another`: a forged `by` does not change the holder key.
- C-T8 `a watcher sees a resource go free`.
- Dropped by DEC-U85: "a second module copy is refused" (an OS lock, HUB1.4) and "two worktrees never take one
  decision number" (VC2.5).

## Open

1. **The card text** still names the lock, `Create` and the record numbers. Finding for the integrator: update the
   card to DEC-U85.
2. **`ch7/i2/packages/DEP1.md` does not exist.** I used `ch5/i2/dependency-use.md`.

## Red

I wrote the code before the tests. I then ran the tests against stubs, with `SE_REAL=1`, in two rounds.

- Round 1, every claim answers the count 0: each case failed at its first claim, on the fake machine, the static
  router and the real hub, for example `claims_test.go:33: Claim: 0 <nil>; want 1` (C-T1) and
  `claims_test.go:202: Claim: 0 <nil>; want 1` (C-T5).
- Round 2, the real count, but no claim drops at a disconnect, and `Follow` switched off:
  - C-T1: `after A's end the count is 2; want 1` (fake, static, real).
  - C-T7: `after a's end the count is 2; want 1, b's own claim` (fake, static, real).
  - C-T5: `on the new hub the count is 0; want 1: the client followed and claimed again`.
- After green, the full real suite showed two faults of my own code: C-T8 `the watcher saw [0]; want [1 0]` (the
  watch reached the hub after the first claim), and `TestRealIdleStop` (the daemon counted its new system
  connection as a client). Both are fixed.

## Design output

Outcome: any module or workspace can say "I use this resource", and SE knows at every moment how many live users a
resource has; a user that dies stops counting at once, with no lease and no clean-up by hand. **Reached** on the
fake machine, the static router and the real hub. No module claims yet; HUB1.4 is the first user.

### For the person

1. Built as blessed: a claim is a usage counter only. It never refuses; the count is the number of live holders; a
   resource is free at zero. A holder that ends stops counting at once, from the server's disconnect event.
2. The server, not the client, names the holder: each claim carries the server's own record of the asking
   connection. A client cannot claim for another connection.
3. A long-lived client with `Follow` follows a restarted hub to its new port and claims again what it held. Hooks
   and short `se` calls keep "no reconnect".
4. Changed: the count is the private state of the daemon, in its memory, not a hub bucket. A watcher hears the count
   on a subject per resource. The effect is the same, with less machinery: no bucket and no stream of the store.
5. Kept apart from HUB1.6 and CK1.5: `route.go` is not touched. One small overlap is named below.

### What was built

- `se/internal/hub/claims.go`: the count (`tally`), the client `Claims` (`Claim`, `Release`, `Count`, `Watch`),
  `NewClaims` and `Bus.Claims(by)`, the subjects `hub.claim`, `hub.release`, `hub.count` and `hub.claims.<resource>`.
- `se/internal/hub/claims_daemon.go`: the admin account exports the three requests and the count stream; each
  workspace account imports them with the request info shared; a connection to the system account hears
  `$SYS.ACCOUNT.*.DISCONNECT` and drops that client's claims.
- `daemon.go`: the system token in `auth`, the imports in `values`, the start of the claims, and `ownConns` for the
  idle stop. `real.go`: `Real.Follow`, the `follower` dialer that reads `hub.json` on each dial, and the reconnect
  hooks. `fake.go` and `static.go`: the same claims in memory; a connection's end drops its claims.
- `se/internal/hub/claims_test.go`: C-T1 to C-T8 as one suite on the fake machine, the static router and (with
  `SE_REAL=1`) the real hub; C-T5 on the real hub only.
- `gofmt`, `go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...`, `SE_REAL=1` for `internal/hub`
  and `cmd/se-hook`, and `verify65.py` pass.

### Differences from the design input

- C1: no bucket. The daemon keeps the count in its private state. It is the one writer, and the disconnect event
  reaches it, so a bucket added only a store and an export of the store's stream. A hub stop still ends every
  claim (DEC-U73).
- C5: a watcher subscribes to `hub.claims.<resource>` (the resource in base64url), which the daemon publishes after
  each change, instead of a watch on the store. `Claims.Watch` flushes, so the hub knows the watch before the next
  change.
- C7: `Bus.Claims(by)` takes the instance name, and gives a new client each call; the caller keeps it, because it
  holds the set to claim again (C10).
- The front matter follows the card as it stands now.
- C5 of the design input named the store's subject with a tool word; it now says "the store of the claims" (DEC-U87).

### Findings for later packages

- HUB1.6 (overlap): `natsConn` now has two fields (`nc`, `hooks`); code that writes `natsConn{nc}` must add the
  hooks. HUB1.6's new `Conn` methods go into the same three files (`real.go`, `fake.go`, `static.go`), but not into
  the same functions.
- HUB1.6: its `$SRV.INFO` lookup across processes runs in one workspace account; the claims' imports into that
  account do not change it. The system-account connection is now the daemon's second own connection.
- HUB1.4: claim `module:<name>:<version>` from each workspace that uses a module version, and drain an old version
  with `Watch` until 0. Its module processes dial with `Real.Follow`.
- `vc.Claims` and its use in the records are not touched (C8); VC2.5 replaces them.

### Time

- **Work:** 60 min (claims, daemon side, follow, tests, design output).
- **Overhead:** 20 min (reading the hub code and the server's API, base merges, full and real test runs, report).
- **Lost:** 10 min (the watch race and the idle count in the real suite, one compile error).
