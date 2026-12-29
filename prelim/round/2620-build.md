# The build of #2620: a warning on a system that nobody tested

Built ahead of the yes, on `provisional/2620-now` from the package `33c1ed365`. A no throws the branch away.

**What a person sees.** On a system that is not on the list, SE keeps one warning in each project: "SE runs on Debian 13 (linux); this release was tested on linux Ubuntu 24.04, linux Ubuntu 26.04". The status bar counts it, and `se findings --open` shows it. Work goes on, and a release does not wait for it. `RUNME setup list` shows the systems with their versions.

**For the person to know before the yes: the start itself says no word.** The Overview promises a warning that names the system, and F1.d says "warns at start". The Design makes it a finding, and the start of a session prints no finding. So a person sees one more in the count and must open the list to read the name. A line at the start would be a small addition; I did not add it.

## Commits

- `f28b7e67d`: the build.
- `47d215e57`: the finds of the reader.
- The joins bring in the package at `33c1ed365`.

## Tests

`se test` by impact against `33c1ed365`, in 13 parts of at most 384 tests: chosen 2468, passed 2234, failed 0, not run 234.

- Not run, by kind: nearly all need `SE_REAL=1`. The rest: the paid agent, the measurements of time, a module that is missing in the cache of this machine. Jest is not installed, so no JavaScript test ran.
- With `SE_REAL=1`, `se/tests/stories` and `se/internal/state`: 88 chosen, 86 passed, 0 failed, 2 not run.
- Red first: the tests of the Design did not compile without the build. Nothing was tried on a real Debian or Windows; the systems are faked.

## Choices

- The rule is `system.untested` with the number chk-100, the next free one after `main`. Three other issues use the same number on their branches (#2524, #2903, #2916): whoever joins second takes the next one and makes the generated files again.
- `se release` leaves this warning out by its rule. The Design says that `OwnFault` does it, but a release counts the faults of SE too.
- A test more than the Design has: two starts give one open warning, and a release goes through with it.

## Deviations from the Design

- On another version of a tested system the suite of the system door does not run, only the warning comes. The Design lets the suite run there. Its last step is a real `apt install -y git`, and the start of the session waits for it. On a Linux with no `apt`, or with no right to install, it would fail, and that second warning would stop a release. An operating system with no tested version, as Windows, runs the suite as before.

## The reader

Two cases of the stories were red or would be in a real run; both are repaired. The suite above was its other must. Left:

- After an upgrade from one untested version to another in the same hub, the old warning stays open beside the new one. The Design closes only that of the present system. A restart of the hub forgets both.
- The report of a release still says `tested on: linux`, with no version, though whoever prepares a release needs it for the list.

## Conflicts with the other branches (git merge-tree)

| Branch | Files | What to take |
| --- | --- | --- |
| `2524-on-package` | `checks/module.yaml`, `errid/ids_gen.go` | both rules, one with a new number |
| `2903-on-package`, `2903-now`, `2916-on-package` | the same two, and `all-defaults-from-manifests.yaml` and `same-values.json` | both rules, one with a new number; make the other files again |

`3030-on-package` meets the package itself in `testsel/golang.go`. None with the other `*-on-package` branches, `2917-now`, `2864-now`, the settings and `main`.
