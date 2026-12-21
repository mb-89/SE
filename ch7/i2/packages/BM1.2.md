---
id: BM1.2
title: Runs on a yes
group: BM1
kind: tool
serves: [F55.a, F55.b, F55.c, IF7.a, IF7.b, DEC19]
in: [BM1.1, MSG1.2]
do: "Run with and without SE on a yes; keep the history."
out: benchmark runs
where: [tools/benchmark/run/]
test: "a release asks and runs nothing without yes; a new model starts a new baseline"
names: [benchmark/run, benchmark/history, benchmark/advice]
estimate_min: 160
---
# BM1.2 Runs on a yes

Outcome: at a release or whenever the person asks, the person gets a recommendation to run or skip the benchmark.
On their yes SE runs the same tasks with and without SE and adds one comparable record to the history.

## For the person

1. Nothing runs without your yes. At a release SE publishes its advice (run or skip, with reasons) and
   `se benchmark run` asks "Run the benchmark on <version>?". Your yes is `se benchmark run --no-ask` or
   `/se:benchmark` typed by you. Runs cost model time, so an agent never starts one by itself.
2. A run does each task of the suite twice, in its own fresh sessions. One is with SE, one is a plain agent with SE
   switched off. The harness, model and settings are the same for both and are written into the record (F55.b).
3. Each run is one record in `tools/benchmark/history/`. It has SE's version, model, harness, settings and the
   suite's hash. Per task it has: passed, time and tokens. The history is the one owner of benchmark numbers (F55.c).
4. A record with a model that differs from the last record's model starts a new baseline. SE compares a run only
   with earlier runs of the same model.
5. **Advice rule:** skip when the change since the last run touches fewer than 50 lines of SE's code outside tests.
   Otherwise, run. With no earlier run of this model, run. The threshold is my guess; you can change it.
6. Risk: the suite is SE's own small task set in `tools/benchmark/suite/` until you name an outside suite. A run
   with no tasks is refused.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Code in `se/tools/benchmark/run/`, program and hub responder; in the Go module like BM1.1 (B1). | BM1.1's reason: only code below `se/` imports `se/internal`. | Top-level `tools/`. |
| R2 | `benchmark/run` without `no_ask` answers `needs_person: true` and the question; it starts nothing. With `no_ask` it runs. | The contract examples; F55.a. | A config switch for unattended runs: against F55.a. |
| R3 | Tasks: the files of `tools/benchmark/suite/`, each read as bytes and hashed; the suite hash is the hash of the sorted task hashes. The run refuses when a task's bytes change during the run. | IF7.a: tasks read unchanged. | Copy tasks into the record: two homes. |
| R4 | Each task, each arm: `session/start {role: worker}` with the arm's setting (`se: on` or `se: off`). The arm sees the task text only. The result is pass or fail from the task's own check. The time is from the clock port. The tokens are from LN2.1's measures (with SE) or the transcript tokens of AB2.4 (plain). | Same setup (F55.b); each in its own session. | One session for both arms: the second learns from the first. |
| R5 | Record: an item of template `benchmark-run` written by `items/put` (source `benchmark`, path `tools/benchmark/history/<version>-<model>-<suite hash 8>.md`). Front matter `{version, model, harness, settings, suite, baseline, tasks: [{id, arm, passed, seconds, tokens}]}`. Not pushed; the release step commits it (DEC-U82). | IF7.b; the contract's owner rule for `tools/benchmark/history/`. | A JSON file outside the items: no filter, no history query. |
| R6 | `baseline: true` when no earlier record has the same model. | F55.c. | A baseline per version: every release would reset it. |
| R7 | `benchmark/advice` reads `release/status`; in phase "waiting for the person" it writes `{text: run|skip with reasons, needs_person: true}`; else empty. Reasons: last run (version, model), lines changed since, the rule of For the person 5. | DEC-U23: a component reacts to values. | Hook into the release flow: DEC-U23 forbids it. |
| R8 | `benchmark/history` answers from `items/query` on the history with the filter language and `head`; the text compares each run with the baseline of its model. It compares pass rate and time, with SE against without. | The contract. | |
| R9 | The suite is SE's own task set until the person names an outside one (Open 1). | IF7.a needs some suite now. | Pick an outside suite here: a choice for the person. |

## Interfaces

