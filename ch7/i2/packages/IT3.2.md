---
id: IT3.2
title: Queries over the index
group: IT3
serves: [IF4.e, Q21.b]
in: [IT3.1, IT1.4]
where: [se/internal/items/query.go]
estimate_min: 240
---
# IT3.2 Queries over the index

Outcome: a page, a check, the work queue or an agent's tool asks Items for "the items that match this filter", in
the short form or in Bases, and gets them from the warm index within 100 ms at 50,000 items.

## Versions

| v | What changed |
|---|---|
| v1 | First design. |
| v2 | The person's answer on "downstream": the trace fields are `se.downstreamOf` and `se.upstreamOf`; a new DEC-U5 example. |
| v3 | Blessed with a note on file times; built. Output added. |
| v4 | Changed after send-back: every Markdown file is found by `items/query`, with or without front matter or template. `#Item` allows an empty template. |

## For the person

1. **Answer to your note:** downstream follows the V model and the chapter order. `se.downstreamOf: CR-4` lists
   everything downstream of CR-4: the later items that derive from it. See item 4 and the new DEC-U5 example below.
2. **SE runs Bases filters itself.** `items/query` takes a template and a filter text (the short form or Bases,
   IT3.1) and answers the matching items, sorted by path. Today nothing answers `items/query`.
3. **Not every Bases function runs.** Dates and times (`now()`, `today()`, `date()`, `duration()`, `file.mtime`,
   `file.ctime`, `file.size`) and the display functions (`html`, `image`, `icon`, `escapeHTML`, `random`) are
   refused with their place. The index holds no file times; a later package can add them. Rejected: read the times
   from the disk per query (too slow at 50,000 items).
4. **Downstream follows the chapter order.** B is downstream of A when B derives from A: B links to A, directly or
   through other items. SE gives two lists. `se.downstreamOf` holds the items that an item is downstream of.
   `se.upstreamOf` holds the items it is upstream of. Everything downstream of CR-4: `se.downstreamOf: CR-4`.
   Risk: SE reads only the links, not the chapter. A link from an early item to a later one counts the wrong way.
5. **A filter that fails on one item does not match that item**, as in Obsidian. For example `priority > 2` on an
   item whose priority is a text. The query does not stop. Rejected: refuse the whole query (one bad item would
   hide all others).
6. **`se status <filter>` moves to the new filter.** The old filter package (`se/internal/filter`) goes (DEC-U52).
   `se status S` keeps working; `se status` also takes Bases now. Risk: low, the old cases are ported as tests.
7. **Left out:** a shell command or session tool of its own for queries (C62-12 dropped `se items`). The cockpit
   filter box (PG5) and `cfg get <query>` (ST1.2) are the next users.

## Changes at bless

The person blessed v2 with a note: "not 100% sure about ctime and mtime. accepted for now, maybe revisit later". The
design stays as it is. File times are under "Open" as a point to revisit.

## What the package does

It runs a filter tree of IT3.1 over each item of the warm index and answers the items it matches. It gives each
item the values a Bases filter reads: its front matter properties, `file.*` and SE's own `se.*` fields. It answers
the hub request `items/query` for every module that the wiring lets ask it. It moves `se status` from the old
filter to the new one and deletes the old filter.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Ask for items | Pages, Process steps, Checks, Work queue, Help, Benchmark (`wiring.yaml`: `<instance>.query`) | hub request `items/query`, answered by instance `items` | `request{v: 1, kind: "items/query", args: {template?: text, filter?: text}, actor, session}` | one `item{path, template, hash, fields, body}` per match, sorted by path (`#Items`); or `refusal{cause, expectation, remedy}` (Q5) |
| Run a filter in process | the Items responder; later ST1.2 (`cfg get`) and any list in Go | Go: `items.Query(x *Index, template, filter string) ([]Entry, error)` | as above | the matching entries; `*filter.Error` for a bad filter |
| Run a tree over any record | `items.Query`, `se status` | Go: `filter.Run(n Node, r Record) (bool, error)`, `filter.Record` interface | a tree and one record | match or not; an error only for a function SE does not run |
| Filter the status counts | the person in the shell, an agent in a session | CLI `se status [filter]`, session `/se:status [filter]` (unchanged command) | the filter text; one letter is `kind: <letter>` (AB5.2) | the counts that match, as today |

