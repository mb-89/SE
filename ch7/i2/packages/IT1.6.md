---
id: IT1.6
title: Index in KV
group: IT1
kind: feature
serves: [DEC-U57, Q21.c]
in: [HUB1.5, IT1.1]
do: "Keep the saved index in a KV bucket, one key per item, that other modules watch; delete the JSON index file."
out: index in KV
where: [se/internal/items/]
test: "a restart reconciles from the bucket; a watcher sees an item change once"
estimate_min: 140
---
# IT1.6 Index in KV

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
   the KV bucket of the version you sent back, which mixed the index with the process model.
6. Risk taken: one more process. A query goes over the hub to that process. A cold start of the module costs
   IT1.1's build time once per workspace.

## Changes after send-back

- The index is no longer in a hub bucket. It is a module in its own process, answering through HUB1.6's micro
  endpoints (X1, X2).
- New: a query cache per index generation (X4), and the watcher writes `items/changed` from the module (X5).
- The JSON index file stays, private to the module (X6). The card's "delete the JSON index file" and the title no
  longer fit; a finding asks the integrator to change the card. Estimate up from 90 to 140.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| X1 | The instance `items` runs as its own module process, `se module items`, one per workspace. It joins the hub as a client, like any module (DEC-U46). | The person: "hidden in its own module that runs on its own process". | Inside the hub process (HUB1.4's plan for elements); the index in hub values. |
| X2 | It answers `items/get`, `items/query` and `items/put` as endpoints of one micro service `items` (HUB1.6 M1). Names, subjects and message types stay as in the contracts. | Callers do not change. The hub can list it and its stats. | New request names: a contract change for nothing. |
| X3 | The index is the private state of the module: `Index` and `Entry` of IT1.1, never put on the hub. Only contract types leave the module (`msg.Item`, the query answer). | The person: the index and the process model are not the same thing. | One key per item in KV (version 1). |
| X4 | Query cache: a map from the encoded ask to the answer, with the index generation. Any `apply` raises the generation and empties the map. Each answer carries `generation`. | Correct with no rule per query; the index already counts its generation (`watch.go`). | A cache with a time limit: it can give an old answer. A per-path invalidation: more code, little gain now. |
| X5 | The IT1.2 watcher runs in the module. After each burst it writes `items/changed` with the changed and removed items, once. | `items/changed` is the standard name that `pages`, `process`, `checks` and `work` already read (`wiring.yaml`). | A new subject for file events: a second name for one fact. |
| X6 | The saved index stays a file, `<state>/se/<workspace>/items/index.json`, read and written only by the module. A restart of the module reconciles from it. | It survives a hub stop (DEC-U73 holds for hub values only). The file is now a private detail. | KV with memory storage: a full build after each hub stop. |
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

1. Finding for the integrator: the card's title "Index in KV", its `do` and its test name the bucket. Proposed
   card: "Index as its own module"; do "Run the index in its own module process behind `items/*`, with a query
   cache and the watcher"; test "a restart reconciles from the saved index; a watcher sees an item change once".
2. Finding for HUB1.4: it plans to run every element inside the hub process. The index is now a process of its own;
   HUB1.4 must start it as a process.
3. `ch7/i2/packages/DEP1.md` does not exist. I used `ch5/i2/dependency-use.md`, point 3.
