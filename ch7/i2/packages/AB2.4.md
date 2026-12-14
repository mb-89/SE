---
id: AB2.4
title: Transcript reader
group: AB2
serves: [IF1.e]
in: [AB1.2, LOG1.1]
where: [se/internal/agent/transcript.go]
---
# AB2.4 Transcript reader

For the person:

- SE reads the agent's own transcript to get the time and tokens of each SE step, which SE cannot see itself.
- Steps come from SE's log; the transcript only adds the tokens. Cache reads are kept apart from new input, since they cost less.
- A message the transcript writes on several lines is counted once, so tokens are not inflated.
- Lines it cannot read are named, not hidden.
- Claude only. Copilot's file is undocumented and Copilot is backlogged. No real transcript goes into the repository.

## What the package does

It reads a harness transcript and gives, per entry, the time, the kind, the command of a tool call and the tokens.
With the step marks of the session's log, it gives each step's time and tokens. The hub does not see the harness's
tokens (row 3, R3.18); this reader is where they come from. The Log stays the record of steps (DEC-10d); the
reader only adds tokens to it. Learn's retro (LN2) is its main caller.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | Package `se/internal/agent`, file `transcript.go`: `Read(harness, lines) ([]Entry, []Skip)` and `PerStep(entries, marks) []StepCost`. A library; no hub port. | The card's `where`; the verification row has no contract test. The caller decides where the numbers go. | A responder `transcript/read`: no contract for it. |
| T2 | The lines come from the harness door that exists: `harness.Real.Transcript(chat)` and `Transcripts(since, at)` (old SE). The reader parses; the door only reads. | Reuse; the door already finds Claude's project folder. | A second door. |
| T3 | Claude's JSONL: an entry has `timestamp`, `type` (`user`, `assistant`, `system`, others), and for `assistant` the `message.usage` (`input_tokens`, `output_tokens`, `cache_creation_input_tokens`, `cache_read_input_tokens`) and `message.content` items of type `tool_use` (`name`, `input.command` for Bash and PowerShell, `input.file_path` for file tools). The four token counts are kept apart and summed for "tokens". | The documented and observed shape (R3.18); cache reads cost less, so the retro needs them apart. | One total only: the retro could not tell cache reads from new input. |
| T4 | Two entries with the same `message.id` count their usage once (the last one). | Claude Code writes one line per content block of a message, each with the message's usage; a sum over lines counts a message twice or more. | Sum every line: tokens inflated. |
| T5 | A line that is not JSON, or has no time, is skipped and named in `Skip` with its line number. Unknown `type` values are skipped silently. | Old SE's rule (UC9 f1): name what cannot be read. New entry kinds must not break the reader. | Fail the whole transcript. |
| T6 | A step mark is a log line with a `step` (LOG1.1, field `step=`): the step starts at its first line and ends at the first line of the next step, or at the last entry. `PerStep` gives per step: start, end, duration, the four token counts, and the tool calls. Entries before the first mark belong to step `-`. | DEC-10d: steps come from the hub log. The transcript has no steps of its own. | Steps from the transcript's prompts: SE's steps are not prompts. |
| T7 | `LogLines(costs)` turns each `StepCost` into one `msg.Log` line (`kind: operation`, `step`, `tokens`, text `tokens of step <step>`), for a caller to append. The reader appends nothing itself. | `#Log` has `tokens`; one place for the numbers. LOG1.1 is in the card's `in`. | Append from the reader: it would need a port with no contract row. |
| T8 | Claude only. A Copilot reader is not built: its session file is undocumented and changed at 1.0 (R3.18), and Copilot is backlogged (Story 13). `Read` refuses another harness with Q5. | Harness-neutral means no Claude feature in the design, not a reader for each harness now. | Guess Copilot's format. |
| T9 | The test transcript is made by hand in `testdata/`, in the shape of T3, with made-up content. No real session is copied in. | No private data in the repository. | A real transcript: it holds the person's prompts. |

## Ports and message types

No hub port. Uses the harness door (`Transcript`, `Transcripts`) and builds `msg.Log` values. No contract row for
AB2.4.

## Tests

`se/internal/agent/transcript_test.go`:

- T-1 `TestRecordedTranscriptGivesStepTimeAndTokens` (the card): the fixture with three step marks gives three
  steps with their durations and token counts.
- T-2 `TestUsageCountedOncePerMessage`: three lines of one message count its usage once.
- T-3 `TestToolCallsWithCommand`: Bash and PowerShell calls give their command; a file tool gives its path.
- T-4 `TestBadLinesNamed`: a line that is not JSON and one with no time are named with their line numbers.
- T-5 `TestEntriesBeforeFirstMark`: they count under step `-`.
- T-6 `TestLogLinesMeetTheKit`: each line of `LogLines` meets `#Log` (kit check).
- T-7 `TestOtherHarnessRefused`.
