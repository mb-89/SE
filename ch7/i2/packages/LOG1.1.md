---
id: LOG1.1
title: Append to the log
group: LOG1
serves: [Q14, IF3.c, DEC-10d]
in: [HUB1.2, MSG1.2]
where: [se/internal/log/append.go]
---
# LOG1.1 Append to the log

## What the package does

It builds the Log element's answer to `log/append`. Each `log` message becomes one plain-text line in one file per
session. The file lies in the user's state folder, outside the repository. Each line carries the time of the clock
port in UTC, with milliseconds. A crash loses at most the line that it cuts. A line that is not written is never
silent: the next line of that session comes after a gap line, and its answer names the gap.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | The file write is a door: the port `log.Store` (`Append(session, line)`), a fake in memory and the real module in `se/internal/io/logfile`. One door suite runs on both, the real one with `SE_REAL=1`. | The card and the brief. Only `internal/io` and `internal/hub` touch the operating system today. | The files port with an area outside the repository (LOG1 "How"): the files port is built round the repository (`Rel` refuses any other path); one more area changes its rules for every owner. |
| A2 | The folder: `$XDG_STATE_HOME/se/<workspace>/sessions/`, else `$HOME/.local/state/se/...`; on Windows `%LOCALAPPDATA%\se\<workspace>\sessions\`. The file: `<session>.log`. `logfile.StateDir` computes it through the OS door. The workspace is the hub's (HUB1.2 R12). | LOG1 D1. The workspace keeps two projects apart. | `.se/op.log` in the working tree: one `git add -A` publishes it. |
| A3 | `logfile.Open` refuses a folder in the repository or below it. | "Nothing inside the repository" (the card). A wrong variable must not put the log in the tree. | Trust the caller. |
| A4 | One line: time, session, source, kind, text, then `step=` and `tokens=` when set. Tabs between fields; a tab or line break in a field is written as its escape, as op-log/1 does. A new file starts with `# format: se-log/1`. | LOG1 D2, mapped onto the fields of `#Log`. The escape and the format line are ported from `learn/oplog.go`. | JSON lines (LOG1 D2). |
| A5 | The time of a line is the clock port's time when the line is written, under the element's lock: `2006-01-02T15:04:05.000Z`. The source is the hub's stamp (the caller instance). | Q14 and LOG1 open point 1: the transcript clock is UTC wall time. The file order is the time order. | The ask's `at`: two callers at the same time can arrive out of order, and the file would not be in time order. |
| A6 | One append is one write call with `O_APPEND`, no `fsync`. Before it, a file whose last byte is not a line break gets a line break first. A new file is made whole with its format line and linked into place, so no line comes before the format line. | "A crash loses at most one line": a cut write leaves one part line, and the next line starts on a new line. A process crash loses no line that `write` took. | `fsync` per line: some ms per log line for a power cut only. A lock file: one more file to clean up. |
| A7 | A store error refuses the ask with Q5 and keeps the time of the first loss per session. The next line written for that session comes after a gap line (`source log`, `kind gap`) and its answer text is a warning that names the time and the count. | LOG1 D4 and the op-log's se-003. Log writes no findings value (contracts.json has none for log), so the answer carries the warning. | A findings value of Log: not in the contracts; a chapter 6 change. |
| A8 | A session name is letters, digits, `.`, `_` and `-`, not `.` or `..`. Any other is refused with Q5. | The name becomes a file name. | Escape the name: two sessions could share a file. |
| A9 | `Log.Serve(port)` answers `log/append` on the hub. The answer is an empty `answer` (the contract example). | The port of HUB1.2. | A direct Go call from each element: every element would import log. |
| A10 | The old `learn/oplog.go` and `learn/steplog.go` stay. Their callers are iteration 1 code. | The card is the append only. Moving them is a change to learn, which no card of this night names. | Move them now: a change to every old caller with no test of the new path. |

## Ports and message types

- Answers `log/append` (`log` → `answer`) on `sio.HubPort`.
- Uses `sio.Clock`, `sio.OS` (only for the folder), and its own door `log.Store`.
- Types: `msg.Log`, `msg.Answer`, `msg.Refusal`.

## Tests

Element (`se/internal/log/append_test.go`, fake store, fake hub as instance `log`):

- L1 `TestContractAnswersAnOperation` (contract test 1): the ask of the example from a caller gets an answer that the
  kit accepts; the line is in the session's file.
- L2 `TestContractRefusesNewer` (contract test 2): the newer ask is refused with Q5, by the hub and by the element.
- L3 `TestLinesInOrderWithClockTimes` (the card): three callers, the clock moving; the lines are in call order, each
  with the clock time in UTC with milliseconds, and source, kind, text, step and tokens.
- L4 `TestOneFilePerSession`: two sessions give two files; each file starts with the format line.
- L5 `TestEscapes`: a tab and a line break in the text stay in one line.
- L6 `TestLostLineGivesGapAndWarning`: a store error refuses with Q5; the next line comes after a gap line with the
  time of the first loss, and the answer warns.
- L7 `TestBadSessionRefused`: `../x`, `a/b` and `` are refused with Q5; nothing is written.

Door (`se/internal/io/logfile/`, fake always, real with `SE_REAL=1`):

- D1 `append adds lines in order` with the format line first.
- D2 `a cut line loses only itself` (the card): a file that ends in a part line gets the next line on a new line.
- D3 `nothing inside the repository` (the card): `Open` of a folder in the repository is refused; the real module
  writes no file under the repository.
- D4 `many appends at the same time` lose no line and mix no lines.
- D5 `TestStateDir`: Linux with and without `XDG_STATE_HOME`, and Windows, through the fake OS door.

## Red

The tests ran first against stubs that returned "not built". The door suite ran with `SE_REAL=1`.

