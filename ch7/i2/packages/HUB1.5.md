---
id: HUB1.5
title: Values in KV
group: HUB1
serves: [DEC-U57, Q11.c]
in: [HUB1.2, CL1]
where: [se/internal/hub/route.go, se/internal/io/clock/]
estimate_min: 150
---
# HUB1.5 Values in KV

Outcome: while the hub runs, a module or an agent reads the last value that any part of SE wrote, also after its
writer has stopped, and sees each new write once, from one store per workspace in the hub.

## For the person

You bless these points. Everything after this list is technical and mine to decide.

1. **Answer to your note:** done as you said (DEC-U73). Values live in the hub's memory only. An idle stop, a crash
   or a reboot resets every value to its default; the writers set it again. No disk store, no size limit.
2. **What changes:** while the hub runs, a value stays after its writer exits. Today it dies with the writer, and a
   reader then gets the default. Each workspace gets one key-value bucket in memory, filled with the defaults of
   `contracts.json`. `clock/minute` is one key in it like any other value.
3. **After an SE update that changes `contracts.json`** while the hub runs: every value of the workspace goes back
   to its default, and the writers write again. Rejected: keep the old values, because an old shape fails to read
   and DEC-U66 forbids a converter.
4. **Risk you accept:** while the hub runs, a value can be stale. When its writer died, the value stays and reads
   as provided. Its stamp `at` tells when it was written; nothing marks "writer gone".
5. **Cost:** JetStream adds about 1 ms to the hub start (SP1) and two round trips to the first port of each `se`
   call.
6. **Hub off (benchmark):** values live in the memory of the one process, as today. A value now also outlives a
   closed bus in that process. This replaces HUB1.3 S5 ("a closed writer's value reads as its default").

## Changes after the person's answer

What changed: values are kept in memory only (DEC-U73), not on disk; a hub stop resets them to the defaults.

- V1 and V2: JetStream with memory storage only. Dropped: the store folder `<runtime folder>/jetstream`, the file
  storage and the 256 MB limit per workspace.
- Tests: the size-limit test is gone. K8 now checks that a stopped hub starts at the defaults. It replaces the old
  K9 ("a value survives a hub restart").
- Risks: the reboot and disk points are gone. A point on the server's empty store folder is new.
- The base branch is merged (DEC-U70 to DEC-U75, brief changes).

## What the package does

It turns on JetStream in the hub daemon, with memory storage only (DEC-U73). Each workspace account gets one
key-value bucket in memory. The bus of HUB1.2 keeps its port (`Write`, `Read`, `Watch`), but the value now lives in
the bucket, not in the writer's process: `Write` puts, `Read` gets, `Watch` watches. The bus seeds the bucket with
the defaults of `contracts.json` when it opens. The held map, the `.read` responders, the publish on the value's
subject and `fallback` in `route.go` are ported and then deleted (DEC-U52). The fake machine and the static router
(hub off) get the same bucket in memory, so the one bus suite tests all three.

