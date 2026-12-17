---
id: RG1.5
title: Progress
group: RG1
serves: [Q15]
in: [RG1.1]
where: [se/internal/registry/progress.go]
---
# RG1.5 Progress

## What the package does

It reports progress for every operation that takes more than one second (Q15). The first report comes when the
operation has run one second; then one comes each minute until it ends. One wrapper serves both doors: the shell
writes a progress line on stderr, and the MCP server sends `notifications/progress` with the caller's
`progressToken` (RG1.3 finding). A tool does nothing for it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | `registry.Progress(clock, report, op)` runs `op` and calls `report` with the time since the start: at 1 s, then at each whole minute (60 s, 120 s, ...). | Q15: over 1 s, at least once a minute. The card: a two-second operation reports at least once. | Each minute only (the old `cli.Slow`): a two-second operation reports nothing. A report each few seconds: more lines than Q15 asks. |
| P2 | `report` runs in the goroutine that called `Progress`, never after `Progress` returns. A report that came due before the operation ended is given before `Progress` returns. | The caller's writer needs no lock, and a test with the fake clock is deterministic. | A goroutine that writes the reports: the MCP encoder would need a lock, and a line could come after the answer. |
| P3 | `Progress` takes the clock port (`Now`, `After`), as `cli.Timer` does. A nil clock runs `op` with no report. | The fake clock of `sio.Clock` makes the time; no test sleeps (the brief). | `time.After`: a test would wait real seconds. |
| P4 | The shell's line is `se: progress: <name>, <n> s` on stderr, the form of `cli.Slow`. | One form for old and new commands (C43 use 8). | stdout: it would mix with the answer. |
| P5 | The MCP server sends `notifications/progress` with `progressToken` from the call's `params._meta`, `progress` (the seconds since the start) and `message` (`<agent name>, <n> s`). With no token, it sends nothing. | The MCP rule: a server sends progress only for a request that gave a token. `progress` must grow each time. | Progress as text in the result: the agent sees it only at the end. |
| P6 | `cli.Line` and `mcp.Server` get a field `Clock`; `app` gives `x.Clock`. Only the hub call is wrapped. | The hub call is the operation that can be long. Parsing and the not-built refusal take no time. | Wrap the whole command: the same for the user, more code. |
| P7 | `cli.Slow` stays as it is. | `install` and `testsel` use it with their own tests and their own start time. | Port it onto `Progress` now: it changes two other elements' output, which is not this card. See Open 2. |

## Ports and message types

The clock port (`sio.Clock`: `Now`, `After`). No hub name is new. The MCP notification `notifications/progress` is a
message of the MCP protocol, not of the hub.

## Tests

In `se/internal/registry/progress_test.go`:

- P1 `TestTwoSecondsReportProgress` (card): an operation that takes 2 s of the fake clock reports at least once, at
  1 s.
- P2 `TestShortOperationIsQuiet`: an operation of 0.5 s reports nothing.
- P3 `TestLongOperationReportsEachMinute`: an operation of 3 minutes reports at 1 s, 60 s, 120 s and 180 s; no gap
  is over a minute.
- P4 `TestNoClockNoReport`: with no clock, the operation runs and nothing is reported; the error of the operation
  comes back.

In `se/internal/cli/progress_test.go`:

- P5 `TestShellReportsProgress`: a hub call that takes 2 s writes `se: progress: cfg set, 1 s` on stderr, then the
  answer on stdout.

In `se/internal/mcp/progress_test.go`:

- P6 `TestAgentGetsProgressNotifications`: a call with a `progressToken` that takes 2 s gets a
  `notifications/progress` with that token before the answer; a call with no token gets none.

## Red

The tests ran first against a stub: `Progress` ran the operation and reported nothing; `Line` and `Server` had the
field `Clock` and did not use it.

- P1 `TestTwoSecondsReportProgress`: `reports []; want at least one, at 1 s`.
- P2 `TestShortOperationIsQuiet` passed on the stub, as it must: it guards against a report that comes too soon.
- P3 `TestLongOperationReportsEachMinute`: the test hung and timed out (`panic: test timed out`): no report came.
- P4 `TestNoClockNoReport` passed on the stub; it guards the nil clock.
- P5 `TestShellReportsProgress`: `0 "finding.no-example = warn (session, person)\n" ""; want the progress line and
  the answer`.
- P6 `TestAgentGetsProgressNotifications`: `with a token: {"id":7,...}; want a notification, then the answer`.

After the first code, P5 and P6 failed for a reason in the code: the report given at the end said `2 s`, the time it
was written, not the time it came due. `Progress` now reports the time each report came due.

Mutation check after green: with the first report at one minute (the old `cli.Slow` rule), P1, P5 and P6 fail.

## Design output

**Built.**

- `se/internal/registry/progress.go`: `Timer`, `First` (1 s), `Every` (1 minute) and `Progress`.
- `se/internal/cli/line.go`: the field `Clock`; the hub call of a command runs in `Progress` and writes
  `se: progress: <name>, <n> s` on stderr.
- `se/internal/mcp/server.go`: the field `Clock`; a `tools/call` reads `params._meta.progressToken`, and the hub call
  sends `notifications/progress` while it runs. `serve` gets a function that writes a notification.
- `se/internal/app/`: `commandLine` and `serveMCP` give `x.Clock`.
- Tests: `registry/progress_test.go` (P1 to P4), `cli/progress_test.go` (P5), `mcp/progress_test.go` (P6).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. No old test changed. No test sleeps: the hub of P5 and P6
moves the fake clock in its call.

**Differences from the design input.** RG1 D4 says "the tool only names its steps". No tool names steps here: a
report gives the tool's name and the seconds. A responder that knows its steps can send them in its answer later.
`cli.Slow` stays (P7).

**Findings for later packages.**

- Progress covers the hub call of a shell command and of an agent tool. Work that a responder does after it answers
  (`release/start` runs "in the background", its result comes as `release/status`) is not covered. The element that
  does it must report through its value.
- `install` and `testsel` still use `cli.Slow` (first report at one minute). For Q15 they should move to
  `registry.Progress`; their tests check the old lines.
- The MCP notification reports seconds as `progress` with no `total`. A responder that knows the total could give
  it; the hub has no message for that yet.

## Open

1. **A report each minute after the first.** Provisional decision: 1 s, then each whole minute (Q15's floor).
   Question for the person: is one line a minute enough in the shell, or do you want one every 10 s?
2. **`cli.Slow` is not ported.** Provisional decision: P7. Question for the person: should RG1.5 have moved
   `install` and `testsel` to the one wrapper now, though their cards are elsewhere?
3. **What a person would have had to decide.** The card was marked for review. The choices were the report times
   (Open 1) and whether a responder names its steps (RG1 D4). The MCP form is the protocol's, so it needed no person.
