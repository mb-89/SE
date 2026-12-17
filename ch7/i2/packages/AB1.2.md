---
id: AB1.2
title: Hook client
group: AB1
serves: [IF1.b, DEC-3b]
in: [HUB1.2, MSG1.2]
where: [se/cmd/se-hook/]
---
# AB1.2 Hook client

## What the package does

It is the thin client of AB1 D2. The harness starts it once per hook event. It reads the Claude Code event on
standard input and turns it into a hub message as the instance `agent`. A session event (start, resume, compaction,
end) becomes a `session` message on `session/events`. A PreToolUse event becomes an `action` that the client asks
`guard/check` with. The `verdict` becomes the hook's answer: exit 2 with cause and remedy for a refusal, exit 0
otherwise. With no hub, no responder, or no answer in time, the call passes and the client prints a critical
finding with the remedy.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | A program of its own, `se-hook`, in `se/cmd/se-hook/`. The logic is in `run` of package `main`; `main` builds the real hub and calls it. | The card's place. A small program starts faster than `se`, which loads the registry and the old commands. | AB1 D2's `se hook <event>`: that path is today's `pre.sh` route and runs the old guards. The card asks for a new client beside it. |
| A2 | The event is read with `harness.Real.Event`; the answer is written with `harness.Real.Answer`. SessionStart's `source` is read from the raw event. | Reuse of today's adapter (AB1 "Reused"). | A second parser. |
| A3 | Event map: SessionStart `startup` or `clear` gives `start`; `resume` or `compact` gives `resume`; PreCompact gives `compaction`; SessionEnd gives `end`. PreToolUse gives a `guard/check` call. Every other event passes with no message. | The four events of `#Session`. A SessionStart after a compaction continues the session; PreCompact already gave `compaction`. The other events have no message type in the contract yet (AB1.4, AB2.4, AB4). | One message per event: the contract has no type for a prompt or a tool result. |
| A4 | The action: `Bash` gives tool `bash` and `PowerShell` gives `pwsh`, args = [the command line] (SH1.1's finding). Another tool keeps its name; args are empty; paths hold `file_path`, `path` or `notebook_path`. Actor `agent`, via `hook`. | The shell rules read the line as one entry. A file tool's risk is its path. | The whole tool input as args: the guards would parse JSON. |
| A5 | Role and package come from the environment: `SE_ROLE=worker` gives `worker`, else `main`; `SE_PACKAGE` gives the package. Harness: `claude`. | The harness event has no role. The process that starts a worker (AB2.1, `session/start`) can set the variables, as it sets the workspace token (HUB1.2). | Ask the hub for the role: one more round trip in the budget. |
| A6 | Fail open (D2). Cases: no hub, a port error, no responder, a refused call or a time-out. Each gives exit 0 and a critical finding on standard output. A tool event gets it as JSON `additionalContext`, a session event as plain text. An unreadable event passes silently. | DEC-3b, C25: a stalled SE must never stall the agent. `pre.sh` prints its critical finding on standard output too. | Refuse when SE cannot answer: one broken hub stops all work. |
| A7 | A call waits 2 s for its answer (D2's 2 s; `Options.Wait`). | D2. | The bus default of 5 s. |
| A8 | The client starts no hub of its own. It opens the hub as `se` does (`OpenSE`), but the daemon is the `se` program beside `se-hook`. When there is no `se` beside it, the start fails and A6 applies. | `ForSE` names the running program as the daemon. `se-hook hub` would be a second daemon program. | Handle `se-hook hub`: two programs that can serve the hub, in two versions. |
| A9 | With the hub off (`SE_HUB_OFF=1`, HUB1.3), the client runs on a static router of its own. No responder lives there, so every PreToolUse passes with the critical finding. | HUB1.3 Open 3: with the hub off, nothing crosses a process. Built anyway, as the task says. | Refuse to run with the hub off: the benchmark's hub-off run would then have no hooks at all. |

## Ports and message types

Instance `agent` of `wiring.yaml`: writer of `session/events` (type `session`), caller of `guard/check` (asks
`action`, answers `verdict`). Through `sio.Hub` and `sio.HubPort` of HUB1.2.

## Tests

In `se/cmd/se-hook/hook_test.go`, in memory, on the fake hub of HUB1.2 unless named:

- T1 `TestARecordedSessionPassesThrough` (card): the event order of SP12's first container run, as Claude Code
  payloads in `testdata/session.jsonl`, plus PreCompact and SessionEnd. Each event passes (exit 0); the three
  PreToolUse calls reach `guard/check` in order with their actions; `session/events` reads start, compaction, end.
- T2 `TestARefusalIsTheAnswer`: a refusing verdict gives exit 2 with cause and remedy on standard error.
- T3 `TestNoResponderPasses` (static router, HUB1.3): exit 0 and a critical finding with the remedy as
  `additionalContext`.
- T4 `TestNoHubPasses`: a hub whose port fails: PreToolUse and SessionStart pass with the critical finding.
- T5 `TestASlowResponderPasses` (static router): a responder that hangs; the client passes after the wait.
- T6 `TestTheSessionMessage`: the event map of A3 and the role of A5; each message passes its type check.
- T7 `TestTheAction`: the action of A4 for Bash, PowerShell, Edit and an MCP tool.
- T8 `TestUnderTheBudget` (card, timed): a PreToolUse round trip through the client and the bus takes at most
  25 ms, half of the budget (the normal tier). The time is the mean of 200 calls.

Contract tests (`verification.md`, AB1.2: `session/events` 3), in `contract_test.go`, as the instance `agent`:

- C1 writes example "a compaction": a PreCompact of session `s-41` gives a value that `kit.Sends` accepts against
  `session/a-compaction.yaml`.
- C2 writes the default: with only events that are no session event, the value stays the default (no message, not
  provided).
- C3 writes within the invariant: every message that the replay of T1 writes passes `Check` and `kit.Sends`.

Real suite (`SE_REAL=1`), in `real_test.go`:

- R1 `TestRealHookTime`: the built `se-hook` program answers a PreToolUse in under 50 ms per call, its start
  included. The hub is real; the `guard/check` responder runs in the test process.

## Red

The client was a stub: `run` gave exit 0 and no output, `session` and `action` gave nothing.

- T1 `TestARecordedSessionPassesThrough`: `SessionStart: session/events {Name:session/events Messages:[]
  Provided:false …}; want one message`.
- T2 `TestARefusalIsTheAnswer`: `a refusal: exit 0, stdout "", stderr ""; want exit 2 with cause and remedy`, and
  `fakehub: the scripted call 1, guard/check, did not happen`.
- T3 `TestNoResponderPasses`, T4 `TestNoHubPasses`, T5 `TestASlowResponderPasses`: `stdout "" is no hook JSON:
  unexpected end of JSON input`, then `exit 0, stdout "", stderr ""; want exit 0 and a critical finding with its
  remedy`.
- T6 `TestTheSessionMessage`: `{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup"}: no session
  message` (one line per event).
- T7 `TestTheAction`: `Bash: no action` (one line per tool).
- C1 `TestContractSessionEventsCompaction`: `session/events after a compaction: {… Messages:[] Provided:false …};
  want one message`.
- C3 `TestContractSessionEventsInvariant`: `0 session messages written; want 4` and the three scripted calls that
  did not happen.
- C2 and T8 passed on the stub: a client that writes nothing keeps the default, and a client that does nothing is
  fast. The mutation checks show what guards them.

Mutation checks after green, one at a time:

- No shell map (`Bash` stays `Bash`): T1 (the ask differs from the script) and T7 fail.
- Fail closed (a refusal in place of the critical finding): T3, T4 and T5 fail.
- SessionStart `compact` gives `start`: T1 and T6 fail.
- Every verdict allows: T2 fails.

## Design output

**Built.** `se/cmd/se-hook/`:

- `main.go`: `main`, `seHub`, `run`, `session` (A3, A5), `action` (A4) and `failed` (A6). `main` reads standard
  input and the environment, opens the hub lazily and calls `run`. `seHub` opens the hub as `se` does, with the
  2 s wait and the `se` program beside `se-hook` as the daemon.
- `hook_test.go` (T1 to T8), `contract_test.go` (C1 to C3), `real_test.go` (R1, `SE_REAL=1`).
- `testdata/session.jsonl` and its `README.md`: the session of SP12's first run as Claude Code payloads.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `SE_REAL=1 go test ./cmd/se-hook` passes.
`GOOS=windows go build ./...` passes.

**Time (the card's budget of 50 ms).** In memory (T8), a PreToolUse round trip through the client and the static
bus takes about 0.1 ms. The assert is 25 ms. With the built program and a real hub (R1), a call takes 12 to 15 ms,
with the program's start. The assert is the whole 50 ms. R1 also shows that a session write of the short
`se-hook` process reaches a watcher before the process ends.

**Differences from the design input.** R1 got a second check during the build: the session write of an ended
`se-hook` reaches a watcher. A lost write on `Close` would have been silent.

**What a person would have had to decide (the card's person mark).**

1. A1: a program of its own (`se-hook`) against AB1 D2's `se hook <event>`. This build took the card's place. If
   the person wants one binary, `run` moves to a package and `se hook` calls it; the tests move with it.
2. A6: fail open with a critical finding. Until a `guard/check` responder runs (PS3), every PreToolUse prints the
   finding. The person decides whether the client goes into the harness settings before PS3.
3. A5: the role and the package come from `SE_ROLE` and `SE_PACKAGE`. AB2.1 (`session/start`) must set them.
4. A8: the client starts the hub through the `se` program beside it. The install must put both programs in one
   folder.

**Findings for later packages.**

- AB4.1 (pre-tool hook asks): the `guard/check` call is built here. AB4.1 needs the responder and the settings
  lines (below), not a second client.
- AB2.1 and AB2.2: set `SE_ROLE=worker` and `SE_PACKAGE=<id>` in a worker's environment (A5).
- `session/events` is a set keyed by session. But each `se-hook` process writes only its own message. The value
  dies with the process (HUB1.2's first finding). A reader sees each write through `Watch`; a `Read` after the
  process ends gives the default. Learn and Work must watch, or a long-lived writer must keep the set.
- With the hub off (HUB1.3), the client runs on a static router of its own. Session writes reach no one. Every
  PreToolUse passes with the critical finding. The benchmark's hub-off run then has no guards (HUB1.3 Open 3).
- The client handles SessionStart, PreCompact, SessionEnd and PreToolUse. UserPromptSubmit, PermissionRequest,
  PostToolUse, Stop and the others pass with no message: the contract has no type for them yet (AB1.4, AB2.4, AB4).
- BM1.1 (replay) can replay `testdata/session.jsonl` through `run` with the fake hub, as T1 does.

**Settings lines a person would add** (not installed tonight). With `se` and `se-hook` in one folder on the path:

```json
{"hooks": {
  "SessionStart": [{"hooks": [{"type": "command", "command": "se-hook"}]}],
  "PreCompact":   [{"hooks": [{"type": "command", "command": "se-hook"}]}],
  "SessionEnd":   [{"hooks": [{"type": "command", "command": "se-hook"}]}],
  "PreToolUse":   [{"matcher": "*", "hooks": [{"type": "command", "command": "se-hook", "timeout": 10}]}]
}}
```

## Open

1. **No `guard/check` responder yet.** Provisional: the client fails open (A6). Question for the person: install
   the client before PS3? Each tool call then prints a critical finding. Or wait for PS3?
2. **One binary or two (A1).** Provisional: `se-hook` beside `se`. Question: keep two programs, or move the client
   into `se hook` (AB1 D2)?
3. **Role and package of a session (A5).** Provisional: `SE_ROLE` and `SE_PACKAGE`. Question: does the role come
   from the environment that `session/start` sets, or from a hub value?
4. **The worst case of the wait.** A start of the hub can wait 2 s (HUB1.1's `startWait`), and the call waits 2 s
   more. The worst PreToolUse then takes about 4 s. Question: is 4 s right for a stalled SE, or must the client
   give up sooner?
5. **The recorded session is partly made.** SP12 logged only the event order and the tool names. The payload fields
   come from `se/tests/events/claude/`. A full recording from a real session should replace it.
