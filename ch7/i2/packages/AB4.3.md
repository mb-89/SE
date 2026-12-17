---
id: AB4.3
title: State after a compaction
group: AB4
serves: [F4.c, DEC-7b]
in: [AB1.2, VC2.2]
where: [se/internal/agent/doors/compact.go]
estimate_min: 150
---
# AB4.3 State after a compaction

Outcome: After a compaction or a resume, the agent knows again where the work stands, without you telling it.

Bottom line: At the session start that follows a compaction or a resume, the hook client gives the agent a few lines
of SE's state: its package, the step, what waits for you and the open errors. No settings values. The lines come
from hub values the agent binding reads already. A CUE file picks and words them.

## Changes at bless

The person blessed it with a change: "we cant spam every settings value that changed. dont do that".

- The lines list no settings value. The line `settings not default: …` is gone, and `settings/effective` is not read.
- Kept: only what the agent needs to go on. The head names the package (`SE_PACKAGE`, AB1.2 A5). New: the line
  `waiting for you: <Q> items` (the `Q` count of `work/state`), the open questions for the person.
- Old D6 (settings of every session) is gone with it. D3, D4, the Interfaces and T3 changed to match.
- This departs from DEC-7b, which binds "non-default settings back in context". A finding for the integrator.

## For the person

- After a compaction or a resume, the agent's next turn starts with at most four lines, for example:
  `[SE] state after compaction: package AB4.3` / `step: 3.2 done, next 3.3; out of date: 3.3` /
  `waiting for you: 3 items` / `open: critical guard.secret docs/x.md:3; error links.missing docs/plan.md:14; and 2
  more`. No settings values (your change at bless).
- The state comes only from hub values (`work/state` and the four `findings/*`). The agent binding
  does not call `vc.Resume` (as AB5 S4). Rejected: VC2.2's long form `Report.Lines()` in the restate. The agent
  binding would then touch the version control door, and `ports.yaml` gives it the harness door only.
- Risk: no module writes `work/state` yet (WQ1.1). Until then the step line is left out. With no value at all, the
  agent gets one line: the state is not known, and the remedy.
- It restates after a resume too, not only after a compaction (DEC-7b: "after every compaction or resume"). Not at a
  new start or a clear.
- Your rule "use CUE where CUE gives the logic": a CUE file holds the whole rule (what is picked, the order, the cap
  and the words). Go only reads the hub and passes the values in. Rejected: the same filter as Go loops.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The hook client restates on SessionStart with `source` `compact` or `resume`. It puts the lines into the answer's `Context` (Claude Code's `additionalContext`). PreCompact stays as it is (AB1.2: a `compaction` message). | Claude Code takes added context at SessionStart, not at PreCompact. DEC-7b names compaction and resume. AB4 D3. | Restate at PreCompact: its output does not reach the turn after the compaction. Restate at every start: a new chat has the start report (AB1.3). |
