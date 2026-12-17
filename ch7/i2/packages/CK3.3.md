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
estimate_min: 150
---
# CK3.3 Background runs

Rework after send-back: the element runs live in the hub daemon. In a new session, the counts I, W, E and C show
numbers within a few minutes, and open tests run when their inputs are quiet. The integration test moves into this
package, because the daemon parts that make it live are now here.

## Changes at send-back

The person sent the design output back: "if its not yet running, we cant just close it. we need to forward the
integration test to somewhere where it fits."

The output said "reached in the element, not yet in a running SE", and HUB1.4 was named to start it. Since then,
PS3.7 gave the daemon parts (`hub.Host.Each`), and AB5.4 and HUB1.11 use them. So the live start fits here, and the
integration test with it. Three things were missing on the live path, found while checking MS1.1:

- Nothing writes `clock/minute` in a running SE. The element waits for the minute, so it never runs. The Work
  module's minute check waits for it too.
- Nothing starts the element.
- Nothing runs a check at the start of a session, so `findings/checks` stays unknown and I, W, E, C show `?`.
  The values are in the daemon's memory only (DEC-U73), so each new daemon starts unknown.

The person's rule from the blessed input stays for checks as well as tests: nothing runs while the person works;
only inputs untouched for the quiet time (default 5 minutes) are checked or tested.

### For the person (rework)

1. **What you get:** in a new session the band's I, W, E and C show numbers once the tree has been quiet for the
   quiet time. Open tests run as blessed. You do nothing.
2. **Decision P1, the first check:** at the first quiet minute of a workspace, SE runs `se check --all` once, in
   the background, at low priority. Rejected: `se check --changed`, which counts only the changed files, so the
   band would show a fraction of the findings. Rejected: a run at once at session start, against your rule.
3. **Decision P2, a setting for checks:** `checks.background`, `on` by default, so the counts show with no setup.
   `tests.background` stays `off` by default, as blessed. Rejected: one setting for both: a project may want counts
   but no test runs.
4. **Where the integration test goes:** into this package, as a real-daemon test in `se/cmd/se/` (R-1 below), with
   `tests.quiet` at its minimum of 1 minute. It also checks MS1.1's open half: `se status` shows numbers for I to C.
5. **Risk:** `se check --all` on this repository is heavy; one run at a time per workspace, at low priority
   (`nice`), and never twice for one commit.

### Decisions (rework)

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | A `clock` part of the daemon writes `clock/minute` into each workspace bus it opens. It writes at once, then at each new minute of the daemon's clock. | The element and the Work module wait for it; no writer runs. One writer per workspace (CL1). | A timer in each element. |
| L2 | A `checks` part of the daemon starts the element per workspace through `Host.Each`, only where `se.yaml` is at the top. It builds the workspace's I/O as `se` does (`modules(top)`), and sends the element's findings to `findings/checks` through the checks' own `change` path. | PS3.7's pattern; HUB1.4's job done here; a foreign project gets nothing (C13). | Wait for HUB1.4 or MOD1: the person wants it running now. |
| L3 | The first check (P1): when a workspace opens, the part waits until every changed file of the tree is quiet. Then it starts `se check --all` detached, at low priority. Until then it looks again each minute. A run is never started twice for one commit and one set of changed files. | The counts need the whole tree; the person's rule. | `--changed` only; a run at once. |
| L4 | After the first check, each minute, the changed files that are quiet and changed since their last check get `se check <paths>`. With `tests.background on`, their open tests run as blessed (B7 to B10). | The same quiet rule for checks and tests. | Checks after each edit. |
| L5 | One detached run per workspace at a time; a run that is still going makes the next minute wait. | The OOM seen in this container during a check run; no run piles up. | A queue of runs. |
| L6 | New setting `checks.background` (`on`/`off`, default `on`) in the Checks manifest, read like `tests.background` (project and default sources only). | P2. | |
| L7 | The integration test of the card lives in `se/cmd/se/` as `TestRealBackgroundLive` (`SE_REAL=1`). | The daemon parts are in `se/cmd/se/`; that is where the live path is. | A story case: the stories do not run a daemon. |

### Tests (rework)

- C-1 `TestClockPartWritesTheMinute` (`cmd/se`, fake clock): each opened workspace gets `clock/minute` at once and
  at each new minute.
- C-2 `TestChecksPartOnlyInAProject`: no `se.yaml`: the element does not start.
- C-3 `TestFirstCheckWaitsForQuiet`: a changed file edited 2 minutes ago: no run; at the quiet time: one
  `se check --all`; a second minute starts nothing more.
