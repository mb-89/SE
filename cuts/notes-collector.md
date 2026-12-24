# The note capture is one function, and the collector asks the store

**What is different:** `notes.Add`, `notes.List`, `notes.Read` and `notes.Taken` ask the store of this machine. The second kind of store (`Store`, `Lister`) and the list that
`Learn` remembered beside it are gone. The collector of the notes (`Collector`, `Reporter`) stays for #2517, on the same functions: `NewCollector(rp, read)`.

**For whom:** a developer. No user notices it, for no program starts the collector yet.

- **The harm it prevents:** the count of the open notes is another one than the store has.
- **The one rule:** what the store of this machine holds is open.
- **What is lost:** the place for a store of another kind. It was for a notes artifact of a harness, which commit 8f0673335 took out.

**Why the lock could go:** it guarded the remembered list, and each write put the list of the store over it. Two adds at once settle as an add and a retro do: each lists
again after its write, so the last one to write has written what the store holds.

**The collector checks a report once:** `Reporter.File` checks, and the collector says what it found. Before, both checked. The collector no longer answers `notes/list`, for the
part of Learn that runs answers it (`ListLocal`). When a report is filed and the store fails to delete one note, the others still go and the count is written; before, it stopped at the first.

**How it comes back:** revert the commits whose title begins with "learn: the collector".

**Tests that went or changed**

| Test | Now |
|---|---|
| `TestStoreBehindOneInterface` | gone: there is one store |
| `TestOpenSetStartsFromSavedValue` | `TestOpenSetIsTheStores` |
| `TestANoteSavedTwiceCountsOnce` | sends the same note twice, for no list is handed in any more |
| The other tests of the collector and its report | the same cases; the store of the test answers its list |