Source: the card in `ch6/i2/packages.yaml`. The card's reference `ch5/i2/dependency-use.md` (NATS, point 2) is not
in the repository on any branch I can fetch. I worked from the card's `do` and `test` text and the integrator's
summary of point 2. See Open 1.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | The daemon `se hub` runs the embedded server with JetStream on. Every bucket uses memory storage. Nothing is saved at an idle stop and nothing is loaded at a start: a new hub starts at the defaults. | DEC-U73: "If the system is switched off, when it's switched on, we are back at the defaults." Storing old values is dangerous. | File storage in the runtime folder (my first proposal, turned down by the person). Save and load on idle stop (DEC-U41, amended). |
| V2 | JetStream is turned on per workspace account, never for the admin account. The daemon turns it on for each workspace in the token book at its start, and for a new workspace in `hub.register` before it gives the token. The account limits allow no file storage; memory is not limited per workspace. | A program that joins with an inherited token (`Join`) does not register; its account must already have JetStream after a hub restart. The auth callback runs inside the server; a JetStream call there can block it. | Turn it on in the auth callback: the server's lock order is not known to me; a deadlock risk. A memory limit per workspace: the person dropped it; 20 values of at most 8 MB each bound the use. |
| V3 | One bucket per workspace, named `values_<workspace>`, memory storage. Its key is the standard name as it is (`clock/minute`). History 1. | The card. The workspace in the name keeps the fake and the static router apart without accounts. A standard name is a valid key (`[-/_=.a-zA-Z0-9]+`). | The bucket `values` in each account: the static router has no accounts, so two workspaces in one process would share it. A key with `.` for `/`: one more mapping to keep. |
| V4 | An entry holds what was written: the stamped JSON list of messages, as the old publish did. A seeded entry holds `{"default": <values.<name>.default>}`. `Read` gives a list as provided and a `default` entry through the ported `fallback` rules, not provided. | A reader must still tell "not provided" (contract text "Reads the default"). The four default kinds of HUB1.2 R3 (empty, unknown, literal, fixture) stay one rule. A fixture is still resolved by `Options.Fixtures` at read time. | An envelope on every write: more bytes, and no reader needs it. Seed the resolved fixture messages: production code has no kit to resolve them. |
| V5 | The bus seeds at open. The key `_seed` holds the SHA-256 of the defaults in `contracts.json`. When it matches, the bus does nothing more. Else the bus puts each value's default, deletes keys that are no standard name, and writes `_seed` last. | One `Get` per open in the normal case. Writing `_seed` last means a bus that sees it finds every key. Two buses that seed at once write the same entries. A standard name never starts with `_` (nameForm). | Seed in the daemon: the daemon would need the contracts of each client, and the fake and static router a copy of the code. `Create` per key on each open: 20 round trips per `se` call. |
| V6 | A changed `contracts.json` resets every value to its default (V5 puts all defaults, also over written values). This matters only when a newer `se` joins a hub that still runs. | DEC-U66: no reader for an old shape. A written value of an older type fails the strict decode (HUB1.2 R7). Writers write again on their next turn, as after a hub stop (DEC-U73). | Keep written values over a change: reads fail until each writer writes again. Reset only the values whose type changed: a second rule to keep right. |
| V7 | `Watch` watches the one key with updates only. It delivers each written entry once, in order. A `default` entry (a reset) and a delete are not delivered. | The card: "a watch sees each write once". The old Watch delivered only writes after its start; this keeps that. | Deliver the current value first: a watcher that also reads would see it twice. |
| V8 | `Conn` gets one method, `Bucket(name) (Bucket, error)`, which opens the bucket or makes it. `Bucket` has `Get`, `Put`, `Delete`, `Keys` and `Watch`. Three implementations: JetStream (`real.go`, `nats.go/jetstream`), the fake machine (memory, lost at `Kill` like the real hub's), and the static router (memory per router). | One bus, three transports (HUB1.3 S2). `nats.go/jetstream` is in the `nats.go` module already, so `go.mod` gets no new module (DEC-U57). | A second interface beside `Conn`: every `Machine.Dial` would give two things. The older `nats.JetStreamContext` API: marked legacy in `nats.go`. |
| V9 | `Write` checks the wiring as before (only the one writer writes), then puts. It no longer publishes on `se.<workspace>.<name>`. | The KV put is the publish (`$KV.<bucket>.<key>`); a second subject is a second source (DEC-U52). | Keep the plain publish for old subscribers: none exists (grep), and DEC-U66. |
| V10 | Deleted: `held`, `readSuffix`, the `.read` responder in `Write`, `fallback` as a no-responder path, and the subscribe on the value subject in `Watch`. `answering` stays: HUB1.6 deletes it. | The card names what goes. HUB1.6 owns requests. | Delete `answering` here: it belongs to requests, not values. |
| V11 | The clock writer stays as it is; its comment and test say the minute lives in the bucket. Nothing in `io/clock` reads or holds the value. | The card: "clock/minute becomes a KV key like any value". The writer already writes through the port (CL1). | A clock-specific bucket or key: the card says "like any value". |
| V12 | The test `TestStaticCloseDropsValues` (HUB1.3 S5) becomes `a value outlives its writer` on the static router. | The new rule is the card's test; the old test states the opposite. It is a HUB1.3 package test, not a chapter 6 test. | Keep the old rule for hub off: hub on and hub off must pass the same suite (HUB1.3 S7). |

## Interfaces

- **Module or agent code → its port (unchanged signatures).** Who: an element instance in an `se` process, by its
  instance name in `wiring.yaml`. Through: `sio.HubPort`.
  - `Write(name, msgs...)`: request = the messages of the name's type; answer = `nil` or a `*msg.Refusal` (wrong
    writer, wrong type, over 8 MB, hub lost).
  - `Read(name)`: answer = `sio.Value{Name, Messages, Provided, Unknown, Fixture}`; `Provided` is true only for a
    written entry.
  - `Watch(name, fn)`: `fn` gets an `sio.Value` (provided) for each write after the call; answer = a stop function.
- **Bus → hub (new).** Who: the bus, inside the `se` process. Through: the JetStream key-value API of NATS, in the
  workspace account.
  - Bucket `values_<workspace>`, stream `KV_values_<workspace>` in memory, subjects `$KV.values_<workspace>.<name>`.
  - Open or make the bucket: the JetStream API subjects `$JS.API.STREAM.INFO.*` and `$JS.API.STREAM.CREATE.*`.
  - Get: a direct get on the stream (`$JS.API.DIRECT.GET.*`). Put and delete: a publish on the key's subject.
  - Watch: an ordered consumer on `$KV.values_<workspace>.<name>`, updates only.
  - Entry bodies: a written entry is the stamped JSON list of messages of the name's type; a seeded entry is
    `{"default": <values.<name>.default of contracts.json>}`; the key `_seed` holds a hex SHA-256.
