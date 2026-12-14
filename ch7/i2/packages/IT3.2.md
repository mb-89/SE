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

## For the person

1. **SE runs Bases filters itself.** `items/query` takes a template and a filter text (the short form or Bases,
   IT3.1) and answers the matching items, sorted by path. Today nothing answers `items/query`.
2. **Not every Bases function runs.** Dates and times (`now()`, `today()`, `date()`, `duration()`, `file.mtime`,
   `file.ctime`, `file.size`) and the display functions (`html`, `image`, `icon`, `escapeHTML`, `random`) are
   refused with their place. The index holds no file times; a later package can add them. Rejected: read the times
   from the disk per query (too slow at 50,000 items).
3. **Question: which way is "downstream"?** I take the plain meaning: `se.upstream` of an item lists what it links to,
   step by step; `se.downstream` lists what links to it. So "everything derived from CR-4" is `se.upstream: CR-4`.
   DEC-U5's example `downstream: CR-4` would read the other way. Say if you want the DEC-U5 reading.
4. **A filter that fails on one item does not match that item**, as in Obsidian. For example `priority > 2` on an
   item whose priority is a text. The query does not stop. Rejected: refuse the whole query (one bad item would
   hide all others).
5. **`se status <filter>` moves to the new filter.** The old filter package (`se/internal/filter`) goes (DEC-U52).
   `se status S` keeps working; `se status` also takes Bases now. Risk: low, the old cases are ported as tests.
6. **Left out:** a shell command or session tool of its own for queries (C62-12 dropped `se items`). The cockpit
   filter box (PG5) and `cfg get <query>` (ST1.2) are the next users.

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
| Q5 | `se.text` is the lower-case text that `Index.Search` reads (id, fields, body). `se.upstream` is every item that the item reaches by its links, step by step; `se.downstream` is every item that reaches it. Each is a list of paths and ids. | IT3.1's finding. Links point from the derived item to its source, so "up" is the plain reading. | DEC-U5's reading (`downstream: CR-4` for what is derived from CR-4): see "For the person" 3. |
| Q6 | `se.upstream` and `se.downstream` are computed only when the filter names them, once per index generation, and kept with `Index.State` (Q21.e). | A closure of 50,000 items is costly; most filters never need it. | Compute them in `derive`: every change would pay for it. |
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
- Q-7 `TestTraceFields` (Q5, Q6): `se.upstream` and `se.downstream` over a chain and a loop; computed once for two
  queries with no change between them, again after a put.
- Q-8 `TestQueriesAtFiftyThousand` (Q21.b): at 50,000 items, a search (`doors`), a link query
  (`file.hasLink("docs/hub.md")`) and a state query (`status: done`) each answer within 100 ms, asserted with a
  margin of half, as IT1.4 K5 does. Not asserted under `-race`. The state query is a query on a stored field; a
  query on a derived state waits for its owner.

`se/internal/cli/`: the old filter cases of `se status` (from `se/internal/filter/filter_test.go` and the AB5.2
tests) pass on the new filter, then the old package is deleted.

## Open

None that blocks the build. "For the person" 3 is a choice with a default: I build the plain reading unless the
person says otherwise.
