---
id: LOG1
title: Log
status: preliminary
element: Log
serves: [Q14, IF3.c, F51.d, DEC-10d]
in: [HUB1]
review: SE agent
---
# LOG1 Log

## Bottom line

One log for every element: each operation, finding and override is a `log` message on the hub; the Log element
writes one plain-text file per session outside the repository, timestamped on the agent's transcript clock, and
answers "read a session's log". Today's `.se/op.log` and `.se/step.log` move into it.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Log files live in the user's state folder (`$XDG_STATE_HOME/se/<workspace>/sessions/<session>.log`, `%LOCALAPPDATA%\se\...` on Windows), never in the repository | Logs and private notes never go into the repository (the person); old logs are private per-session artifacts (5.5 black box) | `.se/op.log` in the working tree: one `git add -A` publishes it |
| D2 | One line per entry: ISO 8601 UTC time with milliseconds, session, source, operation, result, details; tabs between fields, escapes for tabs and line breaks (as today's op-log/1) | Plain text lines with timestamps (IF3.c); the format already works | JSON lines: harder to read by eye, no gain for one reader |
| D3 | The lean interface: `Write(entry)` (through the hub, D5 of HUB1) and `Read(session, since)`; nothing else | Every element logs through a lean interface; none sees how it stores (5.5) | Elements append to the file themselves |
| D4 | A line not written is never silent: the next line written is preceded by a gap line, and a warning finding names the time of the first loss (today's se-003) | Kept from iteration 1 (C06 error 1) | Drop lost lines silently |

## Open points

1. **Which clock is "the agent's transcript clock".** Problem: Q14 wants the same clock as the transcript; the
   harness writes UTC wall time. Risk: low. Confidence: high. Proposal: UTC wall time from the clock port; the
   retro aligns by time with a tolerance of one second.
2. **Retention.** Problem: logs grow. Risk: low. Confidence: medium. Proposal: keep the sessions since the last
   retro plus 30* days; the retro (LN2) is the only reader of old logs.

## What this package covers

Declared: the Log element and its two calls. Reused: the `log` message type (MSG1), the clock port, the files port
(only for paths outside the repository, which the files port must allow for this owner).

## Settled inputs

DEC-10d (hub log), Q14, IF3.c, F51.d (overrides logged with who, when, which guard, why), the person's rule that
logs stay out of the repository, today's `se/internal/learn/oplog.go`.

## Story

A guard refuses a push; the guard publishes a verdict and the hub hands the log element a log message. At the next
retro, LN2 reads every session since the last retro and finds the refusal with its time.

## Example

```
2026-12-14T09:12:03.120Z	s-7f3a	guard	push dev	refused	finding=links.missing
2026-12-14T09:13:40.002Z	s-7f3a	person	override	allowed	guard=push.dev why="hotfix for the demo"
```

## Goals and non-goals

- G1: a session's entries arrive in order with their timestamps, in a file outside the repository.
- G2: `Read(session, since)` returns that session's entries.
- G3: a crash loses at most the line being written; a lost line gives a gap line and a warning.
- Non-goals: field reports and scrubbing (LN1); mining (LN2).

## How

`se/internal/log/` (element, file writer, reader); move `learn/oplog.go` and `learn/steplog.go` behind it; the
files port gets one allowed area outside the repository for the Log owner.

## Test plan

- G1: entries written through the fake hub appear in order in a temp state folder; nothing appears under the
  repository.
- G2: read with and without `since`.
- G3: a write error on one line gives a gap line on the next write and a warning finding with the time.

## Builds on

- **quack5 src/modules/log, spec/design_output/log.md, src/tui (log viewer).** One JSON line per event in a session file under the ignored folder, the level ladder, the viewer.
- **se1 internal/learn/oplog.go.** The op-log tab format as a reader for old logs only.

## Sources

DEC-10d, Q14, IF3.c, F51.d, `se/internal/learn/oplog.go`, `se/internal/learn/steplog.go`, project memory (logs never
in the repository).