| D2 | Sources: the agent instance's hub ports that exist in `wiring.yaml`: `status` (`work/state`), `findings` (`findings/checks`, `findings/items`, `findings/process`, `findings/install`). `Read` each once. | One producer per value (DEC-U17). No new port, no contract change. | `vc.Resume` in `se-hook`: a second producer of the step and a door the agent element does not have (`ports.yaml`, `io: [harness]`; AB5 S4). A new request `vc/resume`: a contract change nobody started. |
| D3 | The rule is a CUE file, `se/internal/agent/doors/restate.cue`, embedded. Input `in: {source, package, state, findings}` as JSON values; output `out: lines: [...string]`. CUE does the picking (severity `critical` or `error`; `Q` above 0), the order (critical first, then by rule and path), the cap and the words. Go (`compact.go`) reads the hub, builds `in`, evaluates with `cuelang.org/go` (already a dependency) and returns `out.lines`. | The person's rule: where CUE gives the logic, use CUE. One file holds the whole rule; a change of words is a change of one file. | Go loops for the filter and the text: the logic again in Go. Filter in CUE, words in Go: the rule in two places. |
| D4 | The lines: a head `[SE] state after compaction` (or `after resume`), with `: package <id>` when `SE_PACKAGE` is set; `step: <work/state step>`, with `; out of date: <steps>` when there are some; `waiting for you: <Q> items` when `Q` is above 0; `open: <severity> <rule> <path>[:<line>]`, at most 3, then `and <n> more`. A part with no value, or not provided, is left out (DEC-U62). | AB4 open point 1: under 200 tokens. The person's change: only what the agent needs to go on. The agent asks `se status` for more. | Settings values (the person: no). The remedy of each finding: too many tokens. Counts only (`E 2`): the agent cannot act on a count. |
| D5 | No value provided at all (no writer of any source): one line `[SE] state after compaction: not known; remedy: run se once in the project to start SE's elements`. A port error: fail open with AB1.2's critical finding (A6), exit 0. | DEC-3b: a stalled SE never stalls the agent. The agent must know that it has no state, not believe there is none. | Silence: the agent takes "nothing" as "all clear". |
| D7 | The old `se hook` route (`state.Start`, `app.go`) stays. AB4.3 adds the restate to `se-hook` only. | The old route still serves the installed harness settings (`install/harness.go`). Its removal goes with the switch of the settings to `se-hook` (a finding, DEC-U52). | Remove `state.Start` here: it also gives the start report, retro and upgrades, which other packages own. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| In | Claude Code (the harness), at each SessionStart | Program `se-hook`, the event JSON on standard input (AB1.2) | `{session_id, hook_event_name: "SessionStart", source: "compact" \| "resume" \| "startup" \| "clear", transcript_path, cwd}` | Exit 0. Standard output: the hook JSON `{hookSpecificOutput: {hookEventName: "SessionStart", additionalContext: "<lines>"}}`, written by `harness.Real.Answer` from `sio.Answer{Context}` |
| Hub, in | `hookclient.RunWith`, through `doors.Restate` | `sio.HubPort` of instance `agent`, `Read("work/state")` | - | `#State{kind: "status", values: {Q, N, S, I, W, E, C, step?, out_of_date?, …}}`, with `Provided` |
| Hub, in | same | `Read` of `findings/checks`, `findings/items`, `findings/process`, `findings/install` | - | `#Findings`: `{<id>: {id, rule, severity, path?, line?, step?, cause, expectation, remedy, link}}`, or `#Unknown` |
| Go | `hookclient` (and any later caller, for example `/se:status`) | `doors.Restate(p sio.HubPort, source, pkg string) ([]string, error)` in `compact.go` | the agent's port; `source` `compact` or `resume`; `pkg` from `SE_PACKAGE`, may be empty | the lines of D4, or the one line of D5; an error only for a port error |
| CUE | `doors.Restate` | the embedded `restate.cue`, evaluated with `cuelang.org/go` | `in: {source, package, state, findings}` (JSON of the hub values; a value not provided is absent) | `out: lines: [...string]` |

No new NATS subject, MCP tool, HTTP route, file or contract row. The hub names above are the existing subjects.

## Ports and message types

