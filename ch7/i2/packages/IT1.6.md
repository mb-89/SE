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
estimate_min: 90
---
# IT1.6 Index in KV

Outcome: any module or agent can watch the project's items and hear of each changed item once, as it changes,
and the items element restarts while the hub runs without reading every file again.

## For the person

1. The warm index moves from the file `index.json` in the state folder into one hub bucket per workspace, one key
   per item. The file and its reader are deleted (DEC-U52, DEC-U66).
2. Other modules (checks, links, the status band) watch the bucket and get each changed item once. Today they can
   only ask the items element.
3. **Risk you accept:** the bucket lives in memory, like every hub value (DEC-U73). After a hub stop (idle, crash,
   reboot) the first start builds the index again from Git; a restart of the items element while the hub runs
   reconciles from the bucket. Today the index survives a reboot on disk. IT1.1's budget for a cold build stays
   the bound.
4. Rejected: file storage for this one bucket. It would break DEC-U73 and HUB1.5's "no file storage" limit for a
   start-time gain only after a hub stop.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | Bucket `items_<workspace>` in the workspace account, memory storage, history 1, through HUB1.5's `Conn.Bucket`. | DEC-U73; the same transport as values, so fake, static and real work alike. | File storage (For the person 4). One bucket for values and items: a watcher of values would see every item. |
| I2 | Key per item: `item.<base64url of the path, no padding>`. Entry: the JSON of `Entry` as today. | KV keys allow `[-/_=.a-zA-Z0-9]`; a path can hold spaces and other letters. base64url is reversible and fits. | The path with `/` kept: a space or an umlaut breaks the key. A hash of the path: a watcher cannot tell the path without the entry. |
| I3 | Key `_meta`: `{version, root, base, working}`, the head of today's `saved`. Written last on each save. | `load` keeps its rules (version, root, base); a reader that sees `_meta` sees every item key of that save. | Meta in each item: 50,000 copies of one base. |
| I4 | A save puts only the items whose hash changed and deletes the keys of removed items. | The card: a watcher sees a change once. A full rewrite would wake every watcher at each start. | Rewrite all keys, as the file does today. |
| I5 | `Store` becomes `Bucket` (HUB1.5's interface). `Options.Store` is replaced by `Options.Bucket`; `File`, `Folder` and the `statedir` use in `items` are deleted. | DEC-U52: the new path replaces the old one. | Keep the file as a fallback: two homes of one index. |
| I6 | `items.Watch(b Bucket, fn func(Change))` watches `item.>` with updates only and gives `Change{Path, Entry, Removed}`. `Bucket.Watch` takes a key pattern for this (`item.>`). | One call for every watcher. HUB1.5's `Watch` takes one key; a pattern is the NATS way and costs one line in each bucket. | A watcher per item: 50,000 watchers. |
| I7 | `Version` goes to 3: the key layout is new. A `_meta` of another version gives a rebuild, as today. | Format rule of IT1.1. No converter (DEC-U66). | |

## Interfaces

- **Items element → hub (changed).** Who: `items.Start`. Through: NATS KV in the workspace account, bucket
  `items_<workspace>`.
  - Get `_meta` and every `item.*`; put changed items; delete removed ones; put `_meta` last.
  - Entry body: `Entry` as JSON (`path, id, template, hash, fields, body, body_line, links, problem`).
- **Any module → items (new).** Who: checks, links, the status band, later the language server. Through:
  `items.Watch(bucket, fn)`.
  - `Change{Path string, Entry Entry, Removed bool}`, one call per changed item, in order.
- **`Bucket` (changed, HUB1.5).** `Watch(pattern, fn)` takes a key or a pattern with `>`; HUB1.5's one-key use stays.
- **Removed.** The file `<state>/se/<workspace>/items/index.json`, `items.File`, `items.Folder`, `items.Store`.
- **The person.** No new command, flag or file. One file less in the state folder.

## Tests

On the fake machine and the static router; on the real machine with `SE_REAL=1`. In memory, fake clock.

- T1 `a restart reconciles from the bucket` (card): start, then a second `Start` on the same bucket reads only the
  changed files (`Stats.Read` = the changed count, `Rebuilt` false).
- T2 `a watcher sees an item change once` (card): a watch; an edit of one file and a start give one `Change`; a
  second start with no edit gives none.
- T3 `a removed file gives one Removed change` and its key is gone.
- T4 `a path with a space and an umlaut round-trips` through its key.
- T5 `an empty bucket builds` (as after a hub stop): `Rebuilt` true, reason "no saved index".
- T6 `another _meta version rebuilds`.
- T7 `no index file is written`: the fake state folder stays empty.
- Changed: IT1.1's tests run on the bucket instead of the fake store.

## Open

1. **Cold start after each hub stop (For the person 3).** If the person wants the index to survive a hub stop, a
   marked value (DEC-U74) or file storage for this bucket is the way; both are later work.
2. **`ch7/i2/packages/DEP1.md` does not exist.** I used `ch5/i2/dependency-use.md`, point 3 and the NATS KV row.
