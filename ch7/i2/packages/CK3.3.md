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
estimate_min: 50
---
# CK3.3 Background runs

Outcome: When the project allows it, the tests that an edit opens run by themselves in the background, and the agent
works on.

## For the person

1. New project setting `tests.background`, values `off` (default) and `on`. You set it with `se cfg set
   tests.background on --project --why "..."`.
2. With `on`: after each edit, SE starts `se test` in the background for the open tests of that edit. The agent sees
   one line, "tests: 3 open, running in the background". The results come back as findings later.
3. With `off`: SE only lists the open tests as findings. Nothing runs until somebody calls `se test`.
4. Main choice: only the project setting counts. A session value of `tests.background` is ignored, with a note. The
   requirement says "where the project settings allow it". Rejected: the normal rule "session wins over project".
5. Risk taken: two edits close together can start two background runs. They do not lock each other; the Go test
   cache makes the second run cheap.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | Register `tests.background` in the Checks manifest (`registry/manifests/checks.yaml`): type text, values `off`, `on`, default `off`. | ST1.1 R2: the manifests are the registry; guards use the same `on`/`off` form. | A Go default map (`testsel.Settings`, old `state.Read`); a bool type. |
| B2 | Read the value from `settings/effective` (ST1.1). Take it only when its source is `project` or `default`. A `session` source gives the note "tests.background is a project setting; the session value is ignored". | F29.d names the project settings. | Session wins (F11.e general order). |
| B3 | Port old `AfterChange` into `background.go` as `Background(x, eff, p)`. Remove the old body and `testsel.Settings` (DEC-U52, no second path). | Reuse; one path. | A new trigger. |
| B4 | "Open tests" are the tests of `Pending(p)`: affected by the edit, no kept pass for their inputs now (after CK3.2's contract rule). | F26.b and F29.d use the same set. | Every affected test. |
| B5 | The background run is `se test <ids>` through `Programs.Detach`, with the open test ids as the ask. It only writes `.se/results/`. It never commits and never pushes. | CK3.1 S9 (the ask); DEC-U82. | A goroutine in the daemon: it dies with a hook call. |
| B6 | No lock and no counter between runs. | DEC-U85: a claim is no lock; no need shown yet. | A hub claim per workspace. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| After an edit | the daemon's PostToolUse handler (DEC-U84; today `app.go` through `checks.After`) | Go call `testsel.Background(x, eff, path)` | the changed path, the effective settings | `[]api.Finding` (`tst-001`, one per open test) and one line for the agent |
| The setting | this package | hub value `settings/effective`, key `tests.background` | - | `{value, source, by, why}` |
| Set the setting | person | CLI `se cfg set tests.background on --project --why <text>` (ST1.2) | `settings/set` | `settings/effective` |
| Start a run | this package | `sio.Programs.Detach([]string{"test", <id>...})` | the test ids `<file>::<Test>` | error or nil; on error the line "tests: did not start in the background (<cause>); remedy: se test" |

## Tests

Element tests in `se/internal/testsel/background_test.go`, with the programs fake and a fixed `settings/effective`:

- B-1 `TestBackgroundOn` (the card, setting 1): project `on`; an edit opens two tests; `Detach` gets `test` and both
  ids; the line says "2 open, running in the background".
- B-2 `TestBackgroundOff` (the card, setting 2): default `off`; the same edit gives two findings and no `Detach`.
- B-3 `TestSessionValueIgnored`: session `on`, project unset: no `Detach`; the note names the project setting.
- B-4 `TestNoOpenTestsNoRun`: the tests have kept passes: no findings, no `Detach`, no line.
- B-5 `TestDetachFails`: the fake refuses: the findings stay, the line gives the remedy `se test`.
- Contract: the three `settings/effective` rows of the verification list, as the instance `checks`.

## Open

- None for the person. Finding for HUB1.7: if overlapping runs show a cost, a usage count of background runs can
  stop a second start.