The answer to a refusal of a bad filter names the column, for example: cause `column 12: this bracket is not
closed`, expectation `a filter in the short form or in Bases`, remedy from IT3.1's `Error`.

No new command, MCP tool, NATS subject, file or HTTP route. No contract change: `items/query` is in
`contracts.cue` as it is.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Q1 | Code in two places. The evaluator is `se/internal/items/filter/run.go`: pure, over a `Record` interface. `se/internal/items/query.go` binds an `Entry` to a `Record`, runs the index, and answers `items/query`. | `se status` filters rows that are no items; it must not import the index. The card's `where` holds the query; the evaluator sits beside the tree it runs. | All in `query.go`: `se status` would import the index. |
| Q2 | Values are Bases types: null, boolean, number, text, list, object, link, file, regular expression. A missing property is null. Comparison follows JavaScript: `==` with no type change, `<` on numbers or texts only. | Bases functions "follow JavaScript behavior" (IT3.1 B5). | Go's own comparison: `"2" == 2` would differ from Obsidian. |
| Q3 | A run error on one item (a method on the wrong type, a null) makes that item not match. A function SE does not run is refused before the run, with its place. | Obsidian drops the item and goes on. A function SE does not run fails on every item, so it is a fault of the filter. | Refuse the whole query on the first type error. |
| Q4 | SE runs: `if`, `list`, `number`, `link`, `file`, `max`, `min`; text, list, object and any-type methods of the Bases page, `filter` and `map` with `value` and `index`, `reduce` with `acc`; `file.name`, `path`, `folder`, `ext`, `basename`, `tags`, `links`, `backlinks`, `properties`, `hasTag`, `hasLink`, `hasProperty`, `inFolder`, `asLink`, `linksTo`. | What the short form gives, the link queries of Q21.b, and the forms of the spike's mapping. | Dates and times now: the index holds no file times, and a test needs the clock port; a later package. |
| Q5 | `se.text` is the lower-case text that `Index.Search` reads (id, fields, body). `se.downstreamOf` lists every item that the item reaches by its links, step by step: the items it derives from. `se.upstreamOf` lists every item that reaches it: the items that derive from it. Each list holds paths and ids. | IT3.1's finding. The person: downstream follows the V model and the chapter order, and a later item links to its source. The name says the direction, so `se.downstreamOf: CR-4` reads "downstream of CR-4". | `se.upstream` and `se.downstream` as the item's own lists: "downstream of CR-4" would read `se.upstream: CR-4`. A check of the chapter of each item: the index holds no chapter. |
| Q6 | `se.downstreamOf` and `se.upstreamOf` are computed only when the filter names them, once per index generation, and kept with `Index.State` (Q21.e). | A closure of 50,000 items is costly; most filters never need it. | Compute them in `derive`: every change would pay for it. |
| Q7 | `template: x` matches the template `x` and `x/<version>`. An empty filter matches all items of the template; no template means every item. | The contract example (`template: requirement` answers `requirement/...`); DI1.1's rule (`designinput.Applies`). | Exact template only: a version bump would hide items. |
| Q8 | The filter text is read with `filter.Box`, so it is the short form or Bases. `filter.BoxWith(text, short)` is added to IT3.1's package: a hook that turns one bare word into `name: value`. | `se status S` needs its one-letter words (AB5.2) in the new language. | Keep the old filter for `se status`: two languages, against DEC-U5 and DEC-U52. |
| Q9 | `se status` moves to `filter.BoxWith` and `filter.Run`. Then `se/internal/filter` is deleted. | DEC-U52: a new path replaces the old one. The old package is the last user of the old language. | Leave it for a later package: two filter languages in one build. |
| Q10 | The answer of `items/query` is the item as `items/get` gives it (`derived`), sorted by path. | One item shape for every reader. | A list of paths only: every caller would ask `items/get` per item. |

