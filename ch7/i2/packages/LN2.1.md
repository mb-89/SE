---
id: LN2.1
title: Measure from the logs
group: LN2
kind: port
serves: [F22.a, DEC-10e]
in: [LOG1.2, AB2.4, MSG1.2]
do: "Extract each step's time, commands and tokens from the logs."
out: step measures
where: [se/internal/learn/retro/measure.go]
test: "a recorded session gives its measures"
trivial: true
estimate_min: 60
---
# LN2.1 Measure from the logs

Outcome: the retro, or an agent, gets for each session and step how long it took, which SE commands ran and how
many tokens it used, from SE's own log alone, with no model reading transcripts.

## For the person

1. SE measures each step from its log: the time from the step's first log line to the next step's, the SE commands
   of the step, and the tokens that AB2.4 wrote into the log at the session's end.
2. The old step log `.se/step.log` and its writer are ported to this and deleted (DEC-U52). The retro's "most time"
   line reads the new measures.
3. Main choice: the log is the only source. The transcript is read once, by AB2.4, which writes its tokens into
   the log; this package never opens a transcript. Rejected: read the transcript again here (two readers of one
   undocumented format).
4. It reads the log through `log/read`, so LOG1.4's move of the log to JetStream does not change it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | `Measure(lines []*msg.Log) []StepMeasure`: a pure function over one session's log lines in order. `StepMeasure{Session, Step, Start, End, Duration, Commands []string, Tokens int, Runs int}`. | One rule, tested with a recorded log. | Measure inside the reader: no test without a hub. |
| M2 | A step runs from its first line with that `step` to the first line of another step, or the session's last line. A step seen again later adds a second run (`Runs`), its time added. | DEC-10e ranks by cost per run times runs. AB2.4 counted a returning step to the running one; the log tells the step on each line. | One span from first to last line: counts the time of the steps between. |
| M3 | Commands: the `text` of `kind: operation` lines of the step that start with `se ` or `/se:`, in order. | "commands" of the card; the log holds SE's own operations. | Tool calls from the transcript (For the person 3). |
| M4 | Tokens: the sum of `tokens` of the step's lines (AB2.4's `LogLines`). No such line: tokens unknown (`-1`), never 0. | A missing count is not a zero. | 0: the retro would rank the step as free. |
| M5 | `Session(port, session)` asks `log/read {session}` and calls `Measure`; `Sessions(port, since)` reads `session/events` and measures each ended session. | The verification row: `log/read` and `session/events` as reader. | Read the log files: LOG1.4 deletes them. |
| M6 | `learn/steplog.go`, `StepLog`, `stepLines`, `mostTime` and its call in `app.go` are deleted; `retro.go` calls `Sessions`. | DEC-U52. | Keep both: two measures that differ. |

## Interfaces

- **Retro or agent → measure (Go call).** Who: the retro (LN2), the benchmark advice later. Through:
  `retro.Session(port, session) ([]StepMeasure, error)`, `retro.Sessions(port, since) ([]StepMeasure, error)`.
- **Measure → Log.** Hub request `log/read`, `{args: {session}}`; answer `[]#Log{session, kind, text, step?,
  tokens?, at}`.
- **Measure → hub.** Reads the value `session/events` (`{<session>: {event, role, package?, harness}}`).
- **Removed.** The file `.se/step.log`.

## Tests

