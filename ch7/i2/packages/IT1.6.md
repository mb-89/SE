---
id: IT1.6
title: Index as its own module
group: IT1
kind: feature
serves: [DEC-U57, Q21.c]
in: [HUB1.5, IT1.1]
do: "Run the index in its own module process behind items/*, with a query cache and the watcher."
out: index module
where: [se/internal/items/]
test: "a restart reconciles from the saved index; a watcher sees an item change once"
estimate_min: 140
---
# IT1.6 Index as its own module

Outcome: an agent or a module asks the hub for items and gets a cached answer from an index that runs in its own
process, and hears of each changed item once.

## For the person

1. Answer to your note: the index leaves the hub's values. It runs as its own module process, `se module items`, a
   micro service (HUB1.6). The hub only routes the questions to it.
2. Two things, kept apart. The index is the module's private map of files on disk: path, hash, base commit, parsed
   entry. The process model is the standard names on the hub: `items/get`, `items/query`, `items/put`, `items/changed`.
3. Cache: the module keeps the answer of each query until the next change of the index. A repeated query is not
   computed again. Each answer names the index generation, so a caller can cache too.
4. Watcher: the file watcher of IT1.2 moves into the module. Each burst of file changes writes one `items/changed`.
   Any module that watches it hears each changed item once.
5. Main choice: the saved index stays a file of the module, which nobody else reads. It survives a hub stop. Rejected:
   the index in hub values, as in the version you sent back, which mixed the index with the process model.
6. Risk taken: one more process. A query goes over the hub to that process. A cold start of the module costs
   IT1.1's build time once per workspace.

## Changes after send-back

- The index is no longer in the process model. It is a module in its own process, answering through HUB1.6's
  micro endpoints (X1, X2).
- New: a query cache per index generation (X4), and the watcher writes `items/changed` from the module (X5).
- The JSON index file stays, as the private state of the module (X6). The front matter follows the renamed card,
  "Index as its own module" (DEC-U87). Estimate up from 90 to 140.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| X1 | The instance `items` runs as its own module process, `se module items`, one per workspace. It joins the hub as a client, like any module (DEC-U46). | The person: "hidden in its own module that runs on its own process". | Inside the hub process (HUB1.4's plan for elements); the index in hub values. |
| X2 | It answers `items/get`, `items/query` and `items/put` as endpoints of one micro service `items` (HUB1.6 M1). Names, subjects and message types stay as in the contracts. | Callers do not change. The hub can list it and its stats. | New request names: a contract change for nothing. |
| X3 | The index is the private state of the module: `Index` and `Entry` of IT1.1, never put on the hub. Only contract types leave the module (`msg.Item`, the query answer). | The person: the index and the process model are not the same thing. | One hub value per item (version 1). |
| X4 | Query cache: a map from the encoded ask to the answer, with the index generation. Any `apply` raises the generation and empties the map. Each answer carries `generation`. | Correct with no rule per query; the index already counts its generation (`watch.go`). | A cache with a time limit: it can give an old answer. A per-path invalidation: more code, little gain now. |
| X5 | The IT1.2 watcher runs in the module. After each burst it writes `items/changed` with the changed and removed items, once. | `items/changed` is the standard name that `pages`, `process`, `checks` and `work` already read (`wiring.yaml`). | A new subject for file events: a second name for one fact. |
| X6 | The saved index stays a file, `<state>/se/<workspace>/items/index.json`, read and written only by the module. A restart of the module reconciles from it. | It survives a hub stop (DEC-U73 holds for hub values only). The file is now a private detail. | Hub values in memory: a full build after each hub stop. |
| X7 | The hub starts the module on the first request to an `items/*` name and keeps it while the workspace is in use. The module stops at the hub's idle exit. | DEC-U46; HUB1.4's start on first use, here for a process. | A module that runs forever. |
| X8 | A request during the module's start gets "starting" at once (HUB1.4's rule), not a wait. | No caller stalls on a cold build. | Wait up to the build's time. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Get an item | agent, `pages`, `checks`, `learn` | hub request `items/get`, micro endpoint of service `items` | `{args: {path}}` or `{args: {id}}` | `msg.Item` (`path, template, hash, fields, body`) and `generation`, or a refusal |
| Query items | agent, `process`, `pages`, `checks` | hub request `items/query` | `{args: {filter}}` | map path to item, and `generation`; from the cache when the generation is the same |
| Put an item | `learn`, an agent | hub request `items/put` | `{source, args: {path, template, ...}}` | the written item |
| Changed items | `pages`, `process`, `checks`, `work` | hub value `items/changed`, written by the module | - | the changed and removed items of one burst |
| Start the module | the hub | program `se module items --workspace <ws>` | - | a micro service `items` in `$SRV.INFO` |
| Saved index | the module only | file `<state>/se/<workspace>/items/index.json` (version 2, as today) | - | - |

