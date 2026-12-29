---
id: DEC29
template: se-std/item/raid
type: decision
probability: 2
impact: 3
state: open
from: The person; 5.4 record 4a; Q21
tripwire: "A headless, fast interface to Obsidian's index (an MCP server or a command line) answers the queries SE needs."
fallback: Use Obsidian's index and drop SE's own.
---

R4.3 Warm index, derived on read (Items).

Why: The file index is a module like any other; its changes ripple through the system's normal change propagation (whoever consumes a value is informed), so no separate state publishing. It gives the database queries of Q21 the way Obsidian does; SE builds its own only because Obsidian has no headless, fast interface.

Binds: SE keeps a warm in-memory index of the project files and keeps it on disk across restarts. A watcher and a reconcile in layers keep it in step with the disk: a fast check by size and modification time first, then a hash of only the files that check flags. Its changes ripple like any module's, and nothing is published separately. The hub stores every derived result and clears it when one of its inputs changes (Q21.e).

Rejected: R4.24 Input hashes in checkpoint trailers (scored 0 against 2 for the choice); R4.9 Lock file of hashes (Two fronts -1: One committed lock file of every stage's hashes conflicts when parallel branches check in (row 6 pruned list, F57).); R4.40 Published on change (scored 6 against 2 for the choice; the person chose otherwise (see Why)).

Back-check: Reused from quackitect: SQLite through the pure Go driver with FTS5, kept warm by a watcher. At 50,000 files a search took about 1 ms, a point read 17 µs and a full rebuild 45 s (quackitect `spec/rationales/the-index-drops-cgo.md`). At 20,000 files reads stayed under 200 ms, but `git add` took 26 s (quackitect v3, RAID entry on one file per work token).

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
- `7903d5091` (21 December) splits sentences and changes words in the entry, in part: "Rejected: R4.24 Input hashes in checkpoint trailers (scored 0 against 2 for the choice). Also rejected: R4.9 Lock file of hashes (Two fronts -1: One committed lock file holds every stage's hashes. It conflicts when parallel branches check in (row 6 pruned list, F57).). Also rejected: R4.40 Published on change (scored 6 against 2 for the choice; the person chose otherwise (see Why))."