In memory; a recorded session log as a fixture (made-up content, from the shape of AB2.4's fixture).

- M-T1 `a recorded session gives its measures` (card): the fixture with three steps gives three measures with the
  expected durations, commands and tokens.
- M-T2 `a step that comes back counts two runs`.
- M-T3 `no token line: tokens unknown`.
- M-T4 `sessions since a time`: two ended sessions in `session/events`, one before the time; one is measured.
- M-T5 `no step.log is written`.
- Contract cases claimed: `log/read` 2, `session/events` 3 (reader).

## Red

Run on a stub with the same API that did nothing, and on the base for M-T5. Each line is the first failure of the
test.

- `TestRecordedSessionGivesMeasures`: `measure_test.go:52: the measures: []; want three steps`
- `TestStepComingBackCountsTwoRuns`: `measure_test.go:94: step 3.1: {...Runs:0}; want 2 runs, 13m, two commands`
- `TestNoTokenLineTokensUnknown`: `measure_test.go:105: tokens of 3.3: 0; want -1 (unknown)`
- `TestSessionsSinceATime`: `measure_test.go:148: the measures: []; want the three steps of s-41`
- `TestMostTime`: `measure_test.go:156: no measures: ""`
- `TestNoStepLogWritten` (M-T5): `app_test.go:642: the agent's end wrote .se/step.log`

## Design output

Bottom line: built as designed. The outcome is reached in the measure: from SE's log alone, each step of a session
gets its time, runs, SE commands and tokens. Today nothing writes the token lines yet, so tokens read as unknown.

### For the person

- What SE does: the retro's line "most time" now comes from SE's log through `log/read`, not from `.se/step.log`.
  Each step gets its time, its runs, its SE commands and its tokens.
- The old step log and its writer are gone (M6, DEC-U52). The agent's end writes nothing now.
- Risk taken: three old system cases tested the old file (F21.vb, S7.r1, S7.r1b). I removed them with the file.
  The new measure has its own tests.
- Gap: no package yet calls AB2.4 at a session's end to write the token lines into the log. Until one does, tokens
  are unknown (-1), and the time of a step needs log lines with a step.
- A step's commands are SE's own commands (`se ...`, `/se:...`), as blessed (M3). Shell commands of the agent are
  no longer listed.

### What was built, where

- `se/internal/learn/retro/measure.go`: `Measure`, `Session`, `Sessions`, `MostTime`, `StepMeasure`.
- `se/internal/learn/retro/measure_test.go` and `testdata/session-s-41.yaml` (a made-up recorded log): M-T1 to M-T4
  and `MostTime`.
- `se/internal/learn/retro.go`: the retro's head line calls `retro.MostTime` on the measures of the sessions since
  the last retro, through the hub port of `learn`. No hub gives "most time: no step measured".
- Removed: `se/internal/learn/steplog.go` and its test, the agent-end call in `se/internal/app/app.go`, the format
  entry of `.se/step.log` in `se/internal/checks/formats.json`, its two entries in `se/internal/io/files/files.go`,
  and the three cases F21.vb, S7.r1 and S7.r1b of `se/tests/cases/`.
- `se/internal/app/app_test.go`: M-T5. `se/internal/learn/miner_test.go`: the head line says "no step measured".

### How it differs from the design input

- M5: `Sessions` keeps a session when its log runs at the time or later. It does not use the stamp of the session
  event: the hub stamps a whole set value anew at each write, so a member's stamp is no end time.
- M2: a line with tokens is a cost line. It adds tokens and no time, because AB2.4 writes all token lines at the
  session's end. A line with no step adds no time either.
- The recorded log lines carry `source`, so the hub keeps their times when it passes them back (LOG1.2 R3).
- The contract cases `log/read` and `session/events` are covered by the scripted call in M-T4, not by claimed
  contract tests.

### Findings for later packages

- AB2.4 or the session-end handler: call `agent.PerStep` and `agent.LogLines` at a session's end and append the
  lines on `log/append`. Without this, every step's tokens stay unknown.
- LN2.2 (retro on the hub): use `retro.Sessions` and `MostTime`. DEC-10e ranks by cost per run times runs: the
  fields are there.
- S7.r1 and F21.v lost their old system cases. The i2 story tables should cover them on the new path.
- `ch7/lint.py` gives one error that the base had before: F29.vb, exit 2 with no remedy.

### Time

- **Work:** 40 minutes: tests, code, the removal, this write-up.
- **Overhead:** 20 minutes: reading the old step log, the retro, the app hook and the test cases; the checks.
- **Lost:** 8 minutes: a filter on the stamp of the session event that the hub overwrites; a JSON rewrite of the
  case tables that changed their format and was reverted.
