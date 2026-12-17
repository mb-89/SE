---
id: LOG1.2
title: Read a session's log
group: LOG1
serves: [F22.a]
in: [LOG1.1, MSG1.2]
where: [se/internal/log/read.go]
---
# LOG1.2 Read a session's log

## What the package does

It builds the Log element's answer to `log/read`. The ask names a session and a filter. The answer is the
session's lines as `log` messages, in file order. Each message keeps the time and the source of its line. A cut
line (the remnant of a crash) is skipped and counted. A gap line of LOG1.1 is given back as a finding of the Log.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | The session to read is `args.session`; with none, the ask's own `session`. With neither, the ask is refused with Q5. | The contract example has only the ask's session (`s-41`) and a filter. | Read every session: the card is "a session's log"; many sessions is LN2's loop. |
| R2 | Each line becomes one `log` message: `at` is the line's time, `source` the line's source. Fields `-` are empty. Escapes are undone. | LN2.1 needs the time of each line (F22.a). | A new type with a time field: a change to `contracts.cue`. |
| R3 | The hub keeps `at` and `source` of a `log` message in an answer when they are set (one rule in `hub/route.go`, as `settings` keeps `source`). It still stamps every ask. | Without it, the hub stamps the read time over each line's time, and R2 is lost. An ask keeps the hub's stamp, so no caller can forge a source on `log/append`. | Put the time in `text`: every reader would parse it. |
| R4 | A line with fewer than five fields, or with a first field that is no time, is cut. It is skipped and counted (LOG1.1 finding). Lines that start with `#` are comments (the format line). | A crash cuts at most one line (LOG1.1 A6). | Refuse the whole file: one crash would hide a session. |
| R5 | A gap line (`source log`, `kind gap`) is given back as `kind: finding`, `source: log`, text `gap: <its text>`. When lines were cut, one last message says so: `kind: finding`, `source: log`, text `<n> cut log lines skipped`. | `#Log` has no kind `gap`, and a lost or cut line is never silent (LOG1 D4). | A kind `gap` in `#Log`: a change to `contracts.cue`; drop them: silent. |
| R6 | The filter: terms `name: value` and bare words, joined by `and`. Names: `time`, `source`, `kind`, `text`, `step`, `tokens`, and `since` (time at or after the value). `*` is a wildcard; a bare word is a part of the text. `or`, `not`, brackets and `/regex/` are refused with Q5. | The filter language is IT3.1, not built. This is the smallest part the example needs; IT3.1 replaces it. | Write the whole language here: IT3's card. |
| R7 | A missing log file is refused with Q5 ("no log of session"). | An empty answer cannot tell "no lines match" from "no log". | An empty answer. |
| R8 | The door `Store` gets `Read(session)`, which gives the whole file. A missing file is `fs.ErrNotExist`. | The element parses; the door only reads bytes. | The door parses: a second parser in the door. |
| R9 | `fakehub.AskRaw(name, bytes)` sends bytes as they are, through `hub.Bus.Raw`. | The contract test "refuses a newer major version" goes through the hub (LOG1.1 finding). | `ReadRaw` on the element only. |

## Ports and message types

- Answers `log/read` (`request` → `log`) on `sio.HubPort`, as the instance `log`.
- Uses its own door `log.Store` (now with `Read`).
- Types: `msg.Request`, `msg.Log`, `msg.Refusal`.

## Tests

Element (`se/internal/log/read_test.go`, fake store, fake hub as instance `log`):

- R-1 `TestContractReadAnswersTheOverrides` (contract test 1): the example ask gets the session's overrides only;
  each meets the kit; no call is made.
- R-2 `TestContractReadRefusesNewer` (contract test 2): the ask with v: 2 is refused with Q5, through `AskRaw`.
- R-3 `TestReadGivesTheLines` (the card): lines appended through `log/append` come back in order, with their time,
  source, kind, text, step and tokens.
- R-4 `TestCutLinesSkippedAndCounted`: a torn line and a line with no time are skipped; one finding counts them.
- R-5 `TestGapLineIsAFinding`.
- R-6 `TestEscapesAndDashes`: escapes are undone; `-` is empty.
- R-7 `TestFilter`: each form; a bad filter is refused and names IT3.
- R-8 `TestWhichSession`: `args.session` wins; else the ask's session; neither, a bad name or no log is refused.

Door and hub:

- D6 `read gives the file` (door suite, fake and real): the bytes appended; a missing file is `fs.ErrNotExist`.
- `TestAnswerKeepsLogTimes` (hub): a `log` answer keeps `at` and `source`; an ask is stamped anew.
- `TestAskRaw` (fakehub): bytes reach the responder as they are.

## Red

The tests ran first against stubs that returned "not built". `Serve` already answered `log/read` with the stub, so
the element tests failed at the element, not at the hub. The door suite also ran with `SE_REAL=1`.

- R-1, R-3, R-7, R-8: `refused: log failed to answer log/read: not built.`
- R-2: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error not built` (from `AskRaw`
  and from `Read`).
- R-4: `Parse: 0 entries, 0 cut; want 5 and 2`. R-5, R-6: `Parse: {Entries:[] Cut:0}`.
- D6 (fake and real): `Read of a missing file: not built; want fs.ErrNotExist`.
- Hub, log answer: `a log line in an answer: &{Type:log V:1 At:2026-12-13T22:00:00.001Z Source:log}; want its own
  time and source`. Hub, `Raw`: `Raw of a newer ask:  not built`.
- Fakehub `TestAskRaw`: `got the plain error not built`.

After the first build, R-6 failed once for a fault in LOG1.1: `want text "a\tb\nc\rd\\t"`. The escape of op-log/1
did not escape a backslash, so a text with `\t` in it read back as a tab. `Line` now escapes the backslash too.
Then `TestNoGlobalState` (cmd/se) refused a field table at package level; it is now a function.

A mutation check after green: with the hub rule of R3 off, R-1 fails on the times (`want the times of the lines`).

## Design output

**Built.**

- `se/internal/log/read.go`: `ReadName`, `Read(ask)` (answers `log/read`), `Lines(session)`, `Parse(file)`, the
  filter subset (R6). `Serve` in `append.go` now answers `log/append` and `log/read`.
- `se/internal/log/append.go`: `Store` has `Read(session)`; `flat` escapes a backslash.
- `se/internal/io/logfile/logfile.go`: `Real.Read` and `Fake.Read`; both refuse a name with a path separator.
- `se/internal/hub/route.go`: a `log` message in an answer keeps `at` and `source` when both are set (R3);
  `Bus.Raw(name, bytes)`.
- `se/internal/hub/fakehub/fakehub.go`: `AskRaw(name, bytes)`.
- Fixtures: `request/the-overrides-since-the-last-retro.yaml`, `log/the-overrides-since-the-last-retro.yaml`.
- Tests: `se/internal/log/read_test.go` (R-1 to R-8), D6 in the door suite, two hub cases, `TestAskRaw`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `SE_REAL=1 go test -race` passes for
`internal/io/logfile` and `internal/hub`. `GOOS=windows go build ./...` passes.

**Differences from the design input of LOG1.** D3 proposed `Read(session, since)`. Here `since` is a filter term,
and the request takes the filter of the contract. The Go call is `Lines(session)`.

**Findings for later packages.**

- **LOG1.1's escape was lossy.** Fixed here (a backslash is now `\\`). No log file existed yet, so the format name
  `se-log/1` stays.
- **The hub's stamp.** It wrote its own time over every message. A log answer now keeps its line times. Any other
  answer that reports past events has the same problem (for example the benchmark history).
- **LN2.1 and BM1.1.** They read many sessions. `log/read` reads one per ask. They need the list of sessions; no
  request gives it yet (see Open 2).
- **IT3.1.** When the filter language is built, `parseFilter` in `read.go` must call it. The names `since` and
  `time` are Log names; IT3 must allow names per list.
- **Message size.** A long session can pass the hub's limit of one message. The hub then refuses; the caller must
  narrow the filter. LN2.1 may need paging.
- **Every responder package.** `fakehub.AskRaw` now exists for the "refuses a newer major version" test.

## Open

1. **The hub keeps the time of a log answer (R3).** It is a rule in the hub for one type. Question for the person:
   is that right, or should `#Log` get its own `time` field (a change to `contracts.cue`)?
2. **No list of sessions.** "The overrides since the last retro" spans sessions; `log/read` reads one. Provisional:
   one session per ask, the caller loops. Question: should `log/read` with no session read every session of the
   workspace, or should a request list the sessions?
3. **The filter subset (R6).** Values match in any case; a bare word is a part of the text. Question: are these the
   rules of quackitect's log viewer? IT3.1 decides.
4. **Gap and cut lines as findings (R5).** They come back as `kind: finding`, `source: log`. Question: is a kind
   `gap` in `#Log` better?
