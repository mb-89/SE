# For the owner: what this branch found and left in

Nothing here is cut. Each line needs a word of the owner.

- **The claims of the hub** (`claims.go`, `claims_daemon.go`, about 300 lines). No program uses them. The card #2863 plans them, so they stay.
- **The version of SE in `se services`.** The hub says "of SE <version>" only when it knows the version. `Doors.Version` is never set by a program, so a person never sees it.
  Set it in `core.go`, or drop the words.
- **The fakes of the hub** (`fakeprocs.go`, 182 lines). Only the tests of the hub use them. They count as code. They could be a test file, which moves lines and removes none.
- **`StartModules` and the field `modules` of a register.** Only a test names a folder of modules. A program gives the top folder, and the hub finds `.se/modules` in it.
- **`partHost.compile`.** The daemon always gets its contracts ready made now. One test still reaches into it, so it stayed.
