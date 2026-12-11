# Erosion and verbosity on program files only (stage 2)

Analysis of the existing stage-2 snapshots. No new run, no model call.
Script: `se/bench/scb/harness/quality_program_only.py`, run with scb-check 0.1.3 (`uvx --from scb-check==0.1.3`).
Data: `quality-program-only.jsonl`, one row per checkpoint (384 rows).

## Method

- SCB's erosion and verbosity cover every Python file scb-check finds in the snapshot, test files included.
- "Program only" runs the same scb-check analysis without test files: `test_*.py`, `*_test.py`, `conftest.py` and every file under a folder named `test` or `tests`.
- Check: on all files, the script gives SCB's stored erosion and verbosity exactly (366 of 366 rows that have them).
- Test LOC is scb-check's SLOC count of the test files. Test functions are `def` or `async def` names that start with `test`.

## Results

- **Erosion stays lower in se on program files only.** Median: bare 0.778, se 0.739 (SCB: 0.783 vs 0.693).
  Paired: se is lower in 133 of 192 pairs; the median difference is -0.025 (SCB: -0.068).
- **Verbosity: most of the se advantage was test code.** Median: bare 0.334, se 0.342 (SCB: 0.341 vs 0.284).
  Paired: se is lower in 114 of 192 pairs; the median difference is -0.022 (SCB: -0.075).
- So about two thirds of SCB's quality gap came from test files. A small gap stays on program files, in both halves.
- **Who writes tests:**
  - se wrote test files in 134 of 192 checkpoints, in all 12 problems: 47797 test LOC and 3424 test functions.
  - bare wrote test files only in dynamic_buffer (8 checkpoints, runs 2 and 3): 5341 LOC in `tests/`.
    They are scripts with no `test*` functions. In the dev half, bare wrote no tests (as you said).

## scb-check fault: 18 checkpoints without SCB values

- SCB has no erosion or verbosity for 18 bare checkpoints: mocked_http runs 2 and 3 (all 8 checkpoints each) and dynamic_buffer run 2, cp3 and cp4.
- Cause: the agent's code holds U+2028 or U+2029 inside string literals (`hmock.py`, `tests/native_parity.py`).
  Python accepts them. But scb-check 0.1.3 splits the file with `str.splitlines()` before it tokenizes it, and the tokenizer then sees an unclosed string.
- So the stage-2 headline medians leave these 18 bare rows out.
- Here, the script analyses a copy in which these characters are written as escapes: the same code on the same lines.
  The rows name the files in `escaped_line_breaks_in`. The "SCB" columns below keep SCB's stored values, so they leave the 18 rows out.

## Per arm and half

| Group | Checkpoints | Erosion, SCB | Erosion, program only | Verbosity, SCB | Verbosity, program only | Checkpoints with test files | Test LOC | Test functions |
|---|---|---|---|---|---|---|---|---|
| bare, dev | 84 | 0.758 | 0.758 | 0.426 | 0.426 | 0 | 0 | 0 |
| se, dev | 84 | 0.639 | 0.705 | 0.299 | 0.387 | 48 | 12648 | 994 |
| bare, held_out | 108 | 0.819 | 0.804 | 0.307 | 0.307 | 8 | 5341 | 0 |
| se, held_out | 108 | 0.739 | 0.759 | 0.279 | 0.314 | 86 | 35149 | 2430 |
| bare, all | 192 | 0.783 | 0.778 | 0.341 | 0.334 | 8 | 5341 | 0 |
| se, all | 192 | 0.693 | 0.739 | 0.284 | 0.342 | 134 | 47797 | 3424 |

## Per arm and run

| Group | Checkpoints | Erosion, SCB | Erosion, program only | Verbosity, SCB | Verbosity, program only | Checkpoints with test files | Test LOC | Test functions |
|---|---|---|---|---|---|---|---|---|
| bare, run 1 | 64 | 0.786 | 0.786 | 0.344 | 0.344 | 0 | 0 | 0 |
| bare, run 2 | 64 | 0.794 | 0.789 | 0.334 | 0.303 | 4 | 3008 | 0 |
| bare, run 3 | 64 | 0.756 | 0.756 | 0.317 | 0.327 | 4 | 2333 | 0 |
| se, run 1 | 64 | 0.679 | 0.720 | 0.241 | 0.345 | 50 | 18548 | 1372 |
| se, run 2 | 64 | 0.686 | 0.745 | 0.312 | 0.318 | 45 | 13404 | 1030 |
| se, run 3 | 64 | 0.723 | 0.749 | 0.284 | 0.360 | 39 | 15845 | 1022 |

## Per problem (3 runs together)

