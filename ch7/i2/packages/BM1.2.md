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

Outcome: at a release or whenever the person asks, the person gets a recommendation to run or skip the benchmark,
and on their yes SE runs the same tasks with and without SE and adds one comparable record to the history.

## For the person

1. Nothing runs without your yes. At a release SE publishes its advice (run or skip, with reasons) and
   `se benchmark run` asks "Run the benchmark on <version>?". Your yes is `se benchmark run --no-ask` or
   `/se:benchmark` typed by you. Runs cost model time, so an agent never starts one by itself.
2. A run does each task of the suite twice, in its own fresh sessions: once with SE, once as a plain agent with SE
   switched off. The harness, model and settings are the same for both and are written into the record (F55.b).
3. Each run is one record in `tools/benchmark/history/`, with SE's version, model, harness, settings, the suite's
   hash and per task: passed, time and tokens. The history is the one owner of benchmark numbers (F55.c).
4. A record with a model that differs from the last record's model starts a new baseline: SE compares a run only
   with earlier runs of the same model.
5. **Advice rule:** skip when the change since the last run touches fewer than 50 lines of SE's code outside tests,
   else run; with no earlier run of this model, run. The threshold is my guess; you can change it.
6. Risk: the suite is SE's own small task set in `tools/benchmark/suite/` until you name an outside suite. A run
   with no tasks is refused.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Code in `se/tools/benchmark/run/`, program and hub responder; in the Go module like BM1.1 (B1). | BM1.1's reason: only code below `se/` imports `se/internal`. | Top-level `tools/`. |
| R2 | `benchmark/run` without `no_ask` answers `needs_person: true` and the question; it starts nothing. With `no_ask` it runs. | The contract examples; F55.a. | A config switch for unattended runs: against F55.a. |
| R3 | Tasks: the files of `tools/benchmark/suite/`, each read as bytes and hashed; the suite hash is the hash of the sorted task hashes. The run refuses when a task's bytes change during the run. | IF7.a: tasks read unchanged. | Copy tasks into the record: two homes. |
| R4 | Each task, each arm: `session/start {role: worker}` with the arm's setting (`se: on` or `se: off`); the arm sees the task text only; the result is pass or fail from the task's own check, the time from the clock port and the tokens from LN2.1's measures (with SE) or the transcript tokens of AB2.4 (plain). | Same setup (F55.b); each in its own session. | One session for both arms: the second learns from the first. |
| R5 | Record: an item of template `benchmark-run` written by `items/put` (source `benchmark`, path `tools/benchmark/history/<version>-<model>-<suite hash 8>.md`); front matter `{version, model, harness, settings, suite, baseline, tasks: [{id, arm, passed, seconds, tokens}]}`. Not pushed; the release step commits it (DEC-U82). | IF7.b; the contract's owner rule for `tools/benchmark/history/`. | A JSON file outside the items: no filter, no history query. |
| R6 | `baseline: true` when no earlier record has the same model. | F55.c. | A baseline per version: every release would reset it. |
| R7 | `benchmark/advice` reads `release/status`; in phase "waiting for the person" it writes `{text: run|skip with reasons, needs_person: true}`; else empty. Reasons: last run (version, model), lines changed since, the rule of For the person 5. | DEC-U23: a component reacts to values. | Hook into the release flow: DEC-U23 forbids it. |
| R8 | `benchmark/history` answers from `items/query` on the history with the filter language and `head`; the text compares each run with the baseline of its model (pass rate and time, with SE against without). | The contract. | |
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
