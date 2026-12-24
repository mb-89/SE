# The part of the documents is a package of its own

**What is different.** `sedoc.Run` is `sedoc/part.Run`, as the parts of `process`, `sentinel`, `agent` and `testsel` are. `sedoc` is a library of ten modules, and only its part asks the gate and the disk.

**For whom.** For a developer only. The hub starts the same part under the same name.

- **The harm it prevents:** each module that reads a document hangs on the gate, and so on every door.
- **The one rule:** the part of a module stands apart from its library.
- **What is lost:** nothing.

**Two lists of tests follow.** `se/tests/modules/testdata/between.yaml` names `internal/sedoc/part` for the shell in place of `internal/sedoc`: one line for one line. The test of the doors learns
the package `owns`, which can open a folder too, so it sees no less than before.

**How it comes back.** Move `part/part.go` back, and the line of the list.
