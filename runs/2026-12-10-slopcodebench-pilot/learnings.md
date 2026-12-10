# Learnings: SlopCodeBench pilot (10 Dec 2026)

Written by the bench manager from the transcripts, the ledger and `analysis/`. The run data is unchanged. One run per checkpoint and arm (n = 1). The 18 checkpoints come from 4 problems, and the checkpoints of a problem build on each other. So for most questions the sample is 4 problems, not 18 checkpoints.

The SE process findings are the same as in the ICAE-Bench pilot. Their full text is in [../2026-12-10-icae-pilot/learnings.md](../2026-12-10-icae-pilot/learnings.md), sections 1 and 2. Here only the evidence from this benchmark.

## 1. The agent skipped kickoff in all 18 checkpoints

- SessionStart said "mode: SE / no steps done; out of date: kickoff, 6.1-6.3; next: kickoff" at each checkpoint (`pilot-se/*/checkpoint_*/agent/stdout.jsonl`, the first `hook_response`).
- In 17 of 18 checkpoints, the first answer names kickoff and goes on to build, for example `file_backup/checkpoint_1`: "The next SE step is the kickoff. You asked me to do the implementation now, so I'll start there." In `execution_server/checkpoint_3` the agent built first and named the step after the work.
- The stub person was never asked. A question would have cost nothing: the stub answers "Your call. Decide, and note your decision."
- Consequence: this pilot measures SE's persona and hooks against bare, not SE's process.

## 2. `se` was not on the PATH

- The agent called `se` only 4 times in 18 checkpoints, always late, to commit or to see the state: `se checkpoint --help` in `database_migration/checkpoint_2`, `eve_route_planner/checkpoint_1` and `file_backup/checkpoint_3`, and `se state` in `eve_route_planner/checkpoint_2`. Each failed with "se: command not found".
- After the failure, the agent committed with plain `git commit`. SE's guard logged 9 "warned" events for that (a commit on the default branch) and let it through. SE's own commit path was not used.
- In the other 14 checkpoints the agent called no `se` command at all. So even with `se` on the PATH, the process would not have run: cause 1 comes first.

## 3. The regression gap is old misses carried forward, not broken code

- Regression failures, bare / se: 68 / 96 of 888. Per test id (`analysis/regressions-new.jsonl`, `analysis/misses.md`): each arm has exactly 1 new regression, the same test in both (`database_migration` `test_foreign_keys_disabled_during_drop_column`, from checkpoint 3 on). Every other failure is a test that already failed at its own checkpoint and stayed failing. No code broke later in either arm.
- So the +28 is misses counted again: 7 tests se missed at `file_backup` checkpoint 1 count at checkpoints 2, 3 and 4 (+21), and 4 tests missed at `database_migration` checkpoint 2 count at 3, 4 and 5 (+12).
- Where se failed and bare passed (never the reverse), 3 causes:
  - `file_backup` checkpoint 1, 7 tests, **feature**: se runs each due job once per window and reports `--now` as the run time. The spec wants one run per trigger time inside the window. The se agent saw that the point was open and decided it alone. Its final answer, under "Where I had to choose (the spec doesn't settle these)", says: "One run per job: each due job runs once, even if it would trigger twice". SE's guidance tells it to do this: take a reading, write it as an assumption, say so. It did not ask the person; the stub would have answered "Your call" in any case.
  - `database_migration` checkpoint 2, 4 tests, **format**: the `operation_applied` event of a backfill lacks the field `column`.
  - `file_backup` checkpoint 4, 13 new tests, **format**: `JOB_COMPLETED` in pack mode lacks `files_skipped_unchanged` and `dest_state_files`, which the checkpoint's spec examples show.
- How sure: n = 1. Three misses decide the whole gap. With one more run each, the order could flip.
- Learning for the bench: report new regressions per checkpoint. The ledger's `regress_fail` counts carried misses again at every later checkpoint.
- Learning for SE: a recorded assumption did not prevent a wrong reading. No SE step compared the assumption with the spec's examples. This is a candidate, not a proven cause: bare made the right reading without any process.

## 4. Verbosity: defensive boilerplate per problem, not comments

- Summed over 18 checkpoints, se has fewer flagged lines: bare 4868 of 11559 (0.421), se 4160 of 11294 (0.368). Only the median is higher in se (0.352 against 0.293).
- Per problem, bare / se: `database_migration` 0.56-0.61 / 0.27-0.34; `eve_route_planner` 0.12-0.27 / 0.20-0.41; `execution_server` 0.28-0.36 / 0.43-0.55; `file_backup` 0.24-0.29 / 0.31-0.41.
- What makes the difference (`analysis/verbosity-rules.md`): in the 13 checkpoints where se is more verbose, se has 956 more flagged lines. Most are defensive: functions with 3 or more try/except blocks (+199 lines no other rule flags), f-string raises (+189), duplicate structure (+58), repeated if/continue (+55). In `database_migration`, bare is the defensive one: the f-string raise rule alone flags 803 lines.
- Not comments or docstrings: scb-check 0.1.3 has no rule for them. Its one comment rule (section banners) fired 108 times in bare and 54 in se.
- Why: SE's process did not run (section 1), and SE's guidance says nothing about defensive code. The difference is how one agent run happened to write each problem. It flips between problems.
- How sure: a bootstrap over the 4 problems gives a 95% interval of -0.20 to +0.16 for the mean difference. In the spike, two bare runs of `file_backup` checkpoint 1 scored 0.164 and 0.433 (not in quite the same workspace). The gap is noise at n = 1.

## 5. Cost: no difference beyond noise

- bare $10.32, se $9.65, 18 checkpoints each. Per checkpoint the cost moves by more than the arm gap. Noise at n = 1.
- Equal cost means little here. SE's process did not run, so its cost is not in these numbers.

## 6. Other SE findings

- `RUNME setup install` exits with code 1 headless (it ends by starting an interactive session), and it asks for a Git identity on stdin.
- In a folder without Git, SE starts in foreign mode and writes nothing (the spike's `se-foreign` run).
- SessionStart logs `harness_version=unknown`.

## 7. Benchmark set-up learnings (not SE)

- Both arms ran at the same time and shared /tmp and ports. The agents of both arms used the same scratch paths, for example `/tmp/t/s.yaml` in `pilot-se/file_backup/checkpoint_3`. No error from this is in the transcripts, but stage 2 needs a /tmp and a port range per lane.
- The agent's PATH began with the harness's own virtual environment.
- The agent ran on the host, not in the benchmark container.

## Change-request candidates for SE, ranked by impact

The same list as in the ICAE-Bench learnings; this pilot adds evidence to items 1 to 3, and item 4 below.

1. Kickoff on a build request (18 of 18 checkpoints skipped it).
2. `se` on the PATH, checked by SessionStart (4 of 4 calls failed).
3. Headless install: no interactive session at the end, exit 0, Git identity from a flag or the environment.
4. **Check assumptions against the given examples.** Before the build, compare each assumption with the spec's examples and expected outputs (the `file_backup` miss). Weak evidence, n = 1.
5. SE's commit path: when the agent commits with plain Git on the default branch, the guard's answer names `se checkpoint` as the remedy (9 warnings, no change in behaviour).
6. SessionStart reports the harness version.
