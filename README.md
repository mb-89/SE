# SE benchmark results

This branch holds the benchmark results of SE. It holds no code. It shares no history with the code branches.

Background: `ch8/benchmark-proposal.md` and `ch8/bench-brief.md` on the branch `concept-research`.

## Where to start

- `EXECUTIVE-SUMMARY.md`: the answer in one page.
- `LESSONS.md`: every lesson with its evidence, by id (L1, L2, ...). Cite these in later arguments.
- `index.md`: one row per run, defects and decisions.
- `designs/`: benchmark designs not yet run.

## Layout

```
README.md
index.md                                  one row per run
runs/<YYYY-MM-DD>-<benchmark>-<stage>/    one folder per run
    run.json
    ledger.jsonl
    report.md
    findings.md
    transcripts.tar.gz                    only if under 50 MB
```

- `<benchmark>`: for example `scb` (SlopCodeBench) or `icae` (ICAE-Bench).
- `<stage>`: `spike`, `pilot`, or a later stage.
- A run that used Sonnet by mistake keeps `sonnet` in its folder name.

| File | Content |
|---|---|
| `run.json` | Benchmark name and commit, SE commit, Claude Code version, models per role, price table, start and end time, the task list. |
| `ledger.jsonl` | One line per step: one task or checkpoint, in one arm, in one repeat. Fields below. |
| `report.md` | Per arm: totals and medians. Per task: one row per arm. Then what broke. |
| `findings.md` | Each SE breakage: what happened, where in the transcript, which SE part. One line each. |
| `transcripts.tar.gz` | The stream-json transcripts. If the file is 50 MB or more, it is not here. Then `report.md` gives its name and size. |

Each run names the SE commit that it tested, in `run.json` and in `index.md`.

## Ledger fields

Each line of `ledger.jsonl` is one JSON object with these fields. A field is `null` where the benchmark does not give it.

| Field | Meaning |
|---|---|
| `benchmark` | Benchmark name. |
| `task` | Task or problem id. |
| `step` | Checkpoint or step index. |
| `arm` | `bare` or `se`. |
| `repeat` | Repeat index. |
| `ended_by` | `done`, `budget`, `error` or `timeout`. |
| `hidden_pass` | Hidden tests passed. |
| `hidden_total` | Hidden tests in total. |
| `regress_fail` | Earlier hidden tests that failed at this step. |
| `regress_total` | Earlier hidden tests run at this step. |
| `coverage` | Share of hidden facts found. |
| `questions` | Questions to the simulated person. |
| `person_words` | Words that the simulated person wrote. |
| `erosion` | Erosion score. |
| `verbosity` | Verbosity score. |
| `judged` | Score of the design judge. |
| `tokens_in` | Input tokens. |
| `tokens_cache_write` | Cache write tokens. |
| `tokens_cache_read` | Cache read tokens. |
| `tokens_out` | Output tokens. |
| `usd` | Exact cost in USD. |
| `minutes` | Wall time in minutes. |
| `se_refusals` | Refusals by SE. |
| `notes` | Free text. |

## Rules

- The results are stored as the run made them. Nobody changes them here.
- Cost is exact, never estimated.
