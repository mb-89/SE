---
id: IT1.4
title: Link index
group: IT1
kind: feature
serves: [Q21.b]
in: [IT1.1]
where: [se/internal/items/links.go]
---
# IT1.4 Link index

## What the package does

It answers the links to and from an item from the warm index, as a vault tool such as Obsidian does (Q21.b). The
links from an item are in each entry since IT1.1. This package adds the links to an item (backlinks): a reverse
map that the index builds when it derives its lookups. Both answers come from memory, within 100 ms at 50,000
items.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | The reverse map is built in `derive`, from the resolved target of each link, keyed by the path it reaches. `derive` calls one function of `links.go`; the map is a field of `Index`. | IT1.1's finding: "IT1.4 needs a reverse map built in `derive`". Every change of the index (start, reconcile, IT1.3's put, IT1.2's update) runs `derive`, so the map is never stale. | A scan of all entries per query: O(n) per backlink query, 50,000 resolves. A map kept up to date per link: two places that must agree. |
| L2 | `Backlinks(path)` gives the links that reach the item, sorted by the item they come from, then by target. `Links(path)` (IT1.1) stays the links from it. `Linked(path)` gives both. | One answer for "the links to and from an item"; the two parts are the queries of Q21.b. | A new query type with filters: IT3.2's work. |
| L3 | A link is counted once per place where it stands: two links from A to B give two backlinks of B. An anchor or an alias (`[[B#part|text]]`) reaches B. | The same rule as `Links`, so the two directions agree. | Distinct pairs only: a later count of links (IT2) would differ from the text. |
| L4 | A link to no item has no backlink entry. `Broken` (IT1.1) keeps giving them. | An item that does not exist has no page to show backlinks on; IT1.5 reports these links from `Broken`. | A map keyed by the unresolved target: no reader needs it now. |
| L5 | The answers are copies; a caller cannot change the index through them. | The index is read at the same time by many askers. | Shared slices: a caller could change them. |

## Ports and message types

None. The queries are Go calls on `Index`. No standard name answers them yet: `items/query` (IT3.2) will.

## Tests

`se/internal/items/links_test.go`, indexes made in memory:

- K1 links both ways on a sample project: by path, by path without `.md`, by id, by a file name, with an anchor and
  an alias; a link to a missing item; a link to the item itself; two links from one item to another.
- K2 the backlinks follow a change: after a put (IT1.3's `set`) removes a link and adds another, the backlinks
  of both targets change.
- K3 a restart gives the same backlinks: an index made from the saved entries equals the first.
- K4 the answers are copies: a change to an answer does not change the index.
- K5 (the card, timed) at 50,000 items with three links each and one item linked by 5,000: the links from an
  item, the links to it, and the links to the item with 5,000 backlinks each answer within 100 ms, asserted with a
  margin of half. The test reports the times and the time of `derive`. Not asserted under `-race`.

## Red

The tests ran first against a stub `links.go`: `Backlinks` and `Linked` gave nothing.

- K1 `TestLinksBothWays`: `links from docs/a.md:` and `links to docs/a.md:` with an empty answer, one pair of lines
  per item.
- K2 `TestBacklinksFollowAPut`: `links to docs/b.md after the put: []; want [{docs/a.md B docs/b.md}]`.
- K4 `TestBacklinksAreCopies`: `no links to docs/c.md`.
- K5 `TestLinksBothWaysAtFiftyThousand`: `links from an item: wrong answer`, `links to an item: wrong answer`,
  `links to the item with 5,000 backlinks: wrong answer`.
- K3 `TestBacklinksAfterRestart` passed against the stub: nothing equals nothing. It guards a later change, and
  says nothing on its own.

After the build, K1 failed for a fault of the test: `[[c]]` names two files (`docs/c.md`, `docs/sub/c.md`), so
it reaches no item, as IT1.1's resolve rule says. The sample now links `[[docs/sub/c]]` twice and `[[lonely]]` by
file name, and keeps `[[c]]` as a link to no item.

A mutation check after green: with the reverse map built only once (not again in `derive`), K2 fails:
`links to docs/sub/c.md after the put: [{docs/a.md C-id ...} ...]; want the two of docs/b.md`.

## Design output

**Built.**

- `se/internal/items/links.go`: `deriveLinks` (the reverse map), `Backlinks(path)` and `Linked(path)`.
- `se/internal/items/index.go`: two lines. `Index` has the field `back`, and `derive` calls `deriveLinks` last.
- Tests: `se/internal/items/links_test.go` (K1 to K5).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `go test -race ./internal/items/` passes.

**Times in this container** (50,000 items, three links each, 5,000 links to one item; in memory):

| Case | Time | Asserted | Budget |
|---|---|---|---|
| Links from an item | 4 µs | 50 ms | Q21.b 100 ms |
| Links to an item | 2 µs | 50 ms | Q21.b 100 ms |
| Links to the item with 5,000 backlinks | 0.2 ms | 50 ms | Q21.b 100 ms |
| `derive` of 50,000 items, the reverse map included | 0.25 s (0.17 s without the map) | no | none |

Under `-race` the times are not asserted (`raceOn`).

**Differences from the design input.** None. IT1 D2 and DEC-4a hold: the map is derived, never stored in an item or
in the saved index.

**Findings for later packages.**

- **IT1.2 and IT1.3 (cost of a change).** `derive` rebuilds every lookup and the reverse map: 0.25 s at 50,000
  items. A put (IT1.3's `set`) and a watcher update pay it per change. Q21.d gives one second from disk to answer.
  At 50,000 items, a burst must derive once, or derive must change only the entries that moved. The reverse map is
  the easy part: remove the links of the old entry and add those of the new one. The id and name lookups can make
  other links resolve again, so that case needs a full derive.
- **IT1.5.** `Broken` gives the links to no item; `Backlinks` never lists them. A deleted item's former backlinks
  show in `Broken`, with the target as written.
- **IT3.2 (`items/query`).** A link query is `Linked(path)`. The filter language needs a form for "links to" and
  "links from".
- **IT2.1.** A named value shows at every linked use: `Backlinks` of the item that names the value gives the uses.

## Open

1. **Ambiguous names.** `[[c]]` reaches no item when two files are named `c.md` (IT1.1's resolve, as Obsidian
   does it without a folder). It shows in `Broken`. Question: should IT1.5 report it as "ambiguous", not
   "missing"? Confidence that the resolve rule is right: medium.