| Group | Checkpoints | Erosion, SCB | Erosion, program only | Verbosity, SCB | Verbosity, program only | Checkpoints with test files | Test LOC | Test functions |
|---|---|---|---|---|---|---|---|---|
| circuit_eval (held_out), bare | 24 | 0.876 | 0.876 | 0.319 | 0.319 | 0 | 0 | 0 |
| circuit_eval (held_out), se | 24 | 0.775 | 0.824 | 0.151 | 0.181 | 16 | 7319 | 624 |
| database_migration (dev), bare | 15 | 0.766 | 0.766 | 0.436 | 0.436 | 0 | 0 | 0 |
| database_migration (dev), se | 15 | 0.655 | 0.727 | 0.273 | 0.393 | 10 | 4853 | 283 |
| dynamic_buffer (held_out), bare | 12 | 0.836 | 0.870 | 0.216 | 0.223 | 8 | 5341 | 0 |
| dynamic_buffer (held_out), se | 12 | 0.819 | 0.862 | 0.227 | 0.259 | 12 | 6761 | 11 |
| etl_pipeline (dev), bare | 15 | 0.789 | 0.789 | 0.547 | 0.547 | 0 | 0 | 0 |
| etl_pipeline (dev), se | 15 | 0.653 | 0.749 | 0.440 | 0.564 | 10 | 1931 | 245 |
| eve_route_planner (dev), bare | 9 | 0.779 | 0.779 | 0.123 | 0.123 | 0 | 0 | 0 |
| eve_route_planner (dev), se | 9 | 0.772 | 0.830 | 0.364 | 0.364 | 3 | 272 | 34 |
| execution_server (dev), bare | 18 | 0.798 | 0.798 | 0.484 | 0.484 | 0 | 0 | 0 |
| execution_server (dev), se | 18 | 0.646 | 0.668 | 0.370 | 0.437 | 12 | 2348 | 200 |
| file_backup (dev), bare | 12 | 0.756 | 0.756 | 0.412 | 0.412 | 0 | 0 | 0 |
| file_backup (dev), se | 12 | 0.649 | 0.702 | 0.136 | 0.153 | 8 | 1918 | 140 |
| file_query_tool (held_out), bare | 15 | 0.831 | 0.831 | 0.302 | 0.302 | 0 | 0 | 0 |
| file_query_tool (held_out), se | 15 | 0.791 | 0.817 | 0.236 | 0.262 | 15 | 4157 | 447 |
| log_query (held_out), bare | 15 | 0.778 | 0.778 | 0.222 | 0.222 | 0 | 0 | 0 |
| log_query (held_out), se | 15 | 0.626 | 0.678 | 0.283 | 0.385 | 15 | 4094 | 529 |
| mocked_http (held_out), bare | 24 | 0.766 | 0.751 | 0.340 | 0.318 | 0 | 0 | 0 |
| mocked_http (held_out), se | 24 | 0.698 | 0.713 | 0.319 | 0.349 | 16 | 6756 | 461 |
| mvvault (held_out), bare | 18 | 0.692 | 0.692 | 0.547 | 0.547 | 0 | 0 | 0 |
| mvvault (held_out), se | 18 | 0.523 | 0.550 | 0.310 | 0.399 | 12 | 6062 | 358 |
| pwd_manager (dev), bare | 15 | 0.303 | 0.303 | 0.195 | 0.195 | 0 | 0 | 0 |
| pwd_manager (dev), se | 15 | 0.341 | 0.388 | 0.152 | 0.171 | 5 | 1326 | 92 |

## Paired (same problem, checkpoint and run)

- Erosion, program only, dev: se lower in 46 of 84 pairs; median se minus bare -0.019.
- Erosion, program only, held_out: se lower in 87 of 108 pairs; median se minus bare -0.030.
- Erosion, program only, all: se lower in 133 of 192 pairs; median se minus bare -0.025.
- Verbosity, program only, dev: se lower in 53 of 84 pairs; median se minus bare -0.020.
- Verbosity, program only, held_out: se lower in 61 of 108 pairs; median se minus bare -0.023.
- Verbosity, program only, all: se lower in 114 of 192 pairs; median se minus bare -0.022.
- Erosion, SCB, dev: se lower in 55 of 84 pairs; median se minus bare -0.049.
- Erosion, SCB, held_out: se lower in 78 of 90 pairs; median se minus bare -0.072.
- Erosion, SCB, all: se lower in 133 of 174 pairs; median se minus bare -0.068.
- Verbosity, SCB, dev: se lower in 69 of 84 pairs; median se minus bare -0.072.
- Verbosity, SCB, held_out: se lower in 65 of 90 pairs; median se minus bare -0.078.
- Verbosity, SCB, all: se lower in 134 of 174 pairs; median se minus bare -0.075.
