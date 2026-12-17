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

## Red

Each test was run against a stub with the final signatures and empty bodies. The failure line of each:

- T-1: `PerStep gives 0 steps, want 3: []`
- T-2: `usage over the entries = {Input:0 Output:0 CacheWrite:0 CacheRead:0}, want {Input:4 Output:6 CacheWrite:10 CacheRead:300} (once per message)`
- T-3: `entries = 0, want 1`
- T-4: `skipped lines = [], want [2 3]`
- T-5: `PerStep gives 0 steps, want 2: []`
- T-6: `LogLines gives 0 lines, want 3`
- T-7: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`

## Design output

For the person:

- SE can now read a Claude Code transcript and give each SE step its time, its tool calls and its tokens.
- The four token counts stay apart (new input, output, cache write, cache read); a message on several lines counts once.
- Steps come only from SE's log marks; the transcript adds numbers, never steps.
- Lines that cannot be read are named with their line number; a Copilot transcript is refused with a reason.
- Risk: the format is Claude Code's undocumented JSONL. If it changes, the reader skips or under-counts, and the
  test fixture is hand-made, not recorded.

### What was built

- `se/internal/agent/transcript.go`: `Read`, `PerStep`, `LogLines`, and the types `Entry`, `Usage`, `Call`,
  `Skip`, `StepCost`. The JSON shape is ported from `learn/miner.go` (`readEntry`), with the cache counts and the
  message id added.
- `se/internal/agent/transcript_test.go`: T-1 to T-7, all green.
- `se/internal/agent/testdata/three-steps.jsonl`: ten hand-made lines, made-up content (T9).
- Checks in `se/`: `gofmt -l .` empty, `go vet ./...` clean, `go test ./...` passes, after the merge of the base.

### Interfaces

The base added this section to the brief after the bless. The package has no hub port, CLI, MCP tool or route.

| Way | Who calls | Through | In | Out |
|---|---|---|---|---|
| `agent.Read(harness, lines)` | another module (LN2.1 retro measure) | Go call | harness name, transcript lines from `harness.Real.Transcript(chat)` or `Transcripts(since, at)` | `[]Entry` (line, time, kind, message id, `Usage`, `[]Call`), `[]Skip` (line, why), `error` (a `*msg.Refusal` for another harness) |
| `agent.PerStep(entries, marks)` | another module | Go call | entries; log lines `[]*msg.Log` (fields `at`, `step`) from `log/read` | `[]StepCost` (step, start, end, duration, `Usage`, calls) |
| `agent.LogLines(session, costs)` | another module | Go call | session id, step costs | `[]*msg.Log` (`session`, `kind: operation`, `text: tokens of step <step>`, `step`, `tokens`), for the caller to send on `log/append` |

### How it differs from the design input

- `Read` also gives an `error`: T8 asks for a Q5 refusal of another harness, and the signature in T1 had no place for it.
- `LogLines` takes the session id: `#Log` requires `session`, and a `StepCost` does not hold one.
- A time that is present but not RFC 3339 is skipped and named, as a line with no time is.
- A mark whose `at` is not a time is left out of `PerStep` silently. Log lines from `log/read` always carry a valid time.
- A step id seen again after another step began does not start a new step (T6: "starts at its first line").
  Its entries count to the step that runs at that time.

### Findings for later packages

- LN2.1: the `#Log` line keeps only the sum of tokens. The four counts reach the retro only through `StepCost`.
  If the retro reads the log alone, it cannot tell cache reads from new input. A `tokens_cache` field would need a
  change of `contracts.cue` (not done; Open).
- LN2.1: the step `-` (entries before the first mark) is written as `step=-`. `log.Parse` reads it back as `-`.
- AB2.3: the refusal of another harness points to the usage stream as the remedy for Copilot.
- Real sessions write `summary`, `file-history-snapshot` and other kinds with no time; they are skipped silently.

### Open

- Should `#Log` carry the four token counts apart, so the log alone holds the split (a contract change)?
