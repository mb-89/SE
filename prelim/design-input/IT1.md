---
id: IT1
title: Items and the warm index
status: preliminary
element: Items
serves: [Q21, IF3.a, IF3.b, F4.f, DEC-4a, C10, C11]
in: [HUB1, VC1]
review: person
---
# IT1 Items and the warm index

## Bottom line

Almost every element reads and writes items: Markdown files with YAML front matter. The Items element keeps them in
memory (the warm index, DEC-4a), built at start and kept fresh by a file watcher. The element answers reads from memory
and writes through the owner check. It publishes an `item` message on every change, also for edits made outside SE.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The index lives in the hub daemon process; elements in other processes read through `request` messages | One index per workspace; hooks are short processes that cannot hold an index | Each process builds its own index |
| D2 | What is indexed: every `.md` file with front matter in the repository (front matter parsed, body kept as text with its links). Each file's content hash is indexed too | Q21 (in memory first), IF3.a (wiki links); hashes serve the step states (WQ1) | Index front matter only: the trace needs body links (inline ids, pilot finding) |
| D3 | A write names its owner element; the files port refuses a path the owner does not own (today's owned paths, C02) | Kept from iteration 1 | Free writes |
| D4 | Watcher: `fsnotify` on Linux and Windows. On a burst of events the index rereads only the changed files. A full rescan runs on start and on a watcher error | DEC-4a; an outside edit must reach the index within a second | Poll the tree |
| D5 | Derived values are never written into items: an item stores inputs, and anything derivable is computed on read (C11) | C11 | Cache results in front matter |

## Open points

1. **Large repositories.** Problem: code repositories may hold thousands of Markdown files that are not items.
   Risk: medium. Confidence: medium. Proposal: index only files whose front matter names a `template`; others get a
   hash only, for step inputs.
2. **Body parsing.** Problem: links and inline ids need a Markdown parser. Proposal: goldmark (reused) for links;
   ids by the pattern the trace uses; measured in the 2,000-item test.

## What this package covers

Declared: Items element calls `Get(path)`, `Query(template, filter)`, `Put(path, item, owner)`, `Hash(path)`; the
`item` message on change. Reused: the files port (owned paths), the hub, the version control port (only to skip
ignored files).

## Settled inputs

DEC-4a (warm index, derived on read), Q21, Q18 (2,000 items), IF3.a, IF3.b, C10, C11, today's `io/files` (owned paths,
whole-file writes, locks).

## Story

The person edits a requirement in their editor. Within a second the Items element has reread it and published an
`item` message. The Checks monitor sees a broken link and reports it. The Work queue marks the steps that read it out
of date.

## Example

```
Query(template: requirement, filter: "kind: Interface")
IF1 Agent            docs/requirements/IF1.md
IF2 Package managers docs/requirements/IF2.md
... 10 items, from memory in 2 ms
```

## Goals and non-goals

- G1: 2,000 items index within the Q2 start budget; a query answers from memory.
- G2: an outside edit reaches the index and an `item` message within a second.
- G3: a write by an element that does not own the path is refused with cause and remedy.
- Non-goals: templates and checks against them (PS2); named values (IT2).

## How

`se/internal/items/` (index, watcher, queries); the files port gets a watch call in its port and fake.

## Test plan

G1: generated 2,000-item repository, timed (suite-only, C6) and a fast functional version with 50 items. G2: fake
files port emits a change; the fake hub gets the message. G3: owner check through the files fake.

## Builds on

- **quack5 src/index, src/note, src/front, src/yaml, src/owns, src/pointer.** The warm index over notes, front matter in writer's form, pointers and their resolver, owns.yaml per door.

## Sources

DEC-4a, Q2, Q18, Q21, IF3, C10, C11, `se/internal/io/files/`.