- **`se` → daemon (changed).** Who: the first `se` call of the machine, through `Machine.Spawn` (HUB1.1). The
  daemon now runs JetStream in memory. `hub.register` (request `{"workspace": …}`, answer the token as `#Reply`) now
  turns on JetStream for the workspace account before it answers.
- **Removed.** The value subject `se.<workspace>.<name>` (publish on write) and the read request
  `se.<workspace>.<name>.read` with its `{"answer": [...]}` reply. Requests (`Call`, `Answer`) keep their subjects.
- **The person.** No new command, flag or file. Nothing is written to disk.

## Tests

Red first. They run on the fake machine and the static router always, and on the real machine with `SE_REAL=1`,
through the bus suite of HUB1.2 (`busSuite`). No wall clock: the fake clock drives the time.

- K1 `a value outlives its writer` (card): a bus writes, closes; a new bus of the same workspace reads it,
  provided, with the writer's stamp. The hub runs all the time.
- K2 `a read without a writer gives the default` (card): each default kind (empty, unknown, literal, fixture), not
  provided, read from the bucket's seed entry.
- K3 `a watch sees each write once` (card): two writes give two calls, in order; the seed and a write before the
  watch give none.
- K4 `clock/minute is a KV key like any value` (card), in `io/clock`: the writer writes on the fake hub and stops;
  a reader still reads the last minute, provided; the bucket has the key `clock/minute`.
- K5 `the bus seeds the bucket once`: after the first open, the bucket has one key per value of `contracts.json`
  and `_seed`; a second open leaves every revision as it was.
- K6 `a changed contract resets the values`: a written value, then an open with other defaults; the value reads as
  its new default, and a key that is no standard name is gone.
- K7 `workspaces keep their own values`: a write in `ws-one` is not read in `ws-two` (all three machines).
- K8 `a stopped hub starts at the defaults` (DEC-U73): write, kill the hub, start it again; every value reads its
  default, not provided. On the fake machine always; on the real machine with `SE_REAL=1`, which also checks that
  no file under the runtime folder holds a value.
- Changed: `TestStaticCloseDropsValues` becomes K1 on the static router (V12). B1 to B3 of HUB1.2 keep their text
  and run on the bucket.

## Risks

- **Accounts made at run time and JetStream.** The hub makes each account when a token first connects. Turning on
  JetStream for such an account is not tried in SE yet. If it fails, K1 fails on the real machine, and I report it
  before I go on.
- **An empty store folder.** The NATS server makes its store folder at the JetStream start, also when every stream
  is in memory. With no folder set, it uses the system's temporary folder. No value is written there; K8 checks the
  runtime folder.
- **Start time.** SP1 measured +1.1 ms for the daemon with JetStream; each `se` call adds a bucket lookup and one
  `Get` of `_seed`. The benchmark (BM1) will show it. No budget is set here.
- **Stale values while the hub runs** (For the person 4). A later package can add a liveness mark (HUB1.7 drops
  claims on disconnect).
- **Memory.** No limit per workspace. 20 values of at most 8 MB each, history 1, give at most 160 MB per workspace.
- **Windows** is not measured (DEC-U46 open).
- **Two SE versions on one hub** with different `contracts.json` reset each other's values at each open (V5, V6).
  DEC-U46 allows two live versions during a hot swap. Not handled here; see Open 2.

## Open

1. **The review file is missing.** `ch5/i2/dependency-use.md`, named in the card's `refs`, is not in the
   repository. Finding for the integrator: commit it, or fix the reference.
2. **Two versions on one hub (V6).** During a hot swap, two SE versions could reset each other's bucket at each
   open. Smallest decision for now: the bucket name stays `values_<workspace>`. A later package (the hot swap) can
   add the contract hash to the bucket name if it needs both at once.

## Red

Each new test failed first for the right reason (API stubs in place, no bucket yet):

- K1 fake and static: `values_test.go:76: after the writer closed: {Name:work/state … Provided:false …} <nil>; want
  the written value, provided`. On the fake it first passed for a wrong reason: the fake kept a closed connection's
  subscriptions. I fixed the fake (see Output), then it failed as above.
- K2: `values_test.go:85: the bucket of ws-one: no bucket yet`.
- K5: `values_test.go:135: the bucket of ws-one: no bucket yet`.
- K6: `values_test.go:167: the bucket of ws-one: no bucket yet`.
- K4: `kv_test.go:42: clock/minute after its writer closed: {Name:clock/minute Messages:[] Provided:false …} <nil>;
  want the last minute, provided`.
