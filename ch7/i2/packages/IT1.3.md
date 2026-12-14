---
id: IT1.3
title: Get and put an item
group: IT1
kind: feature
serves: [C10]
in: [IT1.1]
where: [se/internal/items/item.go]
---
# IT1.3 Get and put an item

## What the package does

It makes the Items element answer `items/get` and `items/put` on the hub. `items/get` reads one item by path from
the warm index of IT1.1. `items/put` writes an item in a path that the caller owns, or the answer fields of a
returned form. A writer that is not the owner of the path is refused with cause, expectation and remedy (Q5), and
nothing is written. A written item is in the index at once.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | A `Server` holds the index, the files port and a template check. `Serve(port)` binds it to `items/get` and `items/put` on the port of the instance `items`. `Raw(bytes)` reads an ask strictly, as the hub does. | The contract names Items as the responder of both. `Raw` gives the test "refuses a newer major version", as LOG1.1's `AppendRaw` does. | Methods on `Index`: the index has no files port and no template check; the write is not a query. |
| P2 | The proof of the writer is the hub's stamp `source`: the port stamps its own instance on every ask, so a caller cannot name another. Items checks it against the owner rule of the contracts (choices of `contracts.cue`): learn writes `docs/findings/` and `docs/retro/`; benchmark `tools/benchmark/history/`; process the rest of `docs/`; pages only the answer fields of a returned form. | `assume` of `items/put` keys the owners on `source`. The hub sets `source`, so it is a proof, not a claim. | The actor or the session: a person or a worker is no element, and a session proves nothing. The files module's owner table alone: it holds iteration 1's element names and not these paths. |
| P3 | The write goes through `sio.Files.Update` (one whole file, under the file's lock), by the owner of the path (`Owners`). No `vc/write`: the commit is the caller's later step. | The contract's examples script no calls (`calls: []`). Today's files port gives whole-file writes, locks and owned paths (IT1 D3). | `vc/write commit` per put: not in the contract, and a commit per form answer floods the history. |
| P4 | `Owners()` gives the owner rule as a `files.Owners` table. A files port with it refuses a wrong writer too, so there are two locks: Items' check with the contract's text, and the port's. | IT1 D3: "the files port refuses a path the owner does not own". | One lock only: a bug in Items' check would write. |
| P5 | A put merges `fields` into the front matter, key by key, and keeps the other keys and their order. It sets `template`. A given `body` replaces the body; no `body` keeps the old body. A new path gets a new file. | A writer that sets one field does not delete the others. Pages sends only answer fields and no body. The YAML node keeps the person's order and comments. | Replace the front matter whole: a form answer would delete the item's own fields. |
| P6 | The template check is a function in the options (`Check`), until PS2.2 builds the templates. With none, every answer is allowed. A put that the check does not allow is written, answered, and gives an error finding `items.template@<path>` in `findings/items`. | The error case "an answer the template does not allow" ends in an answer and writes `findings/items` (contract choices). PS2.2 owns templates. | A refusal: the contract asks for an answer and a finding. A template reader here: PS2's work. |
| P7 | Items keeps its put findings per path and writes them as the value of `findings/items`. A later put of the same path that passes clears its finding. | `findings/items` is a set keyed by `id`, and Items is its writer. IT1.5 adds its link findings to the same set. | A finding per put that never goes away: a fixed answer would stay an error. |
| P8 | The checks of `assume`: only the args the contract names, each of its type; `source` is one of the four; the path is clean, relative, in the repository and ends in `.md`. `items/get` of a path that is no item is refused. | Q5 for every refusal; `docs/findings/../requirements/F12.md` must not pass as learn's path. | Clean the path and go on: a caller would not see its mistake. |
| P9 | The answer is the item as the index holds it after the write: path, template, hash (SHA-256 of the bytes), fields and body. | `guarantee: #Item`; the same hash as `Index.Hash`, the step state input. | A short hash as vc/read gives: two hashes for one file. |

## Ports and message types

- Answers `items/get` and `items/put` (`request` → `item`) on `sio.HubPort`; writes `findings/items` (`finding`).
- Uses `sio.Files` (`Update`, `Read`) for the write.
- Types: `msg.Request`, `msg.Item`, `msg.Finding`, `msg.Refusal`.
- The fake hub gets `AskAs(instance, name, ask)`: a test asks as a given caller, so the stamp names it.

## Tests

`se/internal/items/item_test.go`, the fake hub, the files fake, an index made from the project files:

- G1 to G4 contract `items/get` "Answers example" (open WP-12, the design input of WP-12, open WP-14, the review
  of gate 6): the ask of contracts.json, asked by pages; the answer meets `#Item` and the example; no calls.
- G5 contract `items/get` "Refuses a newer major version": the first example's ask with v: 2 is refused with Q5.
- G6 `items/get` of a path that is no item is refused with Q5.
- P1 contract `items/put` "Answers example 'a field report without an issue'": the answer meets `#Item` and the
  example; the file holds the fields, the template and the body; the index holds it; no calls.
- P2 (the card) contract `items/put` "Refuses error case 'a path the caller does not own'": the contract's cause,
  expectation and remedy; nothing is written. The same for each writer outside its paths, for pages with a body,
  for a path with `..`, for a non-Markdown path and for an instance that is not a writer.
- P3 contract `items/put` "Answers error case 'an answer the template does not allow'": the answer names the path;
  `findings/items` holds an error finding of the path; a later allowed answer clears it.
- P4 contract `items/put` "Refuses a newer major version": refused with Q5; nothing is written.
- P5 a put keeps the other front matter keys, their order and the body; `items/get` then gives the new hash.
- P6 the files port refuses a writer that its table does not name; the refusal comes back with Q5.
- P7 a caller that names another `source` in its ask is still checked as itself: the hub stamps it.

## Red

The tests ran first against a stub `item.go`: `NewServer`, `Serve` and `Raw` did nothing, `Owners` gave no table.

- G1 to G4 `TestContractItemsGetAnswersExamples`: `the answer: refused: no responder answers items/get` (one line
  per example).
- G5, P4 `TestContractItemsRefuseNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got no
  refusal` (twice).
- G6 `TestItemsGetMissing`: `the cause "no responder answers items/get" names no path`.
- P1 `TestContractItemsPutFieldReport`: `the answer: refused: no responder answers items/put`.
- P2 `TestContractItemsPutRefusesNonOwner`: `the refusal is not the contract's: refused: no responder answers
  items/put`, and `no writer: got no refusal`.
- P3 `TestContractItemsPutTemplateFinding`, P5 `TestItemsPutMerges`: `the answer: refused: no responder answers
  items/put`.
- P6 `TestItemsPutFilesPortRefuses`: `the cause "no responder answers items/put" is not the files port's`.
- P7 `TestItemsPutSourceIsTheStamp`: `the cause "no responder answers items/put"`.

The first run of the tests failed in the test itself: the reader of contracts.json took each request as a map of
examples. It was fixed before the red run above. After the build, P3 failed once: the finding had no `line`, which
the fixture of `findings/checks` carries. The test now uses its own fixture (see Output).

A mutation check after green: with the owner check off (every source writes as the path's owner), P2 fails:
`want a refusal ... got no refusal`, `the refused put changed the file`, and one line per writer outside its paths.
The cases "learn out by dots", "learn absolute", "not Markdown", "no fields" and "an unknown arg" still pass under
this mutation, because the path and args checks refuse them first.

## Design output

**Built.**

- `se/internal/items/item.go`: `Server` (`NewServer`, `Serve`, `Ask`, `Raw`), `Owners`, `Check`, and `Index.set`.
  `Serve` binds `items/get` and `items/put` on the port. A put checks the args, the path and the owner. It then
  merges the fields into the front matter in one `Files.Update`, puts the new entry in the index, runs the
  template check and writes `findings/items` when its findings changed.
- `se/internal/hub/fakehub/fakehub.go`: `AskAs(caller, name, ask)`, so that a test asks as a given instance and
  the stamp names it.
- `se/internal/msg/kit/fixtures/finding/an-answer-the-template-does-not-allow.yaml`: the finding of the error case.
- Tests: `se/internal/items/item_test.go` (G1 to G6, P1 to P7). The asks come from contracts.json (embedded in
  package hub), not from copies.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `go test -race ./internal/items/` passes. No door changed.

**Differences from the design input.**

- P6: the check gets the fields of the put, not the whole item. A form answer is checked, not the item's own
  fields. PS2.2 decides what the real check reads.
- P3: the files port of the tests has the table of `Owners()`. The `files.Default()` table of `se` main does not
  have it yet (see findings).
- `Index.set` calls `derive`, which is O(n). At 50,000 items a put costs one full derive (0.25 s, measured in
  IT1.4).

**Findings for later packages.**

- **The daemon or HUB1.** `files.Default()` holds iteration 1's owners (`docs/changes/` is "E2 Session and state").
  The contract's owners (`Owners()`) must join it where `se` main builds the files port. Where both name a path
  (`docs/changes/`, `docs/decisions/`, `docs/raid.md`, `docs/retros/`), the longer key wins, so process cannot
  write those paths through `items/put`. Someone must decide which table holds.
- **IT1.2.** A put changes the index but does not publish `items/changed`. The watcher sees the write as an outside
  edit and publishes it, or IT1.2 calls its publish from `Index.set`. `set` marks the path as a working-tree path.
- **IT1.5.** `findings/items` has one writer, the instance items. `Server` writes the whole set of its put
  findings. IT1.5 must merge its link and YAML findings into the same write; one writer function for the value.
- **PS2.2.** Give a `Check` to `NewServer`. Today a nil check allows every answer.
- **Whoever wires Items (D1).** `Start` gives the index, `NewServer(x, files, check).Serve(port)` answers. Nothing
  starts it yet.
- A put is not committed. The caller (a worker, the process element) commits through `vc/write`.

## Open

1. **Pages and a new path.** The error case "an answer the template does not allow" names no project file. This
   package refuses a pages put on a path that is not in the index ("a returned form" exists). The contract test
   seeds the review first. Question: may pages make a new item, or is the existence check right? Confidence:
   medium.
2. **The template check for other writers.** A put by learn, process or benchmark that the template does not allow
   is written too, with a finding, as for pages. Question: should those be refused instead? Confidence: medium.
3. **Two owner tables.** See the finding for the daemon. Question: does the contract's table replace the old one
   for `docs/`?
4. **Merge, not replace.** A put merges its fields into the front matter and never deletes a key. A writer cannot
   remove a field. Question: is a removal needed (for example a field set to null)? Confidence: medium.
