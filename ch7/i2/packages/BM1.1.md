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

- A benchmark tool replays a recorded session through today's SE, with no model and no cost, and says whether SE now decides each tool call the same way as it did then.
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
| B5 | Replay runs each event through `hookclient.Run` on an in-memory bus (HUB1.2's static bus). The bus has the responders that SE has today: the Log on a fake store (LOG1.1, LOG1.2) and every other responder that the element list of the hub starts. With no `guard/check` responder, every call passes with AB1.2's critical finding; the report says so in its first line. | The replay must measure the SE that ships, not a test set-up. Until PS3.1 merges, the responder is missing and the report must not hide that. | A fake guard in the replay: it would measure nothing real. |
| B6 | The settings of the replay are the session's recorded settings: the `override` lines of the log switch the same guards off at the same place. | A guard the person switched off in the session must not show as a new refusal. | Replay with defaults only: every override would show as a difference. |
| B7 | "Same verdicts" compares, per tool call in order: allowed or refused, and the guard name. Cause and remedy texts are not compared. | Texts change with every wording fix; the decision is what matters for Q1. | Compare the whole verdict: every text fix is a difference. |
| B8 | Time: the replay takes each hook call's time from the clock port. In a test the clock is a fake; the program uses the real clock (the benchmark may measure time, brief). The report gives the count, the median, the 95th percentile and the maximum per event kind, against the budget of 50 ms per hook call (AB1.2's card, Q2). Over budget is a line in the report, not a failure of the replay. | Q2 is a timing budget; only the benchmark measures time. | Fail the replay over budget: a slow machine would fail the benchmark, not SE. |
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
- P2 `TestChangedVerdictIsADifference`: a log that records a refusal where today's SE allows gives one difference
  with the tool call's place, the old and the new verdict; exit 1.
- P3 `TestOverrideReplayed`: an `override` line in the log switches the guard off for the rest of the replay.
- P4 `TestNoGuardResponderIsReported`: with no `guard/check` responder, the report's first line says so.
- P5 `TestTimesAgainstBudget`: with a fake clock that gives 60 ms for one call, the report shows one call over
  the 50 ms budget, and the median and maximum.
- P6 `TestReportFormat`: the report parses as `replay/1` and names the version and the session.
- P7 `TestBadRecording`: a missing `events.jsonl`, an unreadable event line, or a missing log is refused with
  cause, expectation and remedy; exit 2.

Hook client: AB1.2's T1 to T8 and C1 to C3 pass unchanged after the move (B2).
