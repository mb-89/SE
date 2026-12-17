---
id: IT1.2
title: Fresh within a second
group: IT1
kind: feature
serves: [Q21.d, Q21.e]
in: [IT1.1]
where: [se/internal/items/watch.go]
---
# IT1.2 Fresh within a second

## What the package does

It keeps the warm index of IT1.1 fresh while SE runs. A file watcher reports each path that changes on disk. The
Items element rereads the changed Markdown files of a burst, puts them in the index with one derive, and writes
`items/changed` on the hub. An edit reaches the answers within a second (Q21.d). A derived state is computed once
per change of the index, not once per query (Q21.e).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | The watcher is a new door, `se/internal/io/watch`: `Real` on `fsnotify` (IT1 D4), `Fake` for tests. Both give a channel of `sio.Change`: a path relative to the root, or `Lost` when events were lost. The port type is in `sio` (`io.go`). | Only doors meet the real world (the brief). One door suite runs on both. | The watch call on the files port (IT1 "How"): the files port is whole-file reads and writes; a long-lived event stream is another door. Polling the tree (IT1 D4 rejects it). |
| W2 | `Real` watches every folder under the root, except `.git`. A new folder is added at once, and the files already in it are reported. | `fsnotify` is not recursive. A file can be written before its new folder is watched. | Watch `.git` too: every commit would give hundreds of events for no item. |
| W3 | A burst: the first event of a burst arms a timer of 100 ms on the clock port. Events until then join the burst. Then the burst is read and applied. | 100 ms groups an editor's save (write, rename, chmod) and a `git checkout` into one derive. It leaves 0.9 s for the read and the derive (0.25 s at 50,000 items, IT1.4). | A quiet window that restarts on each event: a long storm would never flush, and Q21.d would fail. One derive per event: 0.25 s each at 50,000 items. |
| W4 | The clock is `sio.Clock` (`se/internal/io/clock`, C40: `After`, and `Fake` that moves only when the test moves it). CL1 (`clock/minute`) was not on the night branch at start; this package needs only `After`, which C40 has. | The brief: use the clock port. No test sleeps (C6). | A local fake clock: C40's fake already fits. |
| W5 | Ignored files stay out. A path already in the index is reread. A new path enters only when `vc/read changed` (against the base) or `vc/read files` (at the base) lists it, asked once per burst that has a new path. | IT1.1 I1: Git decides what is ignored. The watcher sees ignored files too. | A second ignore rule in Items: two ideas of "ignored". |
| W6 | `Lost` (an overflow or a watcher error) gives a rescan as at a reconcile: every path that `changed` lists, and every working-tree path, is read again. | IT1 D4: "a full rescan ... on a watcher error". The reconcile of IT1.1 is that rescan. | A full rebuild: it reads every file through Git. |
| W7 | A path counts as changed when its hash differs from the hash the watcher last saw for it (the index's hash at the watcher's start). A put of IT1.3 updates the index but not that map, so its write on disk is published too. | IT1.3's finding: a put does not publish `items/changed`. A touch with the same bytes is no change. | Compare with the index's hash: a put would never be published. Publish from `Index.set`: two publishers. |
| W8 | `items/changed` holds the items of the last burst, keyed by path; each write replaces the set. It starts empty (the default, "no change"). A deleted item is not in it: `#Item` has no form for "gone". | The value's name and default say "changed", not "all". Readers (Checks) check each item of the value. | Every item that changed since start: a reader would check them all again at each write. See Open 1 and 2. |
| W9 | A burst does not save the index file. | A restart reconciles from `vc/read changed`, which finds every edit (IT1.1 I3). A save of 50,000 entries per burst would cost more than the derive. | Save per burst (IT1.1's finding): not needed for a correct restart. |
| W10 | `Index.State(key, compute)` keeps a derived value per key and the index's generation. `derive` adds one to the generation. A query with no change between gives the kept value; `compute` runs once. | Q21.e: "two state queries with no change between them compute once". A burst with no new bytes does not derive, so the state stays. | A cache in each reader: every reader would need its own rule for "no change". |

## Ports and message types

- Reads `sio.Watcher` (new door `se/internal/io/watch`), `sio.Clock` (`After`), `sio.Files` (read only).
- Calls `vc/read` (`changed`, `files`) on `sio.HubPort`. Writes `items/changed` (`item`).
- Types: `msg.Item`, `msg.Request`.

## Tests

Element (`se/internal/items/watch_test.go`, the world of IT1.1, the watch fake, the clock fake):

- C1 contract `items/changed` "Writes example 'a hand edit of F12'": a hand edit of F12 on disk gives a value
  that holds F12 with its template and hash, within the invariant.
- C2 contract `items/changed` "Writes the default": a watcher with no change writes the empty set.
- C3 contract `items/changed` "Writes within the invariant": every message of a burst passes `kit.Sends` against
  the example's fixture, and the set is keyed by path.
- W1 (Q21.d, the card) an outside edit reaches the answers: after the event and 100 ms on the clock, `Get`, `Hash`,
  `Search` and `Backlinks` give the new text, and the hub holds the item. Before the 100 ms nothing changed.
- W2 a burst of many events derives once and publishes once; a touch with the same bytes publishes nothing.
- W3 a new file enters; a new ignored file does not; a deleted file leaves the index and is not published.
- W4 a lost event rescans: an edit with no event is found after `Lost`.
- W5 a put of IT1.3 is published by the watcher.
- W6 (Q21.e) two state queries with no change compute once; a touch keeps the state; an edit computes again.
- W7 (Q21.d, timed) at 50,000 items, the work of one burst from the timer to the publish takes at most half of the
  0.9 s left. Reported always, not asserted under `-race`.

Door (`se/internal/io/watch/suite_test.go`, fake always, real with `SE_REAL=1`):

- D1 a write to a file gives its path within a second (the real one: asserted at 0.5 s).
- D2 a new file in a new folder (two levels) gives its path.
- D3 a remove and a rename give the paths.
- D4 nothing under `.git` is reported.
- D5 `Close` closes the channel.

## Red

The tests ran first against stubs: `watch.Open` gave "not built", the fake reported nothing, `items.Watch` gave
"not built".

Door (`go test ./internal/io/watch/`, and with `SE_REAL=1`):

- D1 to D4 on the fake: `no event for docs/a.md within 500ms; got []` (one line per case, with its path).
- D5 on the fake: `the channel is open after Close`. `TestFakeLose`: `Lose gave no change`.
- D1 to D5 on the real watcher: `Open: not built`.

Element (`go test ./internal/items/`):

- C1 to C3 and W1 to W7: `Watch: not built`, from the first call of each test. This is one line for ten tests. The
  mutation checks below show that the tests fail for their own reasons.

The first build passed every test. C3 was changed before the build: an item with no template cannot be an `#Item`
(`template` is a `#Text`), so the test now expects it in the index and not in the value (see Open 2).

A mutation check after green, one at a time:

- A changed path compared with the index's hash, not the watcher's (W7 off): W5 fails, `burst {Read:1 Changed:[]
  ...}; want the put item published`.
- New paths accepted with no Git check (W5 off): W3 fails, `.se/sessions/s-41.md is indexed`.
- A kept state never old (W10 without the generation): W6 fails, `after an edit: 1 computes ...; want 2`. A state
  never kept: W6 fails, `after a touch: 3 computes; want still 1`.
- A flush per event, not per burst (W3 off): W1 fails, `the index changed before the window`, and W2 fails,
  `burst: 7 changed, 10 read; want 10 and 10`.

## Design output

**Built.**

- `se/internal/io/io.go`: the port type `sio.Watcher` and its event `sio.Change` (a path, or `Lost` with its error).
- `se/internal/io/watch/watch.go`: the door. `Open(root)` gives `Real` on `fsnotify` v1.9.0 (new dependency): it
  watches every folder except `.git`, adds a new folder at once and reports the files already in it, and turns a
  watcher error into `Lost`. `NewFake` gives `Fake` with `Emit`, `Lose`, `Write`, `Remove` and `Rename`.
- `se/internal/items/watch.go`: `Watch(x, WatchOptions)` gives a `Watcher` (`Close`). It writes the empty
  `items/changed` at start, collects a burst, reads it at the end of `Window` (100 ms on the clock port), applies it
  with one derive (`Index.apply`) and writes the changed items. `Burst` tells what each burst did (`OnBurst`).
  `Index.State(key, compute)` keeps a derived value per generation of the index.
- `se/internal/items/index.go`: two fields of `Index` (`gen`, `states`); `derive` adds one to `gen`.
- Tests: `se/internal/io/watch/suite_test.go` (D1 to D5 on the fake always and on the real watcher with
  `SE_REAL=1`, `TestFakeLose`, `TestOpenMissing`), `se/internal/items/watch_test.go` (C1 to C3, W1 to W7).
  `index_test.go`: the world keeps its bus, and `newWorldWith` takes an owner table (for W5).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `go test -race -count=3` of `items` and `watch` passes.
`SE_REAL=1 go test -race -count=3 ./internal/io/watch/` passes. `GOOS=windows go build ./...` passes.

**Times in this container.** One burst at 50,000 items, from the timer to the write of `items/changed`: 0.28 s
(asserted at 0.45 s, half of the 0.9 s that the window leaves). The real watcher reports a write in well under
the 0.5 s that the door suite asserts. So an edit reaches the answers in about 0.4 s at 50,000 items.

**Differences from the design input.**

- W8: an item with no template is put in the index but not in `items/changed`: `#Item` needs a `template`.
- The real watcher was not run on Windows; only the build was checked there.

**Findings for later packages.**

- **Whoever wires Items (IT1 D1, the daemon).** Start the index, then `Watch(x, WatchOptions{Port, Tree,
  Source: watch.Open(root), Clock})`, then `NewServer`. Close the watcher, then the door. Nothing starts it yet.
- **CL1.** This package uses only `sio.Clock.After` of the C40 module. If CL1 changes the clock port, `After` and
  the fake's `Advance` must stay.
- **IT1.5.** A burst gives the paths that changed and those that left (`Burst.Changed`, `Burst.Gone`). Link
  findings must be computed again after each burst, for the whole index: a deleted item breaks links in other files.
  `Index.State` keeps such a result until the next change.
- **IT1.1 (the cost of a change).** `derive` is still O(n): 0.25 s of the 0.28 s at 50,000 items. Q21.d holds with
  room, but a project much larger than 50,000 items would need an incremental derive.
- **Readers of `items/changed` (Checks, Process, Work, Pages).** The value is the last burst, not all items. A
  reader that needs every write must `Watch` the name, not `Read` it at intervals. A deleted item is not in it.

## Open

1. **What `items/changed` holds (W8).** Provisional decision: the items of the last burst, each write replaces the
   set. Some examples of other values give a whole project as `items/changed` (for example
   `item/project-at-gate-6.yaml`), which reads more like "every item". Question for the person: is the value the
   last burst, or every item that changed since start? Confidence: medium.
2. **An item with no template, and a deleted item.** `#Item` needs a `template` and a `hash`, so neither can be in
   `items/changed`. Provisional decision: both stay out; the index still has the file with no template. Question:
   should `#Item` allow a deleted item (for example `hash: ""` or a field `gone`)? Readers cannot see a delete now.
   This is a change of `contracts.cue`, which this package may not make.
3. **The window.** 100 ms is a guess that groups an editor's save. It is a constant, not a setting. Question: should
   it be a parameter of the registry? Confidence: high that 100 ms is safe for Q21.d.
4. **The door suite waits real time.** The real watcher needs it; the fake passes the same suite and gives its events
   at once, so it waits only in `drain` (50 ms). No element test waits on real time except for the goroutine's
   handshake (at most one second, on a failure only).
