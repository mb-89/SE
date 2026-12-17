---
id: CL1
title: Clock
group: CL1
serves: [Q11.d]
in: [HUB1.2, MSG1.2]
where: [se/internal/io/clock/]
---
# CL1 Clock

## What the package does

It makes the clock module an element on the hub. The instance `clock` writes the value `clock/minute`: the time cut
to the minute, in UTC (`2026-12-14T09:12Z`). It writes the minute at its start and again each time the minute turns.
A pure core cuts a given time to the minute and builds the message; it reads no wall clock. The writer reads the
time only through `sio.Clock`, so the fake clock of the module drives it in every test.

There is no design input of a CL1 group in `prelim/design-input/`. The decisions below come from the card, the
contract `clock/minute`, the old clock module (C40) and quackitect's clock module (`src/modules/clock/`).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Extend the old module in place. `sio.Clock` (`Now`, `Sleep`, `After`, `Reference`), `Real` and `Fake` stay as they are. The new element is a writer on top of them. | Every old caller (log, hub stamps, testsel, showcase) uses `sio.Clock`. The card asks for a fake, and `Fake` exists. A small port: no new method. | A new clock interface with `Every` as in quackitect: one more method on every fake, with no caller that needs it. |
| C2 | The pure core is `Minute(t) string` and `Message(t) *msg.State`, in `minute.go`. They take the time as an argument. A test parses `minute.go` and fails on any call that reads the wall clock or waits. | The card: "the pure core reads no wall clock". A parse proves it; a text search would match comments. | Trust the code review: the card asks for a test. |
| C3 | The minute is the time in UTC, cut (not rounded) to the minute, as `YYYY-MM-DDTHH:MMZ`. | The invariant of `clock/minute` in `contracts.cue` and its example `09:12:41` → `09:12`. | quackitect's minute count from the Unix epoch: the contract asks for the text form. |
| C4 | The writer `Start(c, port)` writes the minute at once, then waits with `c.After` until the next minute boundary, and writes again. It writes only when the minute differs from the last write. | The value holds "a push each minute". One wake per minute. With the fake clock a test moves time and sees each write; no test sleeps. | quackitect's poll each second: 60 wakes a minute. It aligns two clock processes, but SE has one `clock` instance per hub. |
| C5 | The value follows the wall clock. When the wall clock jumps, the next write carries the new minute, also an earlier one. | The value is the time, not a counter. | Keep the minute monotonic: a reader would see a wrong time after a clock fix. |
| C6 | `Check(m)` is the invariant of `clock/minute` as a Go check: kind `clock` and `values.minute` in the form of C3. The contract test "writes within the invariant" uses it on every write. | `msg.State.Check` checks only the type; the invariant is the name's (MSG1.2 finding: write `assume` and invariants as Go checks per name). | A change to `msg.State.Check`: the type also holds the project and release states. |
| C7 | No instance starts in `main` now. | As PR1: `main`'s hub is lazy, and a writer would start the hub at every `se` call. The daemon, or the first reader (work), starts `clock.Start`. | Start it in `main`: a hub start for `se --list`. |
| C8 | One recorded fixture `state/09-12.yaml` holds the example "09:12". | `kit.Sends` checks a write against a fixture. A colon is not allowed in a file name on Windows, so the name uses `-`. | No fixture: `kit.Sends` would have nothing to compare. |

## Ports and message types

- Writes `clock/minute` (instance `clock`, port `minute`): type `state`, kind `clock`, one message.
- Uses `sio.Clock` (the clock door), `sio.HubPort` (HUB1.2), the kit (MSG1.2) and the fake hub (HUB1.2).

## Tests

Contract tests of `clock/minute` (`verification.md`, 3), on the fake clock always, and on the real clock with
`SE_REAL=1`, as one suite:

- M1 `writes example "09:12"`: with the clock at `2026-12-14T09:12:41Z` the value holds `{kind: clock, values:
  {minute: 2026-12-14T09:12Z}}`, provided, and `kit.Sends` passes against `state/09-12.yaml`.
- M2 `writes the default`: with no clock started, a reader gets the default: no message, not provided.
- M3 `writes within the invariant`: every message the writer writes over three turns of the minute passes `Check`.

The card's tests:

- M4 `TestCoreReadsNoWallClock`: `minute.go` calls no `time.Now`, `time.Since`, `time.Until`, `time.Sleep`,
  `time.After`, `time.Tick`, `time.NewTimer`, `time.NewTicker` or `time.AfterFunc`. A planted call fails the scan.
- M5 `the fake passes the same contract suite`: M1 to M3 and the old C40 suite run on `Fake`; on `Real` with
  `SE_REAL=1` (M1 then checks the minute of `Now`).

More:

