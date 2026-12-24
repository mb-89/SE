# The collector of the notes goes, and the note capture is one function

**What is different:** the answerer of `notes/collect` (`Collector`), the report of a worker (`Reporter`, `Draft`, `Report.Package`) and the
second kind of store (`Store`, `Lister`, `Learn`) are gone. `notes.Add`, `notes.List`, `notes.Read` and `notes.Taken` ask the store of this machine.

**For whom:** nobody. No program made a `Collector` (`unreached.yaml` listed it), so `notes/collect` had no answer before, and has none now. Its name
stays in the contracts for #2517. That issue needs the part for a gate, which stands in `app/gateprep.go` and stays.

- **The harm it prevents:** a note is forgotten at the end of a worker, at a gate or at a retro.
- **The one rule:** what the store of this machine holds is open, and the preparation of a gate and the retro ask what became of it.
- **What is lost:** nothing that ran. Sentence c of F54 also names the field report of a worker as a collector. SE did not give it before, and se-flow writes that report today.

**The second store:** it was for a notes artifact of a harness, which commit 8f0673335 took out. The list that `Learn` remembered was overwritten by the
list of the store at each write. The lock beside it guarded that list; two adds at once settle as an add and a retro do: each lists again after its write.

**The findings of `Check`** are sentences now and no `msg.Finding`: the one caller, the preparation of a gate, read only the sentence. The rules `lrn-001`,
`lrn-006`, `lrn-008` and `lrn-010` have no code that gives them any more. Their entries stay in `module.yaml`, so a setting or `se help` with their number still works.

**The filled report** (`Render`, `Points`): SE only writes the draft. `msg.PointTable`, which only tests use now, moved into the test kit `msg/kit`.
The private check of a retro goes through `private.Check` as a finding, and no longer through `Scrub`: the same check, and its refusal of a raw note keeps its caller.

**One thing gets better, and somebody can see it:** a comment of a review names its file (`path` of `notes/add`). The old `Local.Keep` left the file out, so the
line "comments wait" of a file never came. Now the store gets the file. `TestKeptLocallyOnly` holds it.

**How it comes back:** revert this commit.

**Tests that went, and where their case is now**

| Test | Now |
|---|---|
| `TestOpenNoteCollectedByNextGate`, `TestFailingCollectLeavesEveryNote`, `TestNoOpenNotesNoDraft` | `app/gateprep_test.go`, `TestOpenNotesBlockTheGate` and those beside it, on the way that runs |
| `TestNoteCollectedByNextRetro`, `TestReportedNotesDeleted`, `TestANoteSavedTwiceCountsOnce` | `learn/notes_test.go`, `TestRetroTakesTheOpenNotes` and `TestOpenNotesComeFromTheStore` |
| `TestPackageCollectIsFieldReport`, `TestContractCollectWorkerFinishes`, `TestNoReportForEmptySession`, the half of `TestContractCollectAndListRefuseNewer` on `notes/collect` | gone with the part; the half on `notes/list` is `TestContractListRefusesNewer` |
| `TestPrivateTermNeverLeaves` | gone with the part; the retro has `TestRetroTakesTheOpenNotes`, which holds a token back |
| `TestStoreBehindOneInterface` | gone: there is one store |
| `TestOpenSetStartsFromSavedValue` | `TestOpenSetIsTheStores` |
