# SlopCodeBench stage 2: bare against SE, 12 problems, 3 runs

## What ran

| Item | Version |
|---|---|
| Benchmark | SlopCodeBench, https://github.com/SprocketLab/slop-code-bench at `de70a479acce7b565d2d0c772f48d7c881c15510` |
| Problems | https://github.com/gabeorlanski/scb-problems at `9cd9ca3a51c3d3e2a99d2488a25baf73a2204451` |
| SE | `e82b02f3218adc5c8d0112ab53aa8c440def0198` (branch `concept-research`) |
| Harness | `se/bench/scb` on branch `bench/scb-pilot` at `277d1e19f565468235d9c89dab71e74317f26584` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode acceptEdits` with allowed tools |
| Model under test | `claude-opus-5-5`, default effort |
| Simulated person | stub answer "Your call. Decide, and note your decision.", no model |
| Evaluation | SlopCodeBench container image (python3.12, `uv`), host network; code quality by `scb-check` 0.1.3 |
| Tools | Go, `dockerd`, `uv`, Python 3, `unshare` |
| Adapter | version 1 (`86b6f4c`) for 10 problems; version 2 (`0638d9e`) for circuit_eval and dynamic_buffer |
| Limits | 15 USD and 2400 s per checkpoint; 8 stub answers at most; 4 lanes |

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/scb/README.md` on branch `bench/scb-pilot`:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/scb-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness 277d1e19f565468235d9c89dab71e74317f26584
cd /home/user/bench
git clone https://github.com/SprocketLab/slop-code-bench && git -C slop-code-bench checkout de70a479acce7b565d2d0c772f48d7c881c15510
git clone https://github.com/gabeorlanski/scb-problems && git -C scb-problems checkout 9cd9ca3a51c3d3e2a99d2488a25baf73a2204451
(cd slop-code-bench && uv sync && cp ../harness/se/bench/scb/harness/configs/opus-5.5.yaml configs/models/)
git -C /home/user/SE worktree add --detach /home/user/bench/se-stage2 e82b02f3218adc5c8d0112ab53aa8c440def0198
git -C /home/user/SE worktree add --detach /home/user/bench/scb-v1 86b6f4c && (cd scb-v1/se && CGO_ENABLED=0 go build -o /home/user/bench/bin/scb ./bench/scb)
(cd harness/se && CGO_ENABLED=0 go build -o /home/user/bench/bin-v2/scb ./bench/scb)
setsid nohup dockerd > /tmp/dockerd.log 2>&1 < /dev/null &
cd /home/user/bench/slop-code-bench
export SCBENCH_PROBLEMS_PATH=/home/user/bench/scb-problems SCB_DUMMY=unused
C=/home/user/bench/harness/se/bench/scb/harness/configs
```

Run the gate, then the 72 jobs. The split is [`stage2-split-scb.json`](stage2-split-scb.json).

```sh
cd /home/user/bench/harness/se/bench/scb/harness
python3 stage2.py --out /home/user/bench/stage2-gate2 --se-dir /home/user/bench/se-stage2 --problems file_backup --arms se --runs 1 --lanes 1
python3 stage2_ledger.py /home/user/bench/stage2-gate2 /home/user/bench/stage2-gate2/gate-ledger.jsonl
python3 gate_check.py /home/user/bench/stage2-gate2 /home/user/bench/stage2-gate2/gate-ledger.jsonl
setsid nohup python3 stage2.py --out /home/user/bench/stage2 --se-dir /home/user/bench/se-stage2 --lanes 4 \
  --split /home/user/SE/runs/2026-12-11-slopcodebench-stage2/stage2-split-scb.json \
  --adapter2-problems circuit_eval,dynamic_buffer >> /home/user/bench/stage2/stage2.out 2>&1 < /dev/null &