- **Person or agent → Benchmark.** Hub request `benchmark/run` (commands `se benchmark run`, `/se:benchmark`):
  request `{args: {no_ask?: true}, actor, proof}`; answer `#Answer{text, needs_person}`: the question, or the run's
  summary and the record path.
- **Person → Benchmark.** `benchmark/history` (`se benchmark history [filter] [--head n]`): request `{filter?,
  head?}`; answer `#Answer{text}`.
- **Benchmark → everyone.** Value `benchmark/advice`: `#Answer{text, needs_person}`; empty when not installed.
- **Benchmark → hub.** `session/start {args: {role: "worker"}}` per task and arm; `items/put` and `items/query` for
  the history; reads `release/status`; `log/read` through LN2.1 for the measures.
- **Files.** Reads `tools/benchmark/suite/*`; writes `tools/benchmark/history/*.md` through Items.

## Tests

In memory: fake hub, fake sessions (a scripted agent that passes or fails tasks), fake clock.

- B-T1 `a release asks and runs nothing without yes` (card, F55.a): `benchmark/run {}` gives `needs_person` and
  no `session/start`.
- B-T2 `a new model starts a new baseline` (card, F55.c): two runs with model A, then one with B; B's record has
  `baseline: true` and is compared with nothing of A.
- B-T3 `the result is in the history` (F55.c): one record with all fields of IF7.b.
- B-T4 `the tasks are unchanged` (IF7.a): a recorded suite; the record's suite hash equals the files' hash; a task
  changed during the run gives a refusal.
- B-T5 `both arms have the same setup` (F55.b): the two `session/start` asks differ only in `se`.
- B-T6 `advice: a tiny change gets skip`, a large one run, no earlier run run.
- B-T7 `history with a filter and head`.
- Contract cases: `benchmark/advice` 3, `benchmark/history` 4, `benchmark/run` 4.

## Open

1. **Which suite.** SE's own task set is a stand-in. The person may name an outside benchmark suite; IF7.a then
   reads its tasks unchanged from its own folder.
2. **F55.d (fault stop)** is not in this card's `serves`; I leave it out.

## Red

Each test failed against a stub that answered "not built", or with no responder on the hub. The failure lines:

- `TestContractRunAsks`: `Ask benchmark/run: [] refused: no responder answers benchmark/run.`
- `TestContractRunNoAsk`: `Ask benchmark/run: [] refused: no responder answers benchmark/run.`
- `TestContractRunFromTheAgent`: `Ask benchmark/run: [] refused: no responder answers benchmark/run.`
- `TestContractRunRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error nats: no responders available for request`
- `TestContractHistory`: `Ask benchmark/history: [] refused: no responder answers benchmark/history.`
- `TestContractHistoryHead`: `Ask benchmark/history: [] refused: no responder answers benchmark/history.`
- `TestContractHistoryFilter`: `Ask benchmark/history: [] refused: no responder answers benchmark/history.`
- `TestContractHistoryRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error nats: no responders available for request`
- `TestContractAdviceAtTheRelease`: `Advise: not built`
- `TestContractAdviceDefault`: `Advise: not built`
- `TestAReleaseAsksAndRunsNothingWithoutYes` (B-T1): `the ask &{Kind:benchmark/run Args:map[] ...}: not built`
- `TestANewModelStartsANewBaseline` (B-T2): `the ask &{Kind:benchmark/run Args:map[no_ask:true] ...}: not built`
- `TestTheResultIsInTheHistory` (B-T3): `the ask &{Kind:benchmark/run Args:map[no_ask:true] ...}: not built`
- `TestTheTasksAreUnchanged` (B-T4): `LoadSuite: [] not built`
- `TestBothArmsHaveTheSameSetup` (B-T5): `the ask &{Kind:benchmark/run Args:map[no_ask:true] ...}: not built`
- `TestAdvice` (B-T6): `not built`
- `TestHistoryWithAFilterAndHead` (B-T7): `the ask &{Kind:benchmark/run Args:map[no_ask:true] ...}: not built`

## Design output

### For the person

Outcome reached in the core: on your yes, SE runs each task with and without SE and adds one comparable record.
The hub side is built and tested with a fake runner. Three ends are not built yet, so no real run can start today.