Instance `agent`, ports `status: in state` and `findings: in finding` (`ports.yaml`, `wiring.yaml`). Message types
`state` and `finding`. Out: the harness answer through `harness.Real.Answer`.
Not called: the version control port and `settings` (the person's change). The `session/events` write of AB1.2 stays as it is.

## Tests

In `se/internal/agent/doors/compact_test.go` and `se/internal/agent/hookclient/`, in memory, on the fake hub:

- T1 `TestCompactionStartsWithState` (the card): PreCompact, then SessionStart `compact`, through `hookclient.Run`.
  The hub holds a `work/state` and three open findings; `SE_PACKAGE` is set. The answer's `additionalContext`
  holds exactly the four lines of D4.
- T2 `TestResumeRestatesStartDoesNot`: `resume` gives the lines with the head `after resume`; `startup` and `clear`
  give no restate.
- T3 `TestNoSettings`: with two session settings on the hub, no line names a setting key or value (the person's
  change).
- T4 `TestOpenMostSevereFirstCapped`: 1 critical, 4 errors and 2 warnings: the critical first, then 2 errors, then
  `and 2 more`; no warning.
- T5 `TestEmptyPartsLeftOut`: no `step`, no non-default setting, no open finding: only the head and the parts with
  values (DEC-U62).
- T6 `TestNothingProvided`: no writer of any source: the one line of D5 with its remedy.
- T7 `TestPortErrorPasses`: a port that fails: exit 0 and AB1.2's critical finding as context.
- T8 `TestUnderTwoHundredTokens`: the largest restate the caps allow (long step words, rules and paths) has at most 800
  characters. The values are cut with `…` to keep it.
- T9 `TestRestateCUE`: `restate.cue` alone, evaluated on JSON inputs, gives the lines of T3 and T4. The rule is
  tested without the Go glue, and `compact.go` holds no word and no filter.

No contract test: `verification.md` lists none for AB4.3 (`F4.c | -`). The agent reader rows of `work/state`
belong to AB5.

## Red

The tests ran first against a stub `compact.go`: `Restate` and `Rule` gave no lines, and `restate.cue` was empty.

- T1 (doors) `TestCompactionLines`: `compact_test.go:55: after a compaction: got [] want ["[SE] state after
  compaction: package AB4.3" …]`
- T2 `TestResumeHead`: `compact_test.go:67: after a resume: got [] want ["[SE] state after resume" …]`
- T4 `TestOpenMostSevereFirstCapped`: `compact_test.go:98: seven open findings: got [] …`
- T5 `TestEmptyPartsLeftOut`: `compact_test.go:109: nothing to restate: got [] …`
- T6 `TestNothingProvided`: `compact_test.go:118: no writer: got [] …`
- T8 `TestUnderTwoHundredTokens`: `compact_test.go:142: the largest restate is not cut with … and a count`
- T9 `TestRestateCUE`: `compact_test.go:160: the rule alone: got [] …` and `compact_test.go:165: a change of the
  head in restate.cue alone: [] <nil>`
- T1 (hook client) `TestCompactionStartsWithState` and T2 `TestResumeRestatesStartDoesNot`: `restate_test.go:26:
  exit 0, stdout "", stderr ""; want exit 0 and hook JSON`
- T3 `TestNoSettings` and T7 `TestPortErrorPasses` passed on the stub. A stub that says nothing names no setting.
  With no hub, AB1.2's session write already fails open. Both guard against a regression, not a missing feature.

## Output

Outcome: After a compaction or a resume, the agent knows again where the work stands, without you telling it.
Reached in memory: the hook client's answer to the SessionStart after a compaction or a resume holds the lines. Not
yet seen in a real session: no module writes `work/state` yet (WQ1.1), so a real session gets "not known" today.

### For the person

- After a compaction or a resume, the next turn starts with at most four lines: the package, the step words, what
  waits for you and the open critical and error findings. No settings values (your change at bless).
- Until WQ1.1 writes `work/state`, a real session gets one line: `[SE] state after compaction: not known; remedy:
  run se once in the project to start SE's elements`.
- The rule is all in `restate.cue`. Cost: the CUE library now loads in `se-hook` at every hook call. A PreToolUse
  start went from about 43M to about 58M instructions, 12% of its 50 ms budget. The evaluation itself (only at a
  compaction or resume) takes about 1.3 ms.

### What was built

- `se/internal/agent/doors/restate.cue`: the rule (D3, D4, D5). Input `in: {source, package, known, state,
  findings}`, output `out: lines`.
- `se/internal/agent/doors/compact.go`: `Restate(p, source, pkg)` reads `work/state` and the four `findings/*`
  and fills `in`. `Rule(rule, in)` evaluates the embedded rule with `cuelang.org/go`.
- `se/internal/agent/hookclient/hookclient.go`: `restate` is called on SessionStart `compact` or `resume`. Its lines
  go after the identity, if any, in the answer's context. A port error gives AB1.2's critical finding (A6).
- Tests: `doors/compact_test.go` (T1 to T6, T8, T9 on the module) and `hookclient/restate_test.go` (T1, T2, T7
  through `Run`).

### Differences from the design input

- The head line also carries `not known` and the remedy when nothing is provided (D5). It is one line, not two.
- The input has a field `known` (some value was provided). Go sets it from `Provided`; CUE decides what it means.
- Four old tests of AB1.2 and AB1.3 expected no output after a compaction or a resume: `TestARecordedSessionPassesThrough`,
  `TestClearAndResumeIdentify`, `TestCompactIsSilent` and `TestBarShowsNothingAdded`. They now expect the restate
  after the identity, if any. Their identity checks are unchanged.
- A SessionStart answer with context only is plain standard output (the adapter's existing form), not hook JSON.
  Claude Code adds both to the context. The tests accept both.

### Checks

`gofmt -l .` is empty. `go vet ./...` and `GOOS=windows go vet ./...` pass. `go test ./...` in `se/` passes after
the merge of the base. `SE_REAL=1` passes in `cmd/se-hook` and `internal/agent/...`. One `SE_REAL=1` run of
`TestRealHookTime` during the full suite counted 4.6G instructions and failed. Three runs alone counted 58M, 82M and
58M and passed. The base counts 43M.

### Findings for later packages

- DEC-7b binds "non-default settings back in context". The person's change at bless says not to list them. The
  record should say so (integrator).
- WQ1.1: until `work/state` has a writer, the restate says "not known" in every real session.
- The old `se hook` route (`state.Start`, `app.go`) still gives its own start report on every SessionStart. It goes
  when the harness settings switch to `se-hook` (DEC-U52).
- `TestRealHookTime` can fail under the load of the full `SE_REAL=1` suite. Its count includes the cold start.
  BM1.x or the test kit should look at it.
- If the CUE load in `se-hook` becomes too costly, the rule can run in the `se` program instead, which already loads
  CUE. Not done: today it is 12% of the budget.

## Open

- None that needs the person.

### Time

- **Work:** 45 minutes (design input 20, tests and build 25).
- **Overhead:** 20 minutes (reading in, merging the base, test runs, reports).
- **Lost:** 10 minutes (the state values path in CUE, a loop name that shadowed a field, the package-level
  variable rule, and checking the one failed time count against the base).