Door (`go test ./internal/io/logfile/`):

- D1, D2, D4 on the fake: `suite_test.go:31: not built`, `suite_test.go:44: not built`, and for D4
  `1 lines, first ""; want 401 and the format line`. On the real module: `suite_test.go:96: not built` (from `Open`).
- D3 `TestOpenRefusesTheRepository`: `Open(/w/repo/.se/log) in the repository /w/repo: not built; want a refusal
  that names the repository` (one line per folder). `TestRealWritesNothingInTheRepository`: `not built`.
- `TestFakeFails`: `Append on a failing fake: not built`.
- D5 `TestStateDir`: `linux map[HOME:/home/p]: "" not built; want "/home/p/.local/state/se/ws-1/sessions"` (one line
  per system). Its second half (no home, a bad workspace) passed in red: the stub refuses everything.

Element, stage 1 (all stubs): `Serve: not built` for L1, L3 to L6; `kit: want a refusal with cause, expectation and
remedy (Q5), got the plain error not built` for L2, L7 and the wrong type. Stage 1 hid the reasons of L1 and L3 to
L6, so stage 2 built `Serve` only:

- L1: `Ask: [] refused: log failed to answer log/append: not built.`
- L3: `settings: refused: log failed to answer log/append: not built.`
- L4, L5, L6: the same refusal at their first ask.
- L2, L7: unchanged, the plain error.

After the first build, two cases failed once more, for a fault of the test. The real door made `repo/log` through a
link before it refused it (D3): `a file in the repository: .../repo/log`. `Open` now resolves links before it makes
a folder. L3 and L6 used the fake hub's clock, which moves one millisecond per call: `"...09:00:00.001Z..." want
"...09:00:00.000Z..."`. The element now has its own fake clock in the tests.

A mutation check after green, one at a time: with no gap line, L6 fails; with no repair of a cut line in the real
door, D2 fails on the real module; with no session check, L7 fails.

## Design output

**Built.**

- `se/internal/log/append.go`: the element. `New(store, clock)`, `Serve(port)` answers `log/append`, `Append(ask)`,
  `AppendRaw(json)` (the bytes entry point for the newer test), `Line`, `Head` (`# format: se-log/1`), `TimeFormat`,
  and the port `Store`.
- `se/internal/io/logfile/logfile.go`: the door. `StateDir(os, workspace)`, `Open(dir, repo, head)` and `Real`,
  `NewFake(head)` and `Fake` (with `File`, `Tear` and `Fail` for tests).
- `se/internal/msg/kit/fixtures/answer/a-log-line-appended.yaml`: the answer of the example "an operation".
- Tests: `se/internal/log/append_test.go` (L1 to L7, the wrong type), `se/internal/io/logfile/suite_test.go` (D1 to
  D5, `TestFakeFails`).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `SE_REAL=1 go test -race
./internal/io/logfile/` passes. `GOOS=windows go build ./...` passes.

**Differences from the design input of LOG1.**

- D1: no area outside the repository in the files port. The Log has its own door (A1).
- D2: the fields follow `#Log`: time, session, source, kind, text, `step=`, `tokens=`. "Operation" and "result" of
  op-log/1 are now `kind` and `text`.
- D3: only `Write` is built here (as `log/append`). `Read` is LOG1.2.
- D4: the warning is the text of the next answer, not a finding (A7).
- The old op-log and step-log stay in `learn` (A10).
- Nothing starts the element yet. `Serve` needs a port and a long-lived process (Open 1).

**Findings for later packages.**

- **HUB1 D5 (every message given to Log).** Not built. Proposal: the bus gets an option `Tap func(name string, ms
  []msg.Message)`, called after each `Write` and each answered `Call`, never for `log/append` itself (no loop).
  `main` sets the tap to call `log.Append` with `kind: operation`, `text: "<name> <type>"` and the stamp's source,
  through the port as `log/append`. The hard part is the session: the hub stamp has `at` and `source`, but no
  session. Either each process gives its session to the tap (from the harness), or `#Stamp` gets a `session` field
  (a contract change, chapter 6). I propose the first.
- **LOG1.2 (read).** A line with fewer than five fields, or a first field that is no time, is the remnant of a cut
  write. Skip it and count it. A line with `source log` and `kind gap` is a gap line. Fields `-` mean empty.
- **Every responder package.** The fake hub has no raw ask, so the contract test "refuses a newer major version"
  cannot go through the fake hub. Here the element has `AppendRaw`. A `fakehub.AskRaw(name, bytes)` would serve
  every responder.
- **The fake hub's clock** moves one millisecond per call. A test that checks exact times needs its own clock.
- **Retention** (LOG1 open point 2) is not built: files grow until LN2 or a later package removes them.

## Open

1. **Who runs the Log element.** A request needs a live responder. A short `se` call opens a port lazily and ends;
   if no process serves `log/append`, every caller gets "no responder" and the line is lost. Provisional decision:
   the element is built and tested on the fake hub, and no process starts it yet. Question for the person: does the
   hub daemon (or the long-lived agent process) start the Log element, and which package wires it?
2. **No `fsync` per line (A6).** A process crash loses no line that `write` took. A power cut can lose more than one
   line from the disk cache. Question: is "a crash" a process crash, or also a power cut? An `fsync` per line costs
   some milliseconds.
3. **The warning of a lost line is in the answer text (A7).** No findings value for Log exists in `contracts.cue`.
   Question: should Log write a findings value (`findings/log`), so that the warning shows in `se status`?
4. **The time of a line is the Log's clock at the write (A5), not the ask's `at`.** They differ by the hub's
   transit time, under a millisecond on one machine. Question: is that the "transcript clock" Q14 means?