- C-4 `TestQuietFilesChecked`: after the first check, a file quiet for the quiet time gets `se check <path>`.
- C-5 `TestOneRunAtATime`: a run still going makes the next minute start nothing.
- C-6 `TestChecksBackgroundOff`: with `checks.background off`, no check starts; tests follow `tests.background`.
- R-1 `TestRealBackgroundLive` (card, `SE_REAL=1`): a real daemon; a project with `se.yaml`, `tests.quiet: 1`,
  `tests.background: on`, one changed Markdown file with a long sentence and one changed Go file with a test. Within
  3 minutes `se status` shows numbers for I, W, E and C (W at least 1), and the open test's result is in
  `.se/results/`.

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

## Red

I wrote the element before its tests. To see each test fail for its reason, I then ran the tests against stubs:
`Minute` started nothing, `ReadMode` gave the defaults, and `Line` gave "".

- B-1 `TestBackgroundOnQuiet`: `runs at minutes []: []; want one run at minute 5 of b/b_test.go::TestB`
- B-2 `TestBackgroundOff`: `on: the line is ""`
- B-3 `TestSessionValueIgnored`: `the note: ""`
- B-5 `TestDetachFails`: `[] []; want no run and one finding with the remedy se test`
- B-6 `TestNotWhileWorking`: `runs at minutes []; want [11]`
- B-7 `TestBusySecondInput`: `runs at minutes []; want [9], 5 minutes after the edit of b`
- B-8 `TestHandEditCounts`: `runs at minutes []; want [9]`
- B-9 `TestOnceForOneState`: `runs at minutes []; want [5] only`
- B-10 `TestQuietSetting`: `runs at minutes []; want [10]`
- B-4 `TestNoOpenTestsNoRun` passed on the stub, because a stub starts nothing. It also passed when I removed the
  "pending" filter: after a kept pass, the selection gives no test at all. It guards the case, not that one line.
- The old case F30.v (`se/tests/cases/RF.json`) failed after the change: `stdout_contains "tests: 1 selected,
  running in the background"`. It now asks for the new line.

## Design output

Outcome: When the project allows it, SE runs the open tests by itself once their inputs are quiet for 5 minutes, so
no run competes with active work. **Reached in the element, not yet in a running SE.** The element is built and
tested on the fake hub. No process starts elements yet; HUB1.4 starts it.

### For the person

1. Built as blessed: with `tests.background` `on`, an open test starts only when none of its inputs changed for 5
   minutes. SE looks once each minute. A test starts once for one state of its inputs.
2. Changed: the quiet setting is `tests.quiet`, not `tests.background.quiet`. In `se.yaml`, `tests.background` cannot
   hold a value and a sub-key at the same time.
3. Changed: SE does not need the edit events. Each minute it reads the files that differ from the last commit and
   hashes them. Agent edits and edits by hand count the same, and a daemon restart only starts the wait again.
4. After an edit, the agent sees "tests: 1 open, run in the background when quiet for 5 min". A run that cannot
   start gives a warning with the remedy `se test`.
5. Decided alone: I changed the old case F30.v to the new line. It asked for a run at once after the edit, which
   your note takes away.

### What was built

- `se/internal/testsel/background.go`: `Mode`, `ReadMode` (project and default sources only; a session value gives
  a note), `modeOf` (falls back to `se.yaml` while no writer answers `settings/effective`), `Background` with
  `Minute` and `Start` (watches `clock/minute` as the instance `checks`).
- `se/internal/testsel/testsel.go`: `AfterChange` gives the findings and the line, and starts nothing. `Settings()`
  and the old start are removed (DEC-U52); `app.go` no longer registers them.
- `se/internal/registry/manifests/checks.yaml`: `tests.background` (text, `off`/`on`, default `off`) and
  `tests.quiet` (int, default 5; outside 1 to 120 the default applies). Both default fixtures were written again
  with `-update`.
- Contract change: `checks.clock: clock/minute` in `wiring.yaml` and `clock: in state` on the `checks` port in
  `ports.yaml`, with the copies in `se/internal/hub/contracts/`. `contracts.json` did not change. `contracts.md` and
  `se/tests/contracts/cases.json` were generated again.
- Tests: B-1 to B-11 in `background_test.go`. In `background_contract_test.go`: three `settings/effective` reader
  tests, three `clock/minute` reader tests and a start test on the fake hub. `verify65.py` lists the three
  `clock/minute` tests under CK1.3, the first package of `checks`; this package wrote them because it added the wire. The old `TestAfterChange` is removed; B-2 and B-11 carry its cases.
- `gofmt`, `go vet ./...`, `GOOS=windows go vet ./...`, `go test -count=1 ./...` (also `SE_HUB_OFF=1` for
  `testsel`) and `verify65.py` pass.

### Differences from the design input

- No `Noted` call from the PostToolUse handler (B7): the element reads the changed files from Git (B8 kept, wider).
- `tests.quiet` in place of `tests.background.quiet` (B1).
- `modeOf` reads `se.yaml` while no writer answers `settings/effective`. Without it, the hook path reads the default
  and never shows the line.
- The failure finding has the rule `se-006` (SE failed at its own work). A new rule would break the fixed list of
  old rules in `checks`.