- M6 `TestMinute`: the cut for a time with seconds, a time in another zone, the last second of a minute.
- M7 `the minute pushes as it turns`: no write within the minute; one write as it turns; none after `Stop`.
- M8 `TestCheck`: a wrong kind, no minute, seconds in the minute, and a zone other than Z each fail.

## Red

The tests ran first against stubs: `Minute` gave "", `Message` gave an empty state, `Check` passed all, and `Start`
wrote nothing and started no wait. Each test failed as below.

- M1 `TestMinuteContractFake/writes_example_09:12`: `the value after Start: provided false, 0 messages; want
  provided, 1 message`. `TestMinuteExample`: `0 messages, want 1`.
- M3 `TestMinuteContractFake/writes_within_the_invariant`: `the writer did not wait again within 5 s`.
- M6 `TestMinute`: `Minute(2026-12-14 09:12:41 +0000 UTC) = "", want "2026-12-14T09:12Z"` (and one line per case,
  for `Minute` and for `Message`).
- M7 `TestMinutePushesAsItTurns`: `the writer did not wait again within 5 s`.
- M8 `TestCheck`: `another kind: Check passed` (and one line per case: no minute, seconds, another zone, not text,
  another type, a broken message).
- M2 `writes the default` passed in red. The default comes from the hub (HUB1.2 R2), not from the clock; with no
  writer, the reader gets it. The test keeps the contract row, but it cannot fail for a fault of CL1.
- M4 `TestCoreReadsNoWallClock` passed in red: the stub core read no clock. A mutation check showed that it can
  fail. With `_ = time.Now()` planted in `Minute`: `the pure core reads the wall clock: [minute.go:21:39 time.Now]`.
  The test also plants a call under another import name and checks that the scan sees it.

## Design output

**Built.**

- `se/internal/io/clock/minute.go`: the pure core. `Name`, `Minute`, `Message` and `Check` (the invariant of
  `clock/minute`).
- `se/internal/io/clock/writer.go`: the element instance `clock`. `Start(c sio.Clock, port sio.HubPort)` gives a
  `*Writer` with `Stop` and `Err`.
- `se/internal/msg/kit/fixtures/state/09-12.yaml`: the example "09:12" of `clock/minute`.
- Tests: `minute_test.go` (M1 to M8, package `clock_test`, because the fake hub imports the clock) and
  `export_test.go`.
- The old module (`clock.go`, `sio.Clock`, `Real`, `Fake`) and its C40 suite are unchanged.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `go test -race` of the clock
module passes. `SE_REAL=1 go test ./internal/io/clock/` passes; on the real clock the suite checks the first write
only, because three turns of the minute take three minutes.

**Differences from the design input.** None in the decisions. `Writer.Err` came in during the build: a write that
fails after the start has no caller to return to, so the writer keeps it and tries again at the next turn.

**Findings for later packages.**

- RG1.5 (progress) and every other timing: use `x.Clock` (`sio.Clock`) of `sio.IO`, never package `time`.
  `Now` for a start time, `After` for a wait, `Sleep` only where a wait has nothing else to do. In a test use
  `clock.NewFake(t)` and `Advance`; the wait then fires at once, and no test sleeps. A "report each second" loop is
  `for { select { case <-x.Clock.After(time.Second): report(); case <-done: return } }`. `clock/minute` is not for
  progress: it turns once a minute.
- Work (`work.clock`, the one reader of `clock/minute`): read it with `port.Read("clock/minute")` or `Watch`. The
  value is `*msg.State` with `Values["minute"]` a string `YYYY-MM-DDTHH:MMZ`. While no clock runs, the value is the
  empty default, not provided: show "?" or no time, not a wrong time.
- The daemon (or the first reader) starts the writer: `p, _ := x.Hub.Port("clock"); w, _ := clock.Start(x.Clock,
  p); defer w.Stop()`. The value lives as long as the writer (HUB1.2 finding).
- Q11.d says "Inspection of the module list". CL1 proves the rule only for its own core. Many other packages still
  call `time.Now` directly (for example `internal/log`, `internal/state`). AT1.5 can scan for it.

## Open

1. **The default test cannot fail for a fault of CL1 (M2).** The default comes from the hub. Provisional decision:
   keep the contract row as it is written. Question for the person: should the generated row "writes the default"
   apply to a writer whose default is empty and whose inputs are only the outside clock?
2. **No instance runs (C7).** Provisional decision: as PR1, no element instance starts in `main`. Question: which
   package starts the long-lived instances (`clock`, `programs`) on the daemon?
3. **One wake per minute, not a poll each second (C4).** Two clock processes may write minutes that differ for up
   to the scheduling delay of the turn. SE has one `clock` instance per hub, so this does not happen today.
   Question: is one writer per hub the rule, as `wiring.yaml` says?
