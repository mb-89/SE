# The build of #2864: the commands that the help hides

Built ahead of the yes, on `provisional/2864-now` from the package `33c1ed365`. A no throws the branch away. A yes closes #2995 too.

**What a person sees.** `se -h` lists 15 more commands, such as `se check`, `se test` and `se update`, and `-h` after each gives its usage. `se correct` and `se explain` are unknown words now. The requirements say that SE updates only when the person asks, in the chat or in a shell, and that plain words are enough for an act that is not reserved.

## Commits

- `83b041263`: the build, from `1c3011392` of the trial branch, and the texts of `work/v7.4.0-texts`.
- `9a67aeb20` and `46070be78`: the 16 places that rest on the changed texts still fit. I read each again.
- `01cc2c21c` and the commit after the last join: the finds of the reader, and a harmless word for `se update` in the smoke test.
- The joins bring in the package at `33c1ed365`.

## Tests

`se test` by impact against `33c1ed365`, in 13 parts of at most 383 tests: chosen 2464, passed 2230, failed 0, not run 234.

- Not run, by kind: nearly all need `SE_REAL=1`. The rest: the paid agent, the measurements of time, a module that is missing in the cache of this machine. Jest is not installed, so no JavaScript test ran.
- With `SE_REAL=1`, `se/tests/stories` and `se/internal/state`: 87 chosen, 84 passed, 1 failed, 2 not run. The red one was the smoke test of `se update`; it is repaired, and its file passes 3 of 3.
- Red first: the new tests did not compile without the build.

## Choices

- The build of the trial is taken without `se pre-push`, which `main` lacks, and without its field `replaces`, which `main` no longer uses.
- F4.f and the story of the status bar are not touched, though the branch of the texts has them: `main` says the first in newer words, and the Design does not name them.
- `most:` in `se/cmd/se/testdata/unreached.yaml` stays at 423. The Design says that it falls; the entry of `app.Call` was not counted in it.
- The list of the commands that send no request (`se/internal/app/testdata/pending.yaml`) loses the two that go. Its test counts the three internal starts too, as before.

## Deviations from the Design

- The case S2.r2b asked for the exact notes of one step. It is not moved word for word: the full process has other step numbers now. `TestInstalledPins` holds the exact notes of step 6.3, and the new `TestASessionHoldsTheGuidanceOfItsStep` holds that a session gets the text of each note of its step and of no other.
- The cases S2.r4, S2.r4b and C27.u1n go with `se explain`. The same new test stands for them. The `why` and the `source` of a note are shown nowhere now.
- The integration case on the acts of a person (IT34) has its new text. It was not built before and is not built now, so no test proves that part.

## The reader

Three musts, all repaired: the usage of `se test` named an option that does not exist (`--leg`, from the trial); the smoke test did not know `se update`; the help of `se update` told the agent to run it when the star shows.

Left: `flow.yaml` still names the folder `se/internal/guidance/`, which is harmless. `se MCP` in capital letters is no longer corrected to `se mcp`; no person types it.

## Conflicts with the other branches (git merge-tree)

| Branch | Files | What to take |
| --- | --- | --- |
| `2524-on-package` | `errid/ids_gen.go` | make it again |
| `2627-on-package` | `cli/module.yaml`, `commands.golden`, `smoke_test.go` | both sides |
| `2985-now` | `cmd/se/settings.go`, `app/app.go`, `commands.golden`, `smoke_test.go` | both sides, with the names of this branch: `OwnSettings`, `WithCalls`, `other` |
| `3030-on-package` | `app/app.go`, `guidance/correct.go`, `guidance/explain.go`, `toolcall.go`, and `testsel/golang.go` with the package itself | the two files of `guidance` go |
| `merge-test-on-package` | `app/old.go` | the file goes; its new words of `se test` go into `checks/module.yaml` |
| `settings-on-package`, `settings-by-word` | `cmd/se/settings.go`, `commands.golden`, `smoke_test.go` | both sides |

None with the other `*-on-package` branches, `2917-now`, `2620-now` and `main`.
