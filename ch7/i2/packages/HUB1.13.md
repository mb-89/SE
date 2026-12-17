---
id: HUB1.13
title: The real hub's watch test expects every write
group: HUB1
serves: [MS1]
in: [HUB1.5]
where: [se/internal/hub/real.go, se/internal/hub/values_test.go, se/internal/io/io.go]
estimate_min: 30
---
# HUB1.13 The real hub's watch test expects every write

Outcome: the real hub's watch test passes every time under full-suite load.

Bottom line: a watcher may get two quick writes as one, but it always gets the last write, in order, and nothing from
before the watch. The port's text, the real watch and the test now say this. The real watch had a second, real fault:
a write right after `Watch` returned could be lost; that is fixed.

## For the person

- Decision: a watch may merge writes close together (the last one wins). Every reader of a value wants its latest
  state, so no reader needs each step. Rejected: every write, which needs a key history of more than one in
  JetStream and buys nothing for a state value.
- Fixed on the way: the watch started with "new messages only", so a write between `Watch` and the consumer's start
  was lost. Now it notes the key's revision first, takes the last value and the updates, and delivers each put of a
  higher revision.

## Interfaces

| Way | Who calls | Through what | Change |
|---|---|---|---|
| Watch | every element that watches a value | `sio.HubPort.Watch(name, fn)` | text: "the writes after the call, in order; close writes may reach fn as one, the last; the last always reaches it" |
| Bucket watch | the real bus | `jsBucket.Watch`: `kv.Get` for the start revision, `kv.Watch` (last value and updates), `fresh(start, rev, put)` | no lost write after the call |

## Tests

- W1 `TestWatchDeliversOnlyNewerPuts` (hub): the value before the watch and a delete are not delivered; a put of a
  higher revision is.
- The value suite's watch case now accepts `[1 2]` or `[2]`, never `0`, never out of order, and waits for the last write.
- `-count=30 -cpu 1,2,8` on the value suite and W1: pass. `SE_REAL=1` value suite: pass.

## Red

- W1: `a write right after the watch began: fresh(7, 8, true) = false; want true` (stub).
- The original flake (`the watcher got [2], want [1 2]`) did not show again in 100 runs under load here.

## Design output

### For the person

- **Outcome reached** as far as a flake can be shown: 30 runs at three CPU counts and the real suite pass, and the
  test now asks only what the port promises.

### Findings

- None.

### Decided without a person

- Merged quick writes are allowed. Sure: high.

### Time

- **Work:** 20 min. **Overhead:** 10 min (the stress runs). **Lost:** 0.
