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