## Tests

In memory, on the fake machine and the static router; the real hub with `SE_REAL=1`. Fake clock.

- T1 `a restart reconciles from the saved index` (card, reworded): a second start reads only the changed files
  (`Stats.Read` = the changed count, `Rebuilt` false).
- T2 `a watcher sees an item change once` (card): a watch of `items/changed`; one edit gives one change; a second
  burst with no edit gives none.
- T3 `a repeated query comes from the cache`: two equal `items/query` asks compute once; the answers have one
  generation.
- T4 `a change empties the cache`: an edit between two equal queries gives a new generation and a new answer.
- T5 `the module answers as a micro service`: `Bus.Services()` lists `items` with its three endpoints (HUB1.6).
- T6 `a request during the start gets starting`.
- T7 `no index on the hub`: after a build, the hub holds no key or value but `items/changed` from this module.
- Real R1: `se module items` runs in its own process and answers `items/get` through a real hub.

## Open

1. Finding for HUB1.4: it plans to run every element inside the hub process. The index is now a process of its own;
   HUB1.4 must start it as a process.
2. `ch7/i2/packages/DEP1.md` does not exist. I used `ch5/i2/dependency-use.md`, point 3.

## Red

Each test failed before the build, for one reason: there was no module. The failure line of each:

- T1 `module_test.go:137`, T2 `:153`, T3 `:182`, T4 `:197`, T5 `:212`, T6 `:229`, T7 `:246`: `StartModule: not built`.

## Design output

Outcome reached in part. An agent or a module asks the hub for items and gets a cached answer from the index, which
runs in its own process. It hears of each changed item once. The hub does not yet start that process by itself.

### For the person

1. **Built as blessed:** the module `items` answers `items/get`, `items/query` and `items/put` as one micro service.
   The index is its private state, and a repeated query comes from its cache until the index changes.
2. **New command:** `se module items` runs the module in its own process. It joins the workspace's hub and keeps
   its saved index file in the state folder.
3. **Not built here: the start on first request (X7).** Nothing starts `se module items` yet. HUB1.4 starts
   elements on first use; it must start this one as a process.
4. **Answers carry no `generation`.** The contract type `item` has no such field. Adding it is a contract change,
   which this package may not make. The cache works inside the module all the same.
5. **Merge order:** IT1.6 merges after HUB1.6. It needs HUB1.6's one service per instance and `Bus.Services()`.

### What was built

- `se/internal/items/module.go` (new): `StartModule`, `Module` (`Ready`, `Stats`, `Close`) and `QueryName`.
  - It answers the three names at once; until the index is ready, each gets the refusal "the index of items is
    starting" (X8).
  - Then it starts the index (`Start`, IT1.1) and the server of `items/get` and `items/put` (IT1.3). It also starts
    the watcher of `items/changed` (IT1.2), with the findings reporter (IT1.5).
  - `items/query` takes `template` and an optional `filter`. It matches the template and its versions
    (`requirement/1`), then the filter, sorted by path. The answer is kept by `Index.State` per index generation.
- `item.go`: `Server.attach` gives the server its port without answering, so the module answers for it.
- `cmd/se/main.go`: `se module items`: the real files, statedir and watch doors, the port `items`, until a signal.
- Tests: `module_test.go`, T1 to T7, on the fake machine with the fake clock.

### How it differs from the design input

- **X7 not built** (For the person 3). I took the smallest decision (brief, step 6): the module and its command are
  here. The start belongs to HUB1.4's activation, which the design input's Open 1 names already.
- **No `generation` in answers** (For the person 4). The cache is internal: same generation, same answer.
- **No `--workspace` flag.** The process takes its workspace from its folder, and from `SE_WORKSPACE` when se
  starts it (HUB1.2). A flag would be a second way to say one thing.
- **The filter is SE's filter language of `se/internal/filter`** (KQL, DEC-U5). The contract example
  `kind: Interface` is in it. Bases filters (IT3.x) need IT3.2's evaluator first.
- **R1 not built.** A real `se module items` must call `vc/read` at its start, and nothing answers that in a real
  hub before HUB1.4. The real watch, statedir and items suites pass with `SE_REAL=1`.

### Findings for later packages

1. **HUB1.4** must start `se module items` as a process on the first `items/*` request, and stop it at the idle exit.
2. **A contract change for `generation`**, if callers should cache too: a field in the answer of `items/query`.
3. **IT3.2** should give `items/query` the Bases filter beside the short form.
4. **The module answers "starting" during a cold build.** A caller that needs the answer must ask again; HUB1.4's
   rule should say how often.

### Time

- **Work:** 50 minutes: the module, the query and its cache, the command, the seven tests.
- **Overhead:** 15 minutes: reading in, the two merges, the check runs and this report.
- **Lost:** 5 minutes. The test helper put `kind` in the body, so the first queries found nothing.
