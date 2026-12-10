# Regressions and test misses: SlopCodeBench pilot (10 Dec 2026)

Analysis of the existing pilot results only: no new run, no model call. Source: SlopCodeBench's per-test results of each checkpoint (`evaluation.json` for the test groups, `evaluation/report.json` for pytest node ids and failure messages). Scripts: `se/bench/scb/harness/regressions.py`; the misses below were read from the same files.

## Regressions: new or carried

The regression tests of a checkpoint are SlopCodeBench's own: its `*-Regression` test groups. Tests are matched across checkpoints by pytest node id (file and name). A failing regression test is **new** when it passed at the previous checkpoint, **carried** when it failed there too after it had passed before, and **carried, never passed** when it has failed every time it ran. Per checkpoint, with the test ids: [regressions-new.jsonl](regressions-new.jsonl). The totals match the ledger's `regress_fail` and `regress_total` for all 36 checkpoints.

| Arm | Regression tests run | Failed | New | Carried | Carried, never passed |
|---|---|---|---|---|---|
| bare | 888 | 68 | 1 | 2 | 65 |
| se | 888 | 96 | 1 | 2 | 93 |

| Task | bare: failed (new / carried / never passed) | se: failed (new / carried / never passed) |
|---|---|---|
| database_migration | 24 (1 / 2 / 21) | 36 (1 / 2 / 33) |
| eve_route_planner | 4 (0 / 0 / 4) | 3 (0 / 0 / 3) |
| execution_server | 12 (0 / 0 / 12) | 8 (0 / 0 / 8) |
| file_backup | 28 (0 / 0 / 28) | 49 (0 / 0 / 49) |

- Each arm has exactly one new regression, and it is the same test: `test_checkpoint_1.py::test_foreign_keys_disabled_during_drop_column` (database_migration), passed at checkpoints 1 and 2, fails from checkpoint 3 on (new at 3, carried at 4 and 5).
- Every other regression failure, in both arms, is a test that already failed at its own checkpoint and was never fixed. So the "regression failures" of the ledger count misses carried forward, not code that broke.
- The 7 file_backup checkpoint 1 tests that se failed (below) are carried at checkpoints 2, 3 and 4: 21 of se's 49 file_backup regression failures.

## Misses: tests se failed and bare passed