- Bucket name: `values_test.go:260: BucketName: ""`.
- K3, K7 and K8 passed before the build. They guard what must not change: K3 the watch semantics of HUB1.2, K7
  the workspaces, K8 the reset at a hub stop (values died with the hub already).

## Output

### For the person

Outcome: while the hub runs, a module or an agent reads the last value that any part of SE wrote, also after its
writer has stopped, and sees each new write once, from one store per workspace in the hub. **Reached**, on the real
hub as well as in memory.

1. Values now live in one in-memory bucket per workspace in the hub. A value stays after its writer exits; a hub
   stop, crash or reboot gives the defaults again (DEC-U73). Checked on the real hub: no value reaches the disk.
2. `clock/minute` is one key in that bucket like any other value; a reader gets the last minute after the clock
   writer has gone.
3. One difference from the blessed input: the NATS server needs a store folder even with memory only. It is
   `<runtime folder>/jetstream`, emptied at each hub start and never written to. A temporary folder per hub was
   tried first, but each killed hub left an empty folder behind.
4. The old ways are deleted: the held map, the `.read` responders, the publish of each write, and the "no
   responder" path to the default.

What changed: the build; values are in an in-memory JetStream bucket per workspace, and the old value code is gone.

### What was built

- `se/internal/hub/values.go` (new): `Bucket`, `ErrNoKey`, `BucketName`, the seed (`_seed` hash, V5 and V6), and
  the in-memory bucket that the fake machine and the static router share.
- `se/internal/hub/real.go`: `natsConn.Bucket` on `nats.go/jetstream` (memory storage, history 1); `Watch` with
  updates only; the store folder name.
- `se/internal/hub/daemon.go`: JetStream on; each workspace account gets JetStream with no file store, at the hub
  start for every workspace in the book and in `hub.register` for a new one (V2), outside the auth callback.
- `se/internal/hub/route.go`: `Write` puts, `Read` gets, `Watch` watches; `newBus` opens and seeds the bucket and
  returns an error; `fallback` is ported as `defaultValue` over the seed entry. Deleted: `held`, `readSuffix`, the
  `.read` responder, the publish and flush of a write, the subscribe of `Watch`.
- `se/internal/hub/start.go`: `Conn.Bucket`. `book.go`: `accountOf`, `workspaceOf`.
- `se/internal/hub/fake.go`: the fake hub keeps buckets per account in memory (lost at `Kill`); `Close` now removes
  the connection's subscriptions, as real NATS does.
- `se/internal/hub/static.go`: the router keeps buckets per process.
- Tests: `se/internal/hub/values_test.go` (K1 to K3, K5 to K8 on fake, static and real; `TestBucketName`),
  `se/internal/io/clock/kv_test.go` (K4). `TestStaticCloseDropsValues` is deleted (V12): K1 on the static router
  states the new rule.

Checks: `gofmt -l .` is empty; `go vet ./...` and `GOOS=windows go vet ./...` pass; `go test ./...` in `se/`
passes. With `SE_REAL=1`, `internal/hub`, `internal/io/clock` and `cmd/se-hook` pass. Under `SE_REAL=1`, the hub-off
run of `fakehub` fails only in `internal/pages/review`'s real suite, because the tool `obs-document` is not installed
in this container; that suite does not touch the hub.

### Differences from the design input

- Store folder (For the person 3): `<runtime folder>/jetstream`, emptied at start, instead of the server's default
  in the system's temporary folder.
- The fake machine's `Close` now drops the connection's subscriptions. Without it, K1 passed on the fake for a
  wrong reason. No other test depended on the old behaviour.
- The JetStream account limits are written inline in `daemon.go`: `TestNoGlobalState` refuses a package variable.
- `Bucket.Delete` purges the key on the real hub, so no delete marker stays.

### Findings for later packages

- HUB1.4: "nothing to save or load on idle exit" holds now; an idle exit resets every value (K8 on the real hub).
- HUB1.6, HUB1.7: `Conn.Bucket` is there for the claims and locks as KV keys (`Create` is not in `Bucket` yet;
  add it with HUB1.7).
- HUB1.8: the fake machine and the static router share `memBucket`; an in-process server would replace both.
- `MaxStore: 0` should refuse a file-storage stream in a workspace account. No test proves it; add one if a later
  package makes buckets of its own.
- The card's reference `ch5/i2/dependency-use.md` is still not in the repository (Open 1).

### Time

- Work: 25 min (red tests, bucket, daemon, bus, Output).
- Overhead: 20 min (reading in, two design input rounds, merging the base twice, waiting for `go test ./...`).
- Lost: 10 min (a scripted edit that cut the design input in round 2, rewritten; a temporary store folder per hub
  that left empty folders, replaced; a package variable that `TestNoGlobalState` refused).