1. **Contract change.** `session/start` now takes `se: on|off`. The examples of `benchmark/run` and
   `benchmark/advice` now list the calls they really make. Without it, no run could tell its two arms apart.
2. **Same measure for both arms.** One outcome reader gives passed and tokens for both arms, from the session's
   transcript. I rejected LN2.1's log for the SE arm: a plain session has no SE log, so the two would differ.
3. **Not built here, so no real run yet.** Three ends are missing. They are the reader of a session's outcome, the count of
   changed lines for the advice, and the start of the component in the daemon. The reader waits for the end, runs
   the task's check and counts the tokens.
4. **The suite is empty.** `tools/benchmark/suite/` holds no task yet. A run refuses with `benchmark.empty-suite`.
   You still choose the suite (Open 1).
5. A record has two more fields: `at` (the start time) and `status` (`unreleased`). The release step sets
   `released`, so the filter `status: released` works.

### What was built

- `se/tools/benchmark/run/run.go`: the instance `benchmark`.
  - `Serve` answers `benchmark/run` and `benchmark/history`; `Advice` writes `benchmark/advice` at each write of
    `release/status`.
  - `Run` without `no_ask` answers "Run the benchmark on <version>?" with `needs_person` and makes no call.
  - With `no_ask`: first `items/query` for the earlier runs. Then per task `session/start` with SE on, then off,
    each followed by the outcome reader. Last, one `items/put` of template `benchmark-run`.
  - `LoadSuite` reads the tasks as bytes. The suite hash is the hash of the sorted task hashes. Before each
    session and at the end the suite is read again. A change gives `benchmark.task-changed` and no record.
  - `History` sends the filter to `items/query` unchanged, sorts newest first, keeps `head`, and compares each run
    with the oldest run of its model in the list.
  - `Advise` writes the empty value unless the release waits for the person. Then: run with no earlier run of the
    model, else skip below 50 changed lines, else run.
  - Every refusal has an ID in `detail.id` (DEC-U81): `benchmark.bad-ask`, `benchmark.empty-suite`,
    `benchmark.suite-unreadable`, `benchmark.task-changed`, `benchmark.no-outcomes`, `benchmark.no-session`.
- Tests: `run_test.go` (B-T1 to B-T7), `contract_test.go` (10 contract cases: `benchmark/run` 4,
  `benchmark/history` 4, `benchmark/advice` 2; the invariant check through `kit.Sends`), `fake_test.go`.
- Contract: `ch6/i2/contracts/contracts.cue`, `contracts.json` and its copy in `se/internal/hub/contracts/`.

### Differences from the design input

- R1: no program. The component has its responders, but no `cmd`: nothing starts it yet (finding 1).
- R4: one outcome reader for both arms, not LN2.1's log for the SE arm. The port `read-log` stays unused.
- R4: `session/start` carries `package: <task id>` and `se`. That needed the contract change (DEC-U75).
- R5: two more fields, `at` and `status`. The body is one fixed line.
- R7: the count of changed lines comes from a function the program gives. Without it the advice says run, as
  the size of the change is not known.

### Findings for later packages

1. **The start of the component.** The daemon must start `benchmark` with `Serve` and `Advice`, only in SE's own
   clones (DEC-U12). No package owns this yet.
2. **The outcome reader.** It waits for a worker's end, runs the task's check and counts the tokens with AB2.4.
   BM1.3 or a harness package builds it. `session/start` answers at the start, so the reader must wait.
3. **The agent's `session/start`** must honour `se: off`: the same harness and settings, with SE's hooks off.
4. **Changed lines.** The benchmark has no `vc/read` port. The advice needs it, or the program gives the count.
5. **The release step** sets `status: released` on the record when it commits it (DEC-U82).
6. **Fake hub.** It cannot take the reply `answer: {}` of an `items/query` example (`#Items` as a map). The tests
   script `[]`. The fake hub, or the examples, should take one form.
7. Caller cases not claimed here: `items/put` 3, `items/query` 1, `log/append` 1, `log/read` 1,
   `release/status` 3, `session/start` 1.

### Time

- **Work:** 75 minutes: tests, code, the contract change and this output.
- **Overhead:** 30 minutes: reading in, merging the base, installing cue, the full test runs, the report.
- **Lost:** 10 minutes: two name clashes in the package, the actor of own calls, the `{}` reply of the fake hub.
