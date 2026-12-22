---
id: IT1.1
title: Warm index
group: IT1
kind: feature
serves: [Q21.a, Q21.c, IF3.a, IF3.b, DEC-4a]
in: [HUB1.2, VC1.1]
where: [se/internal/items/index.go]
---
# IT1.1 Warm index

## What the package does

It builds the Items element's warm index (DEC-4a). At start the index reads the project's Markdown files through the
version control element (`vc/read`) and keeps each item in memory: its front matter, its body, its wiki links and
the hash of its bytes. It saves the index to one file in the user's state folder, outside the repository. At the
next start it loads that file and rereads only the files that changed since. It records each start with
`log/append`.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | The index asks `vc/read` on its hub port which files there are: `head` for the commit id, `files` for the paths, `changed` for the files that differ from it. It reads each Markdown file from the working tree, through the files port; a `show` per file cost 1.4 ms of processor time each on a cold start. | The brief and the card: read through VC1.1, no own file walk. `files` and `changed` skip ignored and local files. The contract wires Items to `vc/read`. | A file walk (quackitect's `Sweep`): a second idea of "ignored". The git port in process: Items would not be a caller of `vc/read`, and its contract tests would test nothing. |
| I2 | The index holds the working tree: committed bytes at the base commit, and the working tree's bytes for each changed path. | An outside edit that is not committed must show (IT1.2 builds on it). Git gives the committed bytes fast (SP10); the files port gives the rest. | The committed tree only: a person's unsaved-to-Git edit would be missing. |
| I3 | Reconcile: the saved file holds the base commit and the paths that were read from the working tree. At start, `changed` against the base gives every path that moved since (commits, merges, checkouts and edits). The index rereads those and the saved working-tree paths, and nothing else. | "A restart reconciles, not rebuilds" with two calls, whatever moved. The base never needs the new head's id, so no `log` call on a warm start. | Compare a hash per file: it reads every file again. Compare times and sizes (quackitect): it needs a file walk. |
| I4 | A full rebuild happens when there is no saved file or the file is broken. It also happens when the format version or the root differs, or the base is gone (`changed` refuses). A reconcile can leave more than 50 working-tree paths and more than a quarter of the index. Then the base moves to the head commit (`log`, then `changed` against it). No file is read again. | quackitect's `fresh`: version and root decide. A rebuild is always correct. The re-base keeps the working-tree list short. | A rebuild when many paths moved: when the edits are not committed, a new base does not make the list shorter. |
| I5 | What is an item: each `.md` file. A file with front matter is parsed (YAML, `gopkg.in/yaml.v3`); its `id` is the front matter `id`, else the file name. A file with no front matter keeps its hash, body and links, with no fields. | IT1 D2 ("every `.md` file with front matter", plus each file's hash). Open point 1's narrower rule ("only files that name a `template`") would drop every item of this repository, none of which names one. | Open point 1's rule now: see Open 1. |
| I6 | Links: the targets of `[[...]]` in the front matter and the body, ported from quackitect's `linksIn`. A target resolves by path (with or without `.md`), then by id. No Markdown parser. | IF3.a and IF3.b: wiki links. No new dependency. The 2,000-item test measures it (IT1 open point 2). | goldmark (IT1 open point 2): a new dependency for links that a scan finds. |
| I7 | The saved index is one JSON file, `index.json`, written whole (temp file, then rename). It holds a format version, the root, the base, the working-tree paths and the entries. | A torn write leaves the old file or the new one, never a part. One read at start. C10 keeps JSON for machine files that no person edits. | SQLite (quackitect): a large dependency for a map that fits in memory. gob: not readable for a person who debugs. |
| I8 | The state folder rule of LOG1.1 moves to a shared door, `se/internal/io/statedir`: `Root(os, workspace)` gives `<state>/se/<workspace>`, `Outside` refuses a folder in the repository, and `Real` and `Fake` read and write whole files. `logfile.StateDir` becomes `Root` plus `sessions`. The index file is `<state>/se/<workspace>/items/index.json`. | The brief asks to reuse or lift the rule. Two elements now need it, so it is lifted. | A copy of the rule in items: two rules can drift. |
| I9 | `log/append` once per start: kind `operation`, text `items: built N items (R read)` or `items: reconciled N items (R reread)`. A failed `log/append` does not stop the index. | The contract wires Items to `log/append`; a start is an operation of the log. | No log: the contract test "takes the answer" would test nothing. |
| I10 | Asks go with actor `agent` and the session that the caller gives (default `se`). | `#Request` needs an actor. The index runs for the agent's session. | `worker`: a worker is a parallel session, not SE itself. See Open 3. |
| I11 | Queries in this package: `Get(path)`, `ByID(id)`, `All()`, `Search(text)`, `Links(path)` and `Hash(path)`, all from memory. | Q21.a and Q21.c name a search, a link query and a state query at 50,000 items. The step state reads hashes (WQ1). | The queries of IT1.3 and IT1.4 (`items/get`, `items/query`, links both ways): their cards. |

## Ports and message types

- Calls `vc/read` (`request` → `item`) and `log/append` (`log` → `answer`) on `sio.HubPort`.
- Uses `sio.Files` (read only) for the working-tree bytes of changed paths.
- Uses the door `statedir` for the saved index, and `sio.OS` for the state folder.
- Types: `msg.Request`, `msg.Item`, `msg.Log`, `msg.Answer`, `msg.Refusal`.

## Tests

Element (`se/internal/items/index_test.go`, fake hub or the real bus on the fake machine, git fake, files fake,
state fake):

- T1 contract `vc/read` "Sends within assume": every `vc/read` ask of a build and a reconcile meets `assume`
  (op in the list, only `op`, `ref`, `path`, each a text; actor and session set).
- T2 contract `vc/read` "Takes the answer of example 'the remotes'": the fake responder gives that item to the
  first call; the start does not fail.
- T3 contract `log/append` "Sends within assume": the ask of a start is a `log` with session, kind `operation` and
  text, and it passes `kit.Sends` against `answer`'s caller fixture.
- T4 contract `log/append` "Takes the answer of example 'an operation'": the scripted answer comes back; the start
  does not fail. A refused `log/append` does not fail it either.
- T5 a cold start indexes each `.md` file: front matter fields, id, body, links and hash; an untracked and an
  edited file come from the working tree; a non-Markdown file and an ignored local path are not indexed.
- T6 the index is saved in the state folder, not in the repository, and holds the base and the entries.
- T7 (the card) a restart reconciles: with no change, zero files are read; after a commit, an edit, a new file and
  a deleted file, exactly those are reread and the index equals a fresh build.
- T8 a restart rebuilds when the saved file has another version, another root, is broken, or its base is gone.
  After many committed changes, the base moves to the head, and the next start reads nothing.
- T9 (IF3.a, IF3.b) a link check over a sample project: links resolve by path, by path without `.md` and by id;
  a link to a missing item is found.
- T10 (the card, timed) 2,000 items index within the Q2.next share of Items (13 s), with a margin of half; the
  reconcile with no change reads nothing and stays within the 0.2 s of a warm index. The test reports both times.
- T11 (Q21.a, Q21.c, timed) at 50,000 items, a search, a link query and a hash query each answer within 100 ms.

Door (`se/internal/io/statedir/suite_test.go`, fake always, real with `SE_REAL=1`):

- S1 `Root` on Linux with and without `XDG_STATE_HOME`, and on Windows (moved from `TestStateDir`).
- S2 a write then a read gives the bytes; a missing file gives `sio.ErrNotFound`.
- S3 `Open` refuses a folder in the repository.
- S4 a write replaces the file whole; no temp file stays.

## Red

The tests ran first against stubs: every function of `index.go` and `statedir.go` gave "not built" or nothing.

Door (`go test ./internal/io/statedir/`, and with `SE_REAL=1`):

- S1 `TestRoot`: `linux map[HOME:/home/p]: "" not built; want "/home/p/.local/state/se/ws-1"` (one line per system).
- S2 `TestFake/S2`: `Read of a missing file: not built; want ErrNotFound`. S4 `TestFake/S4`: `not built`.
- S3 `TestOpenRefusesTheRepository`: `Open(.../repo/.se/state) in the repository .../repo: not built; want a refusal
  that names the repository` (one line per folder, the link included).
- `TestFakeFails`: `Write after heal: not built`. `TestReal` (S2, S4, the bad names, no temp file): each case failed.

Element (`go test ./internal/items/`):

- T1, T5 to T10: `Start: not built`, from the first start of each case. This is one line for eight tests. The
  mutation checks below show that the card's tests fail for their own reason.
- T2 `TestContractVcReadTakesTheRemotes`: `Start on the answer "the remotes": not built`.
- T3, T4 `TestContractLogAppend`: `Start: not built, stats {...}; want 1 item and no warning`.
- T11 `TestQueriesAtFiftyThousand`: `search: wrong answer`, `link query: wrong answer`, `hash query: wrong answer`.

After the first build, two cases failed for a fault of the test. In T7 the edit that was put back expected 3
rereads; the right count is 5, because each path that differs from the base is read again. In T3 and T4 the
scripted item had no `type`: the test now stamps it with `msg.Encode`.

A mutation check after green, one at a time:

- With the reconcile off (each start rebuilds), T7 fails: `a restart with no change: {... Read:10 Rebuilt:true ...};
  want a reconcile with 0 reads of 10 items` and `vc/read ops of a reconcile: [log files changed show ...]`.
- With the build reading the changed paths from Git too, T5 fails: `vc/read ops [log files changed show show show
  show]; want ... a show per unchanged Markdown file (3)`.

## Design output

**Built.**

- `se/internal/items/index.go`: the warm index. `Start(Options)` loads the saved index and reconciles it, or builds
  it, then saves it and logs the start. Queries from memory: `Len`, `Get`, `ByID`, `All`, `Hash`, `Links`, `Broken`
  and `Search`. `Folder(os, workspace)` gives the state folder of the index. `fenced` and `bracketed` are ported
  from quackitect's `src/index/front.go`; the front matter is read with `gopkg.in/yaml.v3`.
- `se/internal/io/statedir/`: the shared state folder door. `Root`, `Outside`, `Open` and `Real`, `NewFake` and
  `Fake` (with `Fail`). A write goes to a temp file in the same folder and is renamed into place.
- `se/internal/io/logfile/logfile.go`: `StateDir` is now `statedir.Root` plus `sessions`; `Open` uses
  `statedir.Outside`. The refusal text now ends "SE's state never enters the repository".
- `se/internal/msg/kit/fixtures/request/vc-read-the-remotes.yaml`: the ask of the example "the remotes".
- Tests: `se/internal/items/index_test.go` (T1 to T11, and a failed save), `race_test.go` (the timed tests
  report and do not assert under `-race`; it reads the build settings, because only the OS door may carry build tags), `se/internal/io/statedir/suite_test.go` (S1 to S4).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `go test -race` of the changed
packages passes. `SE_REAL=1 go test -race ./internal/io/statedir/ ./internal/io/logfile/` passes.
`GOOS=windows go build ./...` passes.

**Times in this container** (the reference machine of SP11; real bus on the fake machine, git fake, no disk):

| Case | Time | Asserted | Budget |
|---|---|---|---|
| Cold index of 2,000 items (2,000 `show` calls over the bus) | 0.24 s | 6.5 s | Q2.next, Items 13 s |
| Restart of 2,000 items, nothing changed | 0.04 s | 0.1 s | 0.2 s when warm |
| Search at 50,000 items | 11 ms | 100 ms | Q21.a, Q21.c 100 ms |
| Link query, hash query at 50,000 items | under 0.01 ms | 100 ms | Q21.a, Q21.c 100 ms |

Under `-race` the cold index takes 1.5 s and the restart 0.23 s. These times are not asserted (`raceOn`).

**Differences from the design input of IT1.**

- D1 (the index in the daemon): not wired. No process starts the index yet; `Start` needs a port and a store. The
  same holds for LOG1.1's element.
- D2: every `.md` file is an entry, also one with no front matter (hash, body and links, no fields). The YAML
  problem of a file is kept on its entry (`Problem`), for IT1.5.
- D4 (the watcher) is IT1.2. The index has no update call yet; IT1.2 adds one that rereads one path.
- "Reused: the version control port only to skip ignored files": the index now reads the committed files through
  `vc/read` as well (the brief), and only the changed paths through the files port.
- Open point 2 (goldmark): not taken. Wiki links are found by a scan (I6). Markdown links `[text](path.md)` are not
  links of the index.
- The declared `Query(template, filter)` and `Put` are not here. They are IT1.3 (`items/get`, `items/put`) and the
  `items/query` responder.

**Findings for later packages.**

- **VC1 (a cheap head id).** `vc/read log` gives the whole history with the files of each commit. The index needs
  only the head's id, at a build and at a re-base. On a long history this can take seconds on the real adapter. A
  `vc/read` op `head` (`git rev-parse`), or a `limit` arg for `log`, would fix it. It is a contract change
  (`assume` of `vc/read`), so it is for the person.
- **VC1 (blob ids).** `files` gives paths only. With blob ids (`git ls-tree`), a reconcile could skip a path that
  moved and came back. Not needed now.
- **IT1.2.** Build the watcher on `Index`: an update call that rereads one path from the working tree (as
  `fromTree` does), then `derive`. `derive` is O(n) per call; for a burst, derive once. Save the index after a
  burst, not per event. A path that changes is a working-tree path until the next re-base.
- **IT1.3, IT1.4.** `ByID`, `Links` and `Broken` resolve as Obsidian does: path, path with `.md`, id, then a file
  name that only one file has. Backlinks are not indexed; IT1.4 needs a reverse map built in `derive`.
- **IT1.5.** `Entry.Problem` holds the YAML error of a file, and `Broken` gives the links to no item.
- **HUB1 or the daemon package.** The index needs a long-lived process, as the Log element does (LOG1.1 Open 1),
  and a responder of `vc/read` on the hub: `vc.Serve` is not bound to the hub yet.
- **statedir.** Any element that keeps machine state uses `statedir.Root` and `statedir.Open`, as Items does in
  `<state>/se/<workspace>/items/`.
- A reconcile rereads each working-tree path at each start, also when it did not change since the last start.
  The re-base bounds this at 50 paths, or a quarter of the index.

## Connected

The daemon runs the element in each workspace (`se/cmd/se/items.go`, `se/internal/items/keep.go`). In an SE project
the index starts with the daemon; elsewhere, and with the hub off, it starts at the first ask.

- **One reader.** `items/ids` says which IDs the project holds and which ones two items name. The rules `ids-001` and
  `trc-001` and `se id` ask it. The tree index of a check run and `vc.Duplicates` are gone.
- **A mention is no definition.** A page defines an ID in a table whose first column is headed `ID`, and in a heading
  that starts with an ID of two parts (`### DEC-U81 ...`). A facet such as `F31.a` is known when the text of its item
  names it. A list of bugs, a record of what was removed, a code fence and `## Q4 results` define none.
- **New IDs.** With a prefix, `items/ids` says which candidates are in use and how many IDs there are. The ID service
  reads a branch again only when it has a new commit, so `se id` does not grow with the project.
- **A changed file costs that file.** The lookups change for the keys of that item only. The links to an item and the
  text of a search are made at the first query that needs them.
- **Fresh.** Each ask first puts a mark behind the changes made so far (the watcher door, `Mark`), so an answer holds
  every edit made before the ask. When the watcher lost an event, cannot watch a folder, or is not there, the index
  reads the files that Git says changed.
- **A moved folder.** The system reports the folders in it under their old paths, so the watcher starts again.
- **No commit yet.** Every file of the working tree is an item.
- **Not switched on:** the reporter of `findings/items`. It would show new errors in every project.

## Open

1. **What is an item (I5).** IT1 open point 1 proposes to index only files whose front matter names a `template`.
   No item of this repository names one, so the rule would index nothing here. Provisional decision: every `.md`
   file is an entry; one with front matter gets fields. Question for the person: when does a file count as an item?
2. **A cheap head id for `vc/read`.** See the finding for VC1. Question: add an op `head` (or a `log` limit) to
   `vc/read`? It is a change of `contracts.cue`, which this package may not make.
3. **The actor of the index's asks (I10).** `#Request` needs `person`, `agent` or `worker`. The index runs inside SE
   at start, and none of the three fits. Provisional decision: `agent`, with the session that the caller gives, else
   `se`. Question: should `#Request` have an actor for SE itself, or is `agent` right?
4. **Contract test "takes the answer of 'the remotes'".** The index never asks `remotes`. The test gives that answer
   to the index's first call; the start does not fail and the index is empty with its reason. Question: is this the
   test that `contracts.md` means for a caller that does not ask the example's op?
5. **The 50,000-item queries (Q21.a, Q21.c) run on an index made in memory**, not through the bus and Git. A cold
   build of 50,000 items through the bus was not timed. SP10 estimates 3.1 s of Git reads for it.
6. **The timed tests are not asserted under `-race` (`raceOn`, read from the build settings).** Question: is that the "margin" the person wants,
   or should timed tests move to a suite tag of the overhaul tier?