- New test B-11 for the `se.yaml` fallback, and the three `clock/minute` reader tests of the new wire.

### Findings for later packages

- HUB1.4: start `testsel.NewBackground(x).Start(port, report)` on the `checks` port of each workspace, and send the
  reported findings to `findings/checks`. → no issue: the rework's `checks` daemon part does this.
- `contracts63.py` gives the error "outside thing 'git-host' has 2 owning I/O modules: ['work', 'vc']" on the base
  too. It also needs `cue` v0.13.2, which this container did not have. → mb-89/SE#2767 (MSG1.9; cue is v0.18.1 now)
- `ReadMode` checks the range of `tests.quiet` itself. The settings resolver has no range for an int parameter.
  → mb-89/SE#2656 (ST1.8 gives int ranges)

### Time

- **Work:** 55 min (element, tests, contract change, design output).
- **Overhead:** 20 min (reading the code paths, base merges, the `cue` install, full test runs, report).
- **Lost:** 10 min (a rule ID already taken, the quiet key's clash in `se.yaml`, fixtures to write again).

## Red (rework)

- C-3 `TestFirstCheckWaitsForQuiet`: `check runs [] at minutes []; want se check --all once, at minute 8`.
- C-4 `TestQuietFilesChecked`: `check runs [] at minutes []; want --all at 5, then c/c.go at 12`.
- C-5 `TestOneRunAtATime`: `0 runs started while the first still ran; want 1`.
- C-6 `TestChecksBackgroundOff` passed on the stub (no checks at all); it guards the off switch.
- R-1 `TestRealBackgroundLive`, first run: `se status after 4 minutes: "Q ? N ? S ? I ? W ? E ? C ?"`: the test sent no
  session start, so the daemon opened no workspace and the parts never started (see the second difference below).

## Design output (rework)

### For the person

- **Outcome reached on the live path.** R-1 passes on a real daemon in 74 s: `se status` showed `I 0 W 3 E 0 C 0` and
  the open test's result was in `.se/results/`. In this repository, after a session start on a clean tree, `se status`
  showed `SE: Q ? N ? S ? I 0 W 6306 E 288 C 0` within 40 s, and the band's feed carried the four counts.
- MS1.1's open half (I to C) is closed by this package. Q, N and S stay `?` (AB5.6, blocked by WQ5.1 and MOD1).
- The counts are large here: 6306 warnings are mostly prose findings of the repository's Markdown files.

### What was built

- `se/cmd/se/background.go`: the daemon part `background(env)`: `minutes(c)` writes `clock/minute` per workspace
  (the existing CL1 writer, `clock.Start`); `checker` starts the element only where `se.yaml` is at the top;
  `startChecks` builds the workspace I/O and runs the element on the `checks` port; findings of a failed start go to
  `findings/checks` through `checks.Apply`. `main.go` hands the part to `hub.Serve`.
- `se/internal/testsel/background.go`: `Mode.Checks` (`checks.background`); `Background.Check`, the blocking runner;
  `checks` (L3, L4): the first `se check --all` once every changed file is quiet, once per commit and state; then
  `se check <paths>` for quiet files changed since their last check; one run at a time (L5).
- `se/internal/io/programs`: `Real.RunSelf(args)` starts SE itself at a low priority (`nice 10` on Unix) and waits.
- `checks.background` (`on`/`off`, default `on`) in the Checks manifest; fixtures written again.
- Tests: C-1 and C-2 (`cmd/se/background_test.go`), C-3 to C-6 (`internal/testsel/checks_bg_test.go`), R-1
  (`cmd/se/background_real_test.go`, `SE_REAL=1`).

### Differences from the design input (rework)

- L5's "one run at a time" uses a blocking runner that the element tracks, not a detached run: a detached run cannot be
  seen to end. The test runs stay detached (`se test`), as blessed.
- The parts start where the daemon opens a workspace (`Host.Each`): at the first hook of a session there. R-1 sends a
  session start, as Claude Code does. A plain `se` call in a folder opens no workspace in the daemon.
- `se check` exits 1 when it finds errors; the runner counts that as a finished run.

### Findings

1. `se status` shows the counts only after a writer of `work/state` ran (`se next` or `se mcp`, WQ1.2). In a session
   `se mcp` runs, so the band gets them; R-1 calls `se next` itself. → no issue: the Work module's live start is MOD1's
   (mb-89/SE#2678).
2. The first check waits until the changed files are quiet (5 minutes by default): with uncommitted edits, the counts
   come 5 to 6 minutes after the last edit. → no issue: the person's rule.

### Decided without a person

- A blocking runner for checks (L5). Sure: high.

### Time

- **Work:** 70 min (merge and port of the base, element checks, parts, R-1). **Overhead:** 20 min. **Lost:** 15 min
  (R-1 without a session start; a racy clock test; a too-short wait).
