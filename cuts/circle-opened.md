# The circle of modules is open

**In one line:** no folders of the code need each other in a circle any more. Nine of the twelve links went here, each with no copy, and three in the review of
`work`. A test keeps them out. A person notices nothing, but for the texts below.

**Next:** nothing. The list `circle:` in `se/tests/modules/testdata/between.yaml` is empty, and stays so.

## How each link went

| Link | The way |
|---|---|
| `release -> sentinel` | A place of a release is owned by `release` itself. Only the release writes there, so the name of the module said nothing |
| `sedoc -> settings` | The reading of the tags moved down into `se/internal/editable`. Both ask it there |
| `sentinel -> land` | `Beyond` asks Git alone, and only the sentinel asks it. It moved into `sentinel/part` |
| `learn -> sentinel` | `IsScript` moved down into `keep` |
| `learn -> install` | The name of SE's agent moved down into `io/harness/chatwords` |
| `sentinel -> testsel` | `cmd/se` hands `ByHand` and `Instead` to the part (`sentinelpart.New`, four required arguments) |
| `sentinel -> checks` | `NewIn` and `LineTakes` are handed in the same way. `Views` moved to the sentinel. `Patched` was one call of `sedoc`. `ManyName` moved into `sentinel/line` |
| `agent -> install` | `cmd/se` hands `Installed` and `Date` to the part (`agentpart.Run`, two required arguments) |
| `state -> install` | `EditableTags` moved up into `app`, with ten of the twelve names. `state.Start` gets `install.Verify` and `install.TestedOn()` as required arguments |

The small circles are gone too:

- **`io -> module`:** the part of the clock gets the workspaces, and no longer the host.
- **`msg -> resolve`:** `hubkit` makes the fixture of the built-in manifests. The kit holds the recorded ones.
- **`pages <-> process/pages`:** the three pages stand in `se/internal/pages`. They were always of that module.

## What keeps it open

`boundary.Circles` reads the imports, as the other checks of the boundary do. `TestNoFoldersNeedEachOther` runs it with each change of Go code. It names the import, the way
round and what to do. A link on the list `circle:` that closes nothing any more is an error too, so the list only shrinks.

## Lines that a join must keep

- **`sentinel`:** in `part/part.go` the four types, `New` and the methods of `Part`. In `part/sentinel.go` the arguments `breaks`, `takes` and `byHand`. The files `part/byhand.go` and `part/views.go`.
- **`land`:** no `byhand.go`, and `state.Machinery(install.Verify(x))` in `prepush.go`.
- **`state`:** no `editable.go`, and the two last arguments of `Start`, the argument of `Machinery` and the one of `osSuite`. The tests call `start`, a helper in `config_test.go`.
- **`agent`:** the two arguments of `part.Run`, and `date` through `bandNotes`, `notesOf` and `readNotes`.
- **`checks`:** no `document.go`, no `Views`, and `line.ManyName` in `big.go` and `handover.go`. The names of the checks stand in `contract.cue` there.
- **`testsel`:** nothing. No line of it changed.
- **`checks` with `checks/takes`:** when that package leaves the folder of `checks`, `sentinel/part` can call it. Then `views.go`, `line.ManyName` and the argument `takes` go.
- **All:** `msg.Wiring` and its kin are in `msg/wiring`, and the table of the open points is in `msg/openpoint`. A test that uses the fixture of the built-in manifests with the
  kit alone calls `hubkit.Load`.

## What a person can see

- Contracts that do not compile are refused with the file and the line. The refusal named no line before.
- A refusal about a name that no contract has points to the `contract.cue` of a module, and no more to `contracts.cue`.

## Proposal: join neither of the two pairs

Each pair was joined on trial and measured with `fair.py`. The reach of all of SE was 35.4 % with this branch then, before the join with `work`.

| Pair | Reach when joined | Why it costs |
|---|---|---|
| `hub` with `module` | 35.6 % | A module from outside links `module`, as the test module echo does. It would link the hub with its whole NATS server |
| `settings` with `settingsfile` | 35.9 % | `process`, `state` and `agent/part` read the file alone. They would hang on all of `settings`. `component` must join too, for it stands between |

The pairs change together because one file has two sides: who writes it, and who reads it. A join would win only that the two sides stand in one folder.
**So leave both as they are,** and count the pairs again at the next overhaul.