## Ports and message types

- Answers `items/query` (`request` → `item`) on the port of instance `items`. The `Server` of IT1.3 adds it next
  to `items/get` and `items/put`.
- Calls no port. The query reads only the warm index in memory.
- Contract rows of IT3.2 (`verification.md`): `items/query` 2. Both are built: "Answers example 'the interface
  requirements'" and "Refuses a newer major version".

## Tests

`se/internal/items/filter/run_test.go`:

- R1 `TestShortFormRuns`: each short form of IT3.1's P-1 runs over sample records and matches the expected ones;
  case is ignored; `name: value` does not match a record without the property.
- R2 `TestBasesValues`: comparison, arithmetic, `==` with no type change, null, lists, `if`, `filter`, `map`,
  `reduce`, the text and list methods.
- R3 `TestRunErrorDoesNotMatch` (Q3): `priority > 2` on a text, `x.lower()` on a number: no match and no stop.
- R4 `TestUnrunFunctionRefused` (Q4): `now()`, `file.mtime`, `html("x")`: a `*filter.Error` with the place.
- R5 `TestBoxWithShortWords` (Q8): `S` reads as `kind: S`; `S or P`; a word the hook declines stays a word.

`se/internal/items/query_test.go`, an index made in memory:

- Q-1 `TestContractItemsQueryInterfaceRequirements`: the contract example; the answer meets `#Items` and the
  example.
- Q-2 `TestContractItemsQueryRefusesNewer`: the example's ask with v: 2 is refused with Q5.
- Q-3 `TestOneFilterSameItems` (the card): the same filter, asked by three instances (pages, work, checks) over
  the hub, in the short form, in its stored Bases form and as a `.base` YAML filter, gives the same items.
- Q-4 `TestTemplateMatchesVersions` (Q7): `requirement` answers `requirement` and `requirement/3`, not
  `requirements`.
- Q-5 `TestBadFilterRefused`: a bad filter gives a refusal whose cause names the column; an unknown arg is refused.
- Q-6 `TestFileAndLinkFields`: `file.name`, `file.folder`, `file.inFolder`, `file.hasTag`, `file.hasLink`,
  `file.backlinks`, `linksTo` on a sample with tags and links.
- Q-7 `TestTraceFields` (Q5, Q6): over a chain idea, use case, requirement, test, code and a loop,
  `se.downstreamOf: CR-4` gives the test and the code, `se.upstreamOf: CR-4` gives the idea and the use case; computed once for two
  queries with no change between them, again after a put.
- Q-8 `TestQueriesAtFiftyThousand` (Q21.b): at 50,000 items, a search (`doors`), a link query
  (`file.hasLink("docs/hub.md")`) and a state query (`status: done`) each answer within 100 ms, asserted with a
  margin of half, as IT1.4 K5 does. Not asserted under `-race`. The state query is a query on a stored field; a
  query on a derived state waits for its owner.

`se/internal/cli/`: the old filter cases of `se status` (from `se/internal/filter/filter_test.go` and the AB5.2
tests) pass on the new filter, then the old package is deleted.

## Trace filter and the new DEC-U5 example

- Everything downstream of CR-4, short form: `se.downstreamOf: CR-4`. SE stores it as
  `se.downstreamOf.toString().lower().contains("cr-4")`. Like every short form it is "contains": it also finds
  CR-40. The exact Bases form is `se.downstreamOf.contains("CR-4")`.
- Everything upstream of CR-4: `se.upstreamOf: CR-4`.
- Proposed text for DEC-U5's "Why" (the integrator changes the record): "The trace filter also replaces a delta
  function: `iteration: 2 and se.downstreamOf: CR-4`."

## Open

