# The door of the files is four packages

**A user notices nothing.** `files` is the real door with its memory. `filerules` has the rules and what a part needs that only hands the door on. `fakefiles` is the fake.
`wholefile` reads and writes one file whole.

- **The harm it prevents:** a change of the memory or of the fake reached 61 % of SE; now 17 % and 44 %.
- **The one rule:** a rule, a fake and the disk have different users.
- **What is lost:** one import for all. A test that builds a fake with rules imports two packages.
- **A part of a module holds the memory as `filerules.Memory`**, an interface of three methods. `module.Host.Memory` must be set for `IsProject`: both programs set it.
- **The part of `sedoc` moved into `sedoc/part`,** as the parts of other modules have it.
- **The check that no module opens a door past the gate** knows the new names (`se/tests/modules/doors_test.go`).
- **Tests moved with their code,** with their old names: to `fakefiles`, `filerules` and `wholefile`.
