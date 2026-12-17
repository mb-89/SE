---
id: CK3.3
title: Background runs
group: CK3
kind: feature
serves: [F29.d]
in: [CK3.1, ST1.1]
do: "Run open tests in the background where settings allow."
out: background runs
where: [se/internal/testsel/background.go]
test: "both settings tested"
estimate_min: 75
---
# CK3.3 Background runs

Outcome: When the project allows it, SE runs the open tests by itself once their inputs are quiet for 5 minutes, so
no run competes with active work.

## For the person

1. Answer to your note: SE now runs an open test only when none of its inputs changed in the last 5 minutes. No run
   starts directly after an edit.
2. Two project settings: `tests.background` (`off` default, or `on`) and `tests.background.quiet` (minutes, default
   5). You set them with `se cfg set ... --project --why "..."`.
3. With `on`: each minute, SE looks at the edited files. When a file and all other inputs of its open tests are quiet
   for 5 minutes, SE starts `se test` for those tests. Results come back as findings.
4. With `off`: SE only lists the open tests as findings. Nothing runs until somebody calls `se test`.
5. Main choice: "touched" means an edit event or new file content, so edits by hand also count. Rejected: a check
   of "agent is in a turn", because a person can work with no agent.
6. Risk taken: SE keeps the list of edited files in memory. After a daemon restart, older open tests stay findings
   only, until the next edit of their files.

## Changes after send-back

- The trigger moved from "after each edit" to "each minute, for inputs quiet for 5 minutes" (B7, B8).
- New setting `tests.background.quiet` (B1). A test with one busy input waits, also when its other inputs are quiet
  (B9).
- A test starts at most once for one state of its inputs (B10). New tests B-6 to B-9. Estimate up from 50 to 75.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | Register `tests.background` (text, `off`/`on`, default `off`) and `tests.background.quiet` (whole minutes, 1 to 120, default 5) in the Checks manifest. | ST1.1 R2: the manifests are the registry. The person named 5 minutes; a project can need more. | A Go default map; a fixed constant. |
| B2 | Read both values from `settings/effective` (ST1.1). Take them only when the source is `project` or `default`. A `session` value gives a note and is ignored. | F29.d names the project settings. | Session wins (F11.e). |
| B3 | Port old `AfterChange` into `background.go`. Remove the old body and `testsel.Settings` (DEC-U52). | Reuse; one path. | A second path. |
| B4 | "Open tests" are the tests of `Pending(p)`: affected by an edit, no kept pass for their inputs now. | F26.b and F29.d use the same set. | Every affected test. |
| B5 | The run is `se test <ids>` through `Programs.Detach`. It only writes `.se/results/`. It never commits or pushes. | CK3.1 S9; DEC-U82. | A goroutine in a hook call. |
| B6 | No lock and no counter between runs. | DEC-U85: a claim is no lock. | A hub claim per workspace. |
| B7 | After an edit, the element only notes the path and the time of the clock port. It gives the findings, starts nothing. | The person's note: no run while we work. | A run at each edit (the version sent back). |
| B8 | The element reads `clock/minute` (CL1) from the hub. At each minute it takes the noted paths that are quiet: no edit event and no new content hash for `quiet` minutes. A new hash sets the touch time to that minute. | The hub already gives the minute; the hash catches edits by hand, with no new port method. | Its own timer; one wait timer per edit; a file time (`sio.Files` has no stat). |
| B9 | A test runs only when all its noted inputs are quiet. The tests of busy paths are taken out of the set of quiet paths. | "Only tests where the input has not been touched". | Per path only: a test with a busy second input would run. |
| B10 | The element keeps, per test, the hash of its inputs at the last start. It does not start the same test again for the same hash. A quiet path leaves the list once its tests started. | No repeated run each minute. | A run each minute while the tests stay open. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| After an edit | the daemon's PostToolUse handler (DEC-U84) | Go call `testsel.Noted(x, eff, path)` | the changed path, the effective settings | `[]api.Finding` (`tst-001`, one per open test) and, with `on`, the line "tests: 2 open, run when quiet for 5 min" |
| Each minute | the hub | subject of `clock/minute`, handler `testsel.Quiet(x, eff, minute)` | `{minute}` | the started test ids, or none |
| The settings | this package | hub value `settings/effective`, keys `tests.background`, `tests.background.quiet` | - | `{value, source, by, why}` |
| Set a setting | person | CLI `se cfg set <key> <value> --project --why <text>` (ST1.2) | `settings/set` | `settings/effective` |
| File content | this package | `sio.Files.Read(path)` | the noted path | its bytes, hashed |
| Start a run | this package | `sio.Programs.Detach([]string{"test", <id>...})` | the test ids `<file>::<Test>` | error or nil; on error the finding "tests: did not start in the background (<cause>); remedy: se test" |

## Tests

Element tests in `se/internal/testsel/background_test.go`, with the fake clock, the programs fake and a fixed
`settings/effective`. No test sleeps.

- B-1 `TestBackgroundOnQuiet` (the card, setting 1): project `on`; an edit opens two tests; the clock moves 5 min; at
  the minute `Detach` gets `test` and both ids.
- B-2 `TestBackgroundOff` (the card, setting 2): default `off`; the same edit and 5 min give two findings, no `Detach`.
- B-3 `TestSessionValueIgnored`: session `on`, project unset: no `Detach`; the note names the project setting.
- B-4 `TestNoOpenTestsNoRun`: the tests have kept passes: no findings, no `Detach`.
- B-5 `TestDetachFails`: the fake refuses: the findings stay, one finding gives the remedy `se test`.
- B-6 `TestNotWhileWorking`: edits at 0, 3 and 6 min: no `Detach` until minute 11.
- B-7 `TestBusySecondInput`: a test with inputs a and b; a quiet, b edited 2 min ago: no `Detach` for that test.
- B-8 `TestHandEditCounts`: no new edit event, but new file content at minute 4: the wait starts again.
- B-9 `TestOnceForOneState`: the test stays open after its run; later minutes start nothing new.
- B-10 `TestQuietSetting`: project `tests.background.quiet` 10: no run at 5 min, a run at 10 min.
- Contract: the `settings/effective` rows of the verification list, as the instance `checks`.

## Open

- None for the person. Finding for HUB1.7: if overlapping runs of two sessions show a cost, a usage count of
  background runs can stop a second start.
