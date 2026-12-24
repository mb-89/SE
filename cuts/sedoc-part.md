# The requests of documents stand in a package of their own

**What is different:** `se/internal/sedoc/part` answers `doc/create`, `doc/patch`, `doc/get`, `doc/render` and `doc/trust`, and it starts the module. `sedoc` keeps the
templates, the gate and the page. **For whom:** a developer. A user notices nothing: the commands, the answers and the files are the same.

- **The harm that it prevents:** a change of a request reached each module that only reads a template: a third of SE.
- **The one rule:** who only reads templates imports `sedoc`; who writes documents imports `sedoc/part`, as the parts of agent, process and sentinel do.
- **What is lost:** `sedoc.Service` has no `Create`, `Patch`, `Get`, `Render`, `Trust` and `Serve`. They are on `part.Service`, which holds a `sedoc.Service`.

New names for the same thing: `sedoc.Owners` and `sedoc.Owner` are `part.Owners` and `part.Owner`, and `sedoc.Run` is `part.Run`.
In `se/tests/modules/testdata/between.yaml` one line has the new name.

**Where the tests went:** the tests of a request stand in `part/service_test.go`, `part/freeze_test.go`, `part/modules_test.go` and `part/hub_test.go`, with their old names.
They ask through the exported functions now. `TestHomeCanonical`, `TestHomeHTMLHome` and `TestAFieldHoldsABlockOfCode` stand in `home_test.go`.

**How it comes back:** move the files back; the code is no other one.
