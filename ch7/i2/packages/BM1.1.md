---
id: BM1.1
title: Replay
group: BM1
serves: [DEC-10g, DEC-U12, Q1]
in: [LOG1.2, AB1.2, MSG1.2]
where: [tools/benchmark/replay/]
---
# BM1.1 Replay

For the person:

- A benchmark tool replays a recorded session through today's SE, with no model and no cost. It says whether SE now decides each tool call the same way as it did then.
- It also times each hook call against the 50 ms budget. Over budget is shown, never a failure, so a slow machine does not fail SE.
- The recorded decisions come from the session's log; they are not stored a second time.
- Until the guard is built, the report says on its first line that no guard answered. It does not hide that.
- Left out: runs with a real model, with and without SE, and the history (the next benchmark package). No container is needed.

## What the package does

It replays a recorded session through SE's hook client and its responders, in memory, with no model and no
container. For each tool call it compares the verdict of today's SE with the verdict that the session's log
recorded. It reports the differences and the time of each hook call against the budget. This measures SE's
overhead on every version at no model cost (DEC-10g). Quality runs with and without SE are BM1.2.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | The code is in `se/tools/benchmark/replay/` (package `replay`), with the program in `cmd/se-replay/` below it. | The card's `tools/benchmark/replay/`, inside the Go module: only code below `se/` can import `se/internal`. The benchmark is a component of SE's own clone (DEC-U12). | Top-level `tools/`: it cannot use the hook client or the hub. |
| B2 | AB1.2's `run`, `session`, `action` and `failed` move from `cmd/se-hook` (package `main`) to `se/internal/agent/hookclient`, unchanged. `se-hook`'s `main` calls `hookclient.Run`. AB1.2's tests move with them. | AB1.2's finding: replay goes through `run` with the fake hub. A `main` package cannot be imported. | A copy of `run` in the replay: two clients that drift apart, and the replay would no longer measure SE's hook. |
| B3 | A recording is a folder: `events.jsonl` (one Claude Code hook event per line, AB1.2's `testdata/session.jsonl` format) and the session's log file (`se-log/1`). | The log is the store for replay (DEC-10d). The events are what the harness sends. | The harness transcript: its reader is AB2.4, not built. |
| B4 | The recorded verdicts come from the log through `log/read`: each line of `kind: finding` or `kind: override` whose text starts with a guard name (PS3.1 R12). A tool call that has no such line was allowed. | One home for what SE decided. LOG1.2 gives the lines in order. | Store the verdicts again beside the events: a second home that can disagree. |
| B5 | Replay runs each event through `hookclient.Run` on an in-memory bus (HUB1.2's static bus). The bus has the responders that SE has today: the Log on a fake store (LOG1.1, LOG1.2). It also has every other responder that the element list of the hub starts. With no `guard/check` responder, every call passes with AB1.2's critical finding; the report says so in its first line. | The replay must measure the SE that ships, not a test set-up. Until PS3.1 merges, the responder is missing and the report must not hide that. | A fake guard in the replay: it would measure nothing real. |
| B6 | The settings of the replay are the session's recorded settings: the `override` lines of the log switch the same guards off at the same place. | A guard the person switched off in the session must not show as a new refusal. | Replay with defaults only: every override would show as a difference. |
| B7 | "Same verdicts" compares, per tool call in order: allowed or refused, and the guard name. Cause and remedy texts are not compared. | Texts change with every wording fix; the decision is what matters for Q1. | Compare the whole verdict: every text fix is a difference. |
| B8 | Time: the replay takes each hook call's time from the clock port. In a test the clock is a fake; the program uses the real clock (the benchmark may measure time, brief). The report gives the count, the median, the 95th percentile and the maximum per event kind. It compares them with the budget of 50 ms per hook call (AB1.2's card, Q2). Over budget is a line in the report, not a failure of the replay. | Q2 is a timing budget; only the benchmark measures time. | Fail the replay over budget: a slow machine would fail the benchmark, not SE. |
| B9 | The report is YAML on standard output, format `replay/1`: SE's version (from the build), the session, the counts, the differences and the times. Exit code 0 when the verdicts are the same, 1 when they differ, 2 on an error. One `log/append` line (`kind: operation`) records each replay. | BM1.2 keeps the history as items (`tools/benchmark/history/`, IT1.3 P2); it takes this report as its input. YAML for data (C10). | Write history items here: BM1.2's card. |
| B10 | The recording in the tests is AB1.2's `testdata/session.jsonl` and a log written for it in the test. No recording of a real session is added. | AB1.2 Open 5: the recorded session is partly made. A real one replaces it later; the replay reads either. | Record a real session now: needs a person's run. |
| B11 | GN5-4 (a container engine): none. The replay needs no container. | DEC-10g rejected the Harbor dataset because it needs a container engine. | |

## Ports and message types

- Calls `log/read` (`request` → `log`) and `log/append` (`request` → `answer`), as the instance `benchmark`.
- Through the hook client (instance `agent`): writes `session/events`, calls `guard/check` (`action` → `verdict`).
- Types: `msg.Request`, `msg.Log`, `msg.Answer`, `msg.Action`, `msg.Verdict`, `msg.Session`.
- Not called, so their contract rows are skipped: `items/put`, `items/query` (history, BM1.2), `release/status`
  (the release advice, BM1.2), `session/start` (runs with a model, BM1.2).

## Tests

Contract (`se/tools/benchmark/replay/contract_test.go`, instance `benchmark`, fake hub):

- C1, C2 `log/append`: the ask is within assume; the answer of "an operation" is taken.
- C3, C4 `log/read`: the ask is within assume; the answer of "the overrides since the last retro" is taken.

Element (`se/tools/benchmark/replay/replay_test.go`, fake clock):

- P1 `TestSameVerdicts` (the card): the recorded session with its log replays with no difference; exit 0.
- P2 `TestChangedVerdictIsADifference`: a log that records a refusal where today's SE allows gives one difference.
  It has the tool call's place, the old and the new verdict; exit 1.
- P3 `TestOverrideReplayed`: an `override` line in the log switches the guard off for the rest of the replay.
- P4 `TestNoGuardResponderIsReported`: with no `guard/check` responder, the report's first line says so.
- P5 `TestTimesAgainstBudget`: with a fake clock that gives 60 ms for one call, the report shows one call over
  the 50 ms budget. It also shows the median and maximum.
- P6 `TestReportFormat`: the report parses as `replay/1` and names the version and the session.
- P7 `TestBadRecording`: a missing `events.jsonl`, an unreadable event line, or a missing log is refused with
  cause, expectation and remedy; exit 2.

Hook client: AB1.2's T1 to T8 and C1 to C3 pass unchanged after the move (B2).

## Red

The first run, on a stub of the package (`Run` gives "not built", `Command` gives -1):

- C1 to C4 `TestContractLog*`: `contract_test.go: Run: not built`
- P1 to P6: `replay_test.go: Run: not built`
- P7 `TestBadRecording`: `no events: exit -1, stdout ""; want exit 2 and no report` (and the same for a bad line, no
  log and empty events); `a good recording: exit -1, stdout "", stderr ""; want exit 0 and the report`

The hook client's tests (AB1.2 T1 to T8, C1, C3) passed after the move, before the replay existed.

## Design output

**Built.**

- `se/internal/agent/hookclient/`: AB1.2's client logic, moved from `cmd/se-hook` (B2). `Run` and `Action` are now
  exported; the constants are `Instance`, `Wait`, `EventsName`, `GuardName`. The tests moved with the code. R1 (the
  built programs with a real hub) stays in `cmd/se-hook`, because it builds that program.
- `se/cmd/se-hook/main.go`: opens the hub and the files port and calls `hookclient.Run`. No change in behaviour.
- Merge with AB1.3: its identity at a session start moved into `hookclient.Run`, which now takes a files reader.
  `identify_test.go` moved to `hookclient` with the other client tests. The replay gives a reader that reads no
  file, so a recorded start answers as in a session with no installed SE.
- `se/tools/benchmark/replay/replay.go`: `Load` (a recording folder as an `fs.FS`), `Run`, `Report`, `Command`.
- `se/tools/benchmark/replay/cmd/se-replay/`: the program, `se-replay <recording folder>`.

**What the report says.** Each report has `found` (plain sentences: the counts, same or other verdicts, time
against the budget) and `cannot_see` (the limits, the same in every report). The limits are these. No model ran, so the
replay does not show if an agent works better with SE. It checks only SE's own decisions per tool call and the time
of each hook call. It does not compare cause and remedy texts. The times are in one process, without the start of
the se-hook program. It replays only the events that the recording holds. With no guard, the first line is a
comment that says "no guard answered", and `unguarded: true`.

**Differences from the design input.**

- B4, the place of a recorded refusal. The Log line has no tool use id, and `msg.Action` has none either. So the
  replay places a refusal line by the action it names: `guard.<id> refused <tool> "<args and paths>": <cause>`
  (`replay.Key`). A line without the action takes the next tool call that today's SE refuses with the same guard.
  A line that no call matches is a difference of its own. PS3.1 must write its refusal lines in this form (finding
  F1).
- B5: no element list starts responders today. The replay starts the Log on a store that reads the recording's log,
  and the responders of `replay.Responders()`. That list is empty: PS3.1 adds its guard there (finding F2).
- B6: no settings responder and no guard read settings yet. So the replay applies an override on the verdicts. From
  the tool call after the last placed refusal, today's refusals by that guard count as allowed. `guard=*` switches
  every guard off. When PS3.1 reads settings, the replay can write the setting on the bus in place of this.
- B8: times are given to the microsecond, because an in-process hook call takes well under 1 ms.
- B9: the replay's log line goes to session `replay-<recorded session>`, so it does not change the recorded
  session's log. The program writes it to the project's state folder; if that fails, it warns and goes on.
- The events file may hold events that SE does not read (PermissionRequest). The hook client passes them; the
  report times them under the kind `unknown`. Only a line that is not JSON, or has no `hook_event_name`, is refused.

**Contract rows skipped** (no call in this package): `items/put` 4, `items/query` 2, `release/status` 3,
`session/start` 2. They belong to BM1.2.

**Checks.** `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. Also with `SE_REAL=1` and `SE_HUB_OFF=1` for
`cmd/se-hook`, `internal/agent/...` and `tools/...`, and with `-race` for the new packages.

**Findings for later packages.**

- F1 (PS3.1): write each refusal as a log line of kind `finding`, text `guard.<id> refused <replay.Key of the
  action>: <cause>`, and each override with text `guard=<id> why="..."`. Else the replay cannot place them.
- F2 (PS3.1): add the guard/check responder to `replay.Responders()`. Until then every report says "no guard
  answered".
- F3 (AB1.2, AB2.4): the action carries no tool use id. A field for it would let the guard log the exact call. That
  is a contract change (`contracts.cue`), so it is only a proposal.
- F4 (BM1.2): take `replay/1` from standard output as the input of the history. Exit code 1 means other verdicts,
  not a broken run.
- F5: the recording is still AB1.2's partly made session (B10). A real recorded session with its log replaces it.

## Open

Nothing for the person. The choices above are reversible.
