---
id: HUB1.7
title: Claims and liveness from the server
group: HUB1
kind: enabler
serves: [DEC-U57, Q17.b]
in: [HUB1.5]
do: "Make claims and the one-copy lock KV keys made with Create; drop a connection's claims on its disconnect event; the client dialer follows the hub to a new port; delete the claim file; add Create to the value Bucket for claims (HUB1.5 finding)."
out: server-side claims
where: [se/internal/hub/]
test: "a killed claimer frees its claim; a second module copy is refused; a client follows a restarted hub; two worktrees never take one decision number (VC2.4, through vc.Claims)"
estimate_min: 110
---
# HUB1.7 Claims and liveness from the server

Outcome: two worktrees or two agents on one machine can never take the same decision number or run a second copy
of one module, and a claim frees itself the moment its holder dies, with no lease and no clean-up by hand.

## For the person

1. A claim is a key in one machine-wide bucket in the hub, made with "create only if absent". The daemon holds it
   and deletes it when the server reports that the holder's connection is gone (crash, kill, exit).
2. Claims are per machine, not per workspace: two worktrees of one project are two workspaces, and they must still
   see each other's claim of `record:<project>:<id>`. So the daemon answers claim requests; a client never touches
   the bucket. Rejected: a claims bucket per workspace, which would let two worktrees take one number.
3. The one-copy lock of a module is a claim like any other, on `module:<name>:<version>`. HUB1.4 uses it.
4. A long-lived client (a module, the language server) now follows a restarted hub to its new port by itself. Hooks
   and short `se` calls keep "no reconnect": they fail fast and the next call starts or joins the hub.
5. **Deviation from the card:** the card says "delete the claim file". The only claim file is `hub.starting`, the
   claim to start the hub. It stays: no server runs before it, so no key can replace it (DEP1 keeps it on purpose).
   No other claim file exists to delete.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | One bucket `claims` in the hub's admin account, memory storage, history 1. Key = the resource with `:` as `.` (`record.se.D-0042`). Entry = `{account, client, by, at}`. | Machine-wide (For the person 2). Memory: a hub stop frees every claim, as every holder dies with it (DEC-U73). | A bucket per workspace: two worktrees miss each other. File storage: a stale claim after a reboot. |
| C2 | The daemon answers `hub.claim` and `hub.release` in the admin account and exports both as services; every workspace account imports them. The daemon reads the asker's account and client id from the server's `Nats-Request-Info` header. | DEC-U84: the daemon holds the rule. The header is written by the server; a client cannot forge another holder. | Clients put keys directly: they would need the admin account and could claim for another connection. |
| C3 | `hub.claim` does `Create`. A key that exists gives `{granted: false, holder: <by>}`; a key held by the same connection gives `granted: true` again. | The card. A claim is idempotent for its holder. | `Put` with a revision check: two round trips. |
| C4 | The daemon subscribes to `$SYS.ACCOUNT.*.DISCONNECT` through a system account it configures. On each event it deletes every key whose `account` and `client` match. | The card: liveness from the server. No lease, no heartbeat. | A TTL per key with a heartbeat: a live but busy holder loses its claim; a dead one holds it until the TTL. |
| C5 | `Bucket` gets `Create(key, data) (revision, error)`, with `ErrExists`. Real: `jetstream.KeyValue.Create`. Fake and static: in memory. | HUB1.5 finding. The daemon uses it; HUB1.6 can use it for its answer lock. | A second interface: one bucket shape for every use. |
| C6 | `Bus.Claims()` gives a `vc.Claims` (`Claim(resource) (bool, error)`, `Release(resource)`). Fake: the fake hub keeps claims per machine and drops a connection's claims at its `Close` or `Kill`. Static (hub off): a claims map in the process. | `vc.Claims` already exists (VC2.4); this is its first real implementation. | A new interface for claims: `vc` would change. |
| C7 | Long-lived clients dial with `nats.SetCustomDialer`: each dial reads `hub.json` again and goes to the port it names. Reconnect on, with the fake clock's wait in tests. `Join` and `Start` keep `NoReconnect` unless the caller asks with `Options.Follow`. | DEP1 NATS table, client reconnect. A hook must fail within its budget (DEC-U84: when the daemon does not answer, the call passes). | Reconnect for every client: a hook would wait for a hub that is gone. |
| C8 | After a reconnect the client claims nothing again. A claim held before the hub stop is gone; the holder sees `Claim` answer for itself the next time it asks. | The hub stop freed every claim (C1); claiming again behind the caller's back hides a lost claim. | Re-claim on reconnect: two holders can each think they hold it across the gap. |

## Interfaces

- **Module or agent code → claims (new).** Who: `vc` records (VC2.4), HUB1.4's module start. Through: `Bus.Claims()`,
  the interface `vc.Claims`.
  - `Claim(resource)`: answer = true (granted) or false (another holder), or a `*msg.Refusal` (hub lost).
  - `Release(resource)`: no answer; a release of a claim not held is ignored.
- **Bus → daemon (new).** Who: the bus. Through: NATS request in the workspace account, imported from the admin
  account.
  - `hub.claim`: request `{"resource": "record:se:D-0042", "by": "<instance>"}`; answer `{"granted": true}` or
    `{"granted": false, "holder": "<by>"}`.
  - `hub.release`: request `{"resource": …}`; answer `{}`.
- **Server → daemon (new).** Who: the NATS server. Through: `$SYS.ACCOUNT.<account>.DISCONNECT`, the server's
  event `{client: {acc, id}}`.
- **Client → hub (changed).** Who: a long-lived client. Through: the custom dialer, which reads `hub.json` (`url`)
  on each dial.
- **The person.** No new command, flag or file. The file `hub.starting` stays (For the person 5).

## Tests

On the fake machine and the static router always, on the real machine with `SE_REAL=1`. Fake clock.

- C-T1 `a killed claimer frees its claim` (card): A claims `record:se:D-1`; B is refused; A's connection is killed;
  B claims it.
- C-T2 `a second module copy is refused` (card): two clients claim `module:log:1.2.0`; the second gets false.
- C-T3 `a client follows a restarted hub` (card): a client with `Follow`; the hub stops and starts on a new port;
  the client's next `Read` passes without a new `Join`. Real machine only, with `SE_REAL=1`; on the fake machine a
  port change and a re-dial.
- C-T4 `two worktrees never take one decision number` (card, VC2.4): two buses of two workspaces, one project; two
  `vc` record writes at once get two numbers.
- C-T5 `a claim is idempotent for its holder`; C-T6 `a release frees it`; C-T7 `a hub stop frees every claim`.
- C-T8 `a client cannot claim for another`: a forged `by` does not change the holder the daemon records.
- C-T9 `Create refuses an existing key` on all three buckets.

## Open

1. **The claim file (For the person 5).** I keep `hub.starting`. If the person meant to replace it with HUB1.4's
   OS lock, that belongs to HUB1.4.
2. **HUB1.6's race.** If HUB1.6 merges first, this package adds the answer claim `answer:<workspace>:<name>` to
   `Answer`. If it merges later, HUB1.6 adds it.
3. **`ch7/i2/packages/DEP1.md` does not exist.** I used `ch5/i2/dependency-use.md`, NATS rows "KV compare-and-set",
   "System events" and "Client reconnect".