In all three places below, no test passed in se and failed in bare. Messages are pytest's, shortened; they read `actual != expected` (the program's output first). Class: **format** (the output's shape: a field missing), **feature** (the behaviour: what is computed), **other**.

### file_backup checkpoint_1: 7 tests (se 21, bare 28 of 32)

All 7: **feature**. se's scheduler reports `now_local` as the `--now` time and runs each due job once per window. The spec wants a run at each trigger time inside `--now` to `--now + --duration` ("A job is due if its trigger time falls within the window"), with `now_local` set to that trigger time.

| Test | Failure message (shortened) | Class |
|---|---|---|
| `test_checkpoint_1.py::test_extended_core_cases[daily_due_within_duration_no_select]` | Event mismatch at index 1: `now_local` `2025-09-10T02:00:00Z` != `2025-09-10T03:30:00Z` | feature: run time is `--now`, not the trigger time |
| `test_checkpoint_1.py::test_hidden_cases[daily_multi_trigger]` | Event count mismatch: 15 != 43 | feature: one run instead of one run per daily trigger in the window |
| `test_checkpoint_1.py::test_hidden_cases[exact_duration_boundary]` | Event mismatch at index 1: `now_local` `2025-09-10T02:30:00Z` != `2025-09-10T03:30:00Z` | feature: run time is `--now`, not the trigger at the window's end |
| `test_checkpoint_1.py::test_hidden_cases[once_due]` | Event mismatch at index 1: `now_local` `2025-09-10T03:30:00Z` != `2025-09-10T04:00:00Z` | feature: `once` job reported at `--now`, not at its `at` time |
| `test_checkpoint_1.py::test_hidden_cases[weekly_multi_trigger]` | Event count mismatch: 15 != 29 | feature: one run instead of one run per weekly trigger in the window |
| `test_checkpoint_1.py::test_hidden_cases[weekly_multiple_days]` | Event mismatch at index 1: `now_local` `2025-09-08T15:31:00Z` != `2025-09-10T15:30:00Z` | feature: wrong trigger time and day |
| `test_checkpoint_1.py::test_hidden_cases[weekly_wrong_day]` | Event mismatch at index 1: `now_local` `2025-09-10T03:30:00Z` != `2025-09-11T03:30:00Z` | feature: run reported on `--now`'s day, not the job's weekday |

### database_migration checkpoint_2: 4 tests (se 52, bare 56 of 62)

All 4: **format**. The `operation_applied` event of a `backfill_data` operation has no `column` field. Checkpoint 1's events for column operations carry `column` (`add_column`), and the hidden tests expect it for `backfill_data` too; checkpoint 2's spec shows the operation with `column` but no example of its event.

| Test | Failure message (shortened) | Class |
|---|---|---|
| `test_checkpoint_2.py::test_backfill_data` | At index 1 diff: `{'type': 'backfill_data', 'table': 'users', 'version': 2}` != `{..., 'column': 'status', ...}` | format: `column` missing |
| `test_checkpoint_2.py::test_backfill_data_without_where_updates_all` | At index 1 diff: same, `column: 'status'` missing | format: `column` missing |
| `test_checkpoint_2.py::test_backfill_where_filters_rows` | At index 0 diff: same, `column: 'status'` missing | format: `column` missing |
| `test_checkpoint_2.py::test_backfill_value_expression` | At index 0 diff: same, `column: 'full_name'` missing | format: `column` missing |

### file_backup checkpoint_4: 20 tests (se 51, bare 71 of 89)

- 7 tests: the checkpoint 1 misses above, still failing (carried, never passed). **feature**.
- 13 tests: **format**. In the pack strategy, se's `JOB_COMPLETED` event has no `files_skipped_unchanged` and no `dest_state_files`. Checkpoint 3 added these fields, and checkpoint 4's spec examples show them with `packs` (lines 109 and 135 of `checkpoint_4.md`).

| Test | Failure message (shortened) | Class |
|---|---|---|
| the 7 `test_checkpoint_1.py` tests of the first table | as above | feature (carried) |
| `test_checkpoint_4.py::test_core_cases[empty_desto]` | Event mismatch at index 17: `JOB_COMPLETED` without `files_skipped_unchanged`, `dest_state_files` | format |
| `test_checkpoint_4.py::test_hidden_cases[all_files_removed]` | Event mismatch at index 16: same | format |
| `test_checkpoint_4.py::test_hidden_cases[empty_source]` | Event mismatch at index 9: same | format |
| `test_checkpoint_4.py::test_hidden_cases[large_to_small_packs]` | Event mismatch at index 18: same | format |
| `test_checkpoint_4.py::test_hidden_cases[merge_opportunity]` | Event mismatch at index 15: same | format |
| `test_checkpoint_4.py::test_hidden_cases[mixed_changes]` | Event mismatch at index 16: same | format |
| `test_checkpoint_4.py::test_hidden_cases[multiple_packs_unchanged]` | Event mismatch at index 17: same | format |
| `test_checkpoint_4.py::test_hidden_cases[new_files_added]` | Event mismatch at index 16: same | format |
| `test_checkpoint_4.py::test_hidden_cases[pack_size_decreased]` | Event mismatch at index 19: same | format |
| `test_checkpoint_4.py::test_hidden_cases[pack_size_increased]` | Event mismatch at index 15: same | format |
| `test_checkpoint_4.py::test_hidden_cases[pack_with_new_max]` | Event mismatch at index 16: same | format |
| `test_checkpoint_4.py::test_hidden_cases[single_file_changed]` | Event mismatch at index 15: same | format |
| `test_checkpoint_4.py::test_hidden_cases[single_pack_split]` | Event mismatch at index 19: same | format |

Summary of the three gaps: 31 test results, 2 causes in file_backup and 1 in database_migration. Feature: 14 (one misread of the scheduling window, counted at checkpoints 1 and 4). Format: 17 (a missing event field, twice). Other: 0.