1. **File times (the person's note at bless).** `file.mtime`, `file.ctime` and `file.size` are refused, because the
   index holds no file times. To revisit later: the index could keep them per entry, read through the files door,
   and the filter would read the clock through the clock port.

## Red

Each test ran first against stubs that answered "not built". Q-2 passed against the stub: `Ask` refuses a newer
version before it reaches the query. It guards a later change. Q-9 was added in the build (see Output).

- R1 `run_test.go:102: "doors and interface": not built`
- R2 `run_test.go:138: "priority >= 2": not built`
- R3 `run_test.go:151: not built`
- R4 `run_test.go:181: "file.mtime > now()": not built; want a refusal at column 6`
- R5 `run_test.go:204: "S": not built`
- Q-1 `query_test.go:58: the answer: refused: not built. Expected: . Remedy: .`
- Q-3 `query_test.go:109: the answer: refused: not built. Expected: . Remedy: .`
- Q-4 `query_test.go:125: not built`
- Q-5 `query_test.go:141: kit: the refusal has no expectation, remedy (Q5): refused: not built.`
- Q-6 `query_test.go:173: file.hasLink("IF4"): not built`
- Q-7 `query_test.go:203: se.downstreamOf: CR-4: not built`
- Q-8 `a search: 0 items, not built; want 50`, `a link query: 0 items, not built; want 50000`,
  `a state query: 0 items, not built; want 5000`

## Design output

Outcome: a page, a check, the work queue or an agent's tool asks Items for "the items that match this filter", in
the short form or in Bases, and gets them from the warm index within 100 ms at 50,000 items. **Reached**, with no
limit: every Markdown file of the index is in the answer, with or without front matter.

### For the person

1. **Built as blessed.** `items/query` answers the items that a filter matches, sorted by path, for every module
   that the wiring lets ask. `se.downstreamOf: CR-4` gives everything downstream of CR-4.
2. **The deviation is gone (your send-back).** No front matter and no template are needed. A plain note is found
   by an empty filter and by `file.name`, `file.*` and `se.*` filters. It has no properties. A template in the ask
   still narrows to that template's items. `#Item` now allows an empty template.
3. **`se status` takes the new filter.** `se status S` works as before, and `se status count >= 2` works now. The old
   filter package is deleted. A bad filter now names its column: "column 1: this bracket is not closed".
4. **Fast enough with room:** at 50,000 items a search, a link query and a state query each count 105 to 193
   million instructions, against 472 million for 50 ms (half of Q21.b's 100 ms).
5. **File times stay refused**, as blessed. They are under "Open" to revisit.

### What was built, and where

- `se/internal/items/filter/run.go`: the evaluator. `Record`, `Link`, `Check` (refuses what SE does not run, with
  its place), `Names`, `BoxWith`, `Run`, and `Runner` (one tree over many records, with its memory kept).
- `se/internal/items/filter/short.go`: the short form takes an optional hook for one bare word (`BoxWith`).
- `se/internal/items/query.go`: `Query`, the record of an entry (front matter, file fields, tags, links,
  backlinks, `se.text`, the trace), the trace kept per index generation, and the responder of `items/query`.
- `se/internal/items/item.go`: the `Server` answers `items/query` next to `items/get` and `items/put`.
- `se/internal/items/index.go`: the index keeps its paths in order per generation, for the queries.
- `ch6/i2/contracts/contracts.cue` and `se/internal/msg/check.go` (v4): `#Item.template` may be empty.
- `se/internal/items/watch.go` (v4): `items/changed` also carries files with no template.
- `se/internal/cli/line.go`: `se status` runs the new filter. `se/internal/filter/` is deleted (DEC-U52).
- Tests: `filter/run_test.go` (R1 to R5), `items/query_test.go` (Q-1 to Q-9), two new cases in
  `cli/line_test.go` (`kind == "S"`, `count >= 2`).

### How it differs from the design input

- **`#Item` allows an empty template (v4, after send-back).** In v3 the hub refused an item with no template, so
  the answer left out such files. Now `template` in `contracts.cue` is `string`, not `#Text`, and `msg.Item.Check`
  accepts "". The answer of `items/query` and the value `items/changed` hold every file of the index. Q-9
  (`TestPlainNoteFound`) shows it: an empty filter, `file.name`, `file.basename`, `file.inFolder` with `se.text`,
  and a bare word find the plain note; `template: note` leaves it out. Red before the fix:
  `query_test.go:144: map[filter:file.name: plain]: []; want [notes/plain.md]`.
- **A `LinkHolder` interface and a `Runner`.** The first count of the link query was 475 million instructions, over
  the budget of 472 million. Most of it was memory: each item made 13 allocations. Now `file.hasLink` reads the
  reverse map of IT1.4 through a set built once per query. A `Runner` keeps the literals and the resolved links
  between items, and the args of the calls go on one stack. The counts went down to 105 to 193 million.
- **Body tags.** `file.tags` gives the front matter `tags` and the `#tags` of the body, without `#`. `hasTag("x")`
  also matches `x/y`, case ignored, as Obsidian does.
- **The old filter's `details:` field is gone.** No test or caller used it.
- **The refusal text of `se status`** changed from "is not complete" to the place and cause of IT3.1's error.

### Findings for later packages

- **DI1.1 (design input check).** The preliminary design inputs have no template. They are now in `items/changed`
  and in the answer of `items/query`. An ask with `template: design-input` still leaves them out. DI1.1 asks with
  no template and keeps the items that `designinput.Applies` accepts, or filters `file.folder: design-input`.
- **IT1.2 Open 2 is half answered.** A file with no template is now in `items/changed`. A deleted item is still not
  in it: `#Item` has no form for "gone".
- **Readers of `#Item`.** An item can now come with `template: ""`. A reader that picks a template by name (pages,
  forms) must treat "" as "no template", not as an error.
- **PG5 (cockpit frame), ST1.2 (`cfg get`).** Use `filter.BoxWith` and `filter.NewRunner` for any list that is
  not items. A row gives its fields through `filter.Record`; see `countRow` in `se/internal/cli/line.go`.
- **IF4.e end test (PG5).** Q-3 shows the same items for three asking modules and three forms of one filter. The
  test through the shell, the session and the cockpit together is still PG5's.
- **Scale of the trace.** `se.downstreamOf` and `se.upstreamOf` are worked out per item on first use and kept per
  index generation. A filter over all items in a densely linked project walks the whole graph once per item. No
  budget is asserted for it.
- **Contains in the short form.** `se.downstreamOf: CR-4` also finds CR-40. The exact form is
  `se.downstreamOf.contains("CR-4")`. The cockpit could offer the exact form.

### Merge check

`git merge` of `claude/happy-tesla-va0d5i-night` (IT2.3 among others): one conflict in `se/internal/items/index.go`,
where both sides added fields to `Index`. Both were kept. PS2.6 is not in night yet, so the heading stays
`## Output` (DEC-U80). After the merge: `gofmt -l .` gives nothing; `go vet ./...` and `GOOS=windows go vet ./...`
are clean; `go test ./...` passes in 64 packages, none failed. No door touched, so no `SE_REAL=1` run. Coverage of
`items/filter`: 72.6% of statements.

v4: a clean merge of `claude/happy-tesla-va0d5i-night`. PS2.6 is in night now, so the heading is `## Design
output`. After the fix: `gofmt -l .` gives nothing; both `go vet` runs are clean; `go test ./...` has no failed
package; `verify65.py` gives errors 0.

### Time

- **Work:** 31 minutes. Design input 12, the v2 answer 4, tests, evaluator, query, `se status` port and output 15.
- **Overhead:** 24 minutes. Reading in 15, merges and full test runs 6, reports 3.
- **Lost:** 5 minutes. Test helper names that clashed with existing tests, the rework for the template refusal and
  the instruction budget, and one failed scripted edit.
- **v4 (send-back):** work 4 minutes (red test, contract and code fix, output text); overhead 5 minutes (reading
  in, merge, full checks, report); lost 1 minute (a Bases `and` and `file.name` with no extension in the first
  test).