python3 stage2_results.py /home/user/bench/out/scb-stage2
uvx --from scb-check==0.1.3 python quality_program_only.py /home/user/bench/out/scb-stage2/ledger.jsonl /home/user/bench/stage2 /home/user/bench/out/scb-stage2/quality.jsonl
```

## Results

Source: the run ledger (787 KB, not kept; its numbers are in this table and in [`report-numbers.md`](report-numbers.md)). Counts are checkpoints over 3 runs; minutes and USD are sums. Faulted and cut runs are not in the table: see [`costs.json`](costs.json).

| Problem | Arm | Checkpoints | Strict solved | Core solved | Tests passed | Tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| circuit_eval (held_out) | bare | 24 | 14 | 22 | 8374/8490 (99%) | 12.52M / 471k | 76.1 | 20.58 |
| circuit_eval (held_out) | se | 24 | 16 | 24 | 8478/8490 (100%) | 38.74M / 761k | 129.3 | 35.80 |
| database_migration (dev) | bare | 15 | 3 | 6 | 1187/1326 (90%) | 7.80M / 326k | 44.6 | 13.78 |
| database_migration (dev) | se | 15 | 3 | 8 | 1235/1326 (93%) | 17.89M / 518k | 75.2 | 21.27 |
| dynamic_buffer (held_out) | bare | 12 | 1 | 6 | 879/1068 (82%) | 63.56M / 1.07M | 416.4 | 46.23 |
| dynamic_buffer (held_out) | se | 12 | 1 | 5 | 868/1068 (81%) | 110.24M / 1.54M | 325.0 | 71.76 |
| etl_pipeline (dev) | bare | 15 | 2 | 15 | 1560/1587 (98%) | 2.76M / 135k | 18.6 | 6.10 |
| etl_pipeline (dev) | se | 15 | 0 | 15 | 1566/1587 (99%) | 13.02M / 297k | 47.4 | 13.50 |
| eve_route_planner (dev) | bare | 9 | 3 | 9 | 184/231 (80%) | 4.51M / 196k | 38.5 | 7.54 |
| eve_route_planner (dev) | se | 9 | 3 | 9 | 180/231 (78%) | 11.29M / 357k | 74.6 | 13.57 |
| execution_server (dev) | bare | 18 | 0 | 14 | 1779/1824 (98%) | 3.10M / 118k | 17.0 | 5.97 |
| execution_server (dev) | se | 18 | 0 | 12 | 1765/1824 (97%) | 12.23M / 252k | 39.1 | 12.50 |
| file_backup (dev) | bare | 12 | 0 | 11 | 526/717 (73%) | 1.91M / 81k | 11.6 | 4.11 |
| file_backup (dev) | se | 12 | 0 | 12 | 563/717 (79%) | 11.13M / 252k | 37.1 | 11.23 |
| file_query_tool (held_out) | bare | 15 | 4 | 13 | 798/828 (96%) | 19.05M / 561k | 92.3 | 23.09 |
| file_query_tool (held_out) | se | 15 | 2 | 13 | 791/828 (96%) | 33.49M / 698k | 120.9 | 30.07 |
| log_query (held_out) | bare | 15 | 8 | 15 | 3690/3714 (99%) | 5.55M / 273k | 37.5 | 10.75 |
| log_query (held_out) | se | 15 | 5 | 15 | 3693/3714 (99%) | 23.44M / 526k | 78.9 | 22.68 |
| mocked_http (held_out) | bare | 24 | 0 | 18 | 2227/2682 (83%) | 23.87M / 748k | 142.2 | 31.48 |
| mocked_http (held_out) | se | 24 | 0 | 17 | 2196/2682 (82%) | 47.65M / 1.00M | 151.5 | 44.68 |
| mvvault (held_out) | bare | 18 | 2 | 14 | 1717/1803 (95%) | 5.62M / 219k | 31.1 | 10.15 |
| mvvault (held_out) | se | 18 | 1 | 15 | 1730/1803 (96%) | 23.87M / 484k | 72.1 | 22.78 |
| pwd_manager (dev) | bare | 15 | 0 | 3 | 1652/2361 (70%) | 5.63M / 181k | 29.1 | 8.24 |
| pwd_manager (dev) | se | 15 | 0 | 3 | 1630/2361 (69%) | 14.83M / 352k | 64.2 | 15.56 |
| **all** | **bare** | 192 | 37 | 146 | 24573/26631 (92%) | 155.89M / 4.38M | 955.0 | 188.02 |
| **all** | **se** | 192 | 31 | 148 | 24695/26631 (93%) | 357.83M / 7.03M | 1215.2 | 315.40 |
