# SlopCodeBench pilot: bare against SE, 4 problems

## What ran

| Item | Version |
|---|---|
| Benchmark | SlopCodeBench, https://github.com/SprocketLab/slop-code-bench at `de70a479acce7b565d2d0c772f48d7c881c15510` |
| Problems | https://github.com/gabeorlanski/scb-problems at `9cd9ca3a51c3d3e2a99d2488a25baf73a2204451` |
| SE | `7784d2c2a24bb14e7546f91351e6f79bf581726e` (tag `iteration-1`, SE 7.2.0) |
| Harness | `se/bench/scb` on branch `bench/scb-pilot` at `33c4662a26779a32d9ce24ab13a942d1e071ce05` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode acceptEdits` with allowed tools |
| Model under test | `claude-opus-5-5`, default effort |
| Simulated person | stub answer "Your call. Decide, and note your decision.", no model |
| Evaluation | SlopCodeBench container image (python3.12, `uv`), host network; code quality by `scb-check` 0.1.3 |
| Tools | Go, `dockerd`, `uv`, Python 3, `unshare` |
| Limits | 15 USD and 2400 s per checkpoint; 8 stub answers at most |

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/scb/README.md` on branch `bench/scb-pilot`:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/scb-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness 33c4662a26779a32d9ce24ab13a942d1e071ce05
cd /home/user/bench
git clone https://github.com/SprocketLab/slop-code-bench && git -C slop-code-bench checkout de70a479acce7b565d2d0c772f48d7c881c15510
git clone https://github.com/gabeorlanski/scb-problems && git -C scb-problems checkout 9cd9ca3a51c3d3e2a99d2488a25baf73a2204451
(cd slop-code-bench && uv sync && cp ../harness/se/bench/scb/harness/configs/opus-5.5.yaml configs/models/)
git -C /home/user/SE worktree add --detach /home/user/bench/se-frozen 7784d2c2a24bb14e7546f91351e6f79bf581726e
(cd /home/user/bench/se-frozen/se && CGO_ENABLED=0 GOTOOLCHAIN=auto go build -buildvcs=false -o ../bin/ ./cmd/runme ./cmd/se)
(cd harness/se && CGO_ENABLED=0 go build -o /home/user/bench/bin/scb ./bench/scb)
setsid nohup dockerd > /tmp/dockerd.log 2>&1 < /dev/null &
cd /home/user/bench/slop-code-bench
export SCBENCH_PROBLEMS_PATH=/home/user/bench/scb-problems SCB_DUMMY=unused
C=/home/user/bench/harness/se/bench/scb/harness/configs
```

Run (both arms at the same time, 2 problems at a time per arm):

```sh
for arm in bare se; do (uv run python /home/user/bench/harness/se/bench/scb/harness/run_scb.py run --agent $C/agent-$arm.yaml \
  --environment $C/env-host.yaml --prompt $C/just-solve-done.jinja --model anthropic/opus-5.5 -key SCB_DUMMY \
  --problem file_backup --problem execution_server --problem database_migration --problem eve_route_planner \
  -n 2 --no-live-progress save_dir=/home/user/bench/runs/pilot-$arm > /home/user/bench/runs/pilot-$arm.log 2>&1 &); done
python3 /home/user/bench/harness/se/bench/scb/harness/measure.py ledger.jsonl bare=/home/user/bench/runs/pilot-bare se=/home/user/bench/runs/pilot-se
python3 /home/user/bench/harness/se/bench/scb/harness/report.py ledger.jsonl
```

## Results

Source: [`ledger.jsonl`](ledger.jsonl). One run per problem and arm. Counts are checkpoints; minutes and USD are sums.

| Problem | Arm | Checkpoints | Strict solved | Core solved | Tests passed | Tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| database_migration | bare | 5 | 1 | 2 | 406/442 (92%) | 3.03M / 105k | 14.4 | 4.43 |
| database_migration | se | 5 | 1 | 2 | 390/442 (88%) | 2.02M / 96k | 13.5 | 4.01 |
| eve_route_planner | bare | 3 | 1 | 3 | 59/77 (77%) | 1.45M / 73k | 13.4 | 2.73 |
| eve_route_planner | se | 3 | 1 | 3 | 61/77 (79%) | 1.30M / 54k | 14.1 | 2.12 |
| execution_server | bare | 6 | 0 | 4 | 590/608 (97%) | 898k / 37k | 5.5 | 1.83 |
| execution_server | se | 6 | 0 | 5 | 596/608 (98%) | 961k / 42k | 6.2 | 2.01 |
| file_backup | bare | 4 | 0 | 4 | 193/239 (81%) | 608k / 26k | 3.8 | 1.34 |
| file_backup | se | 4 | 0 | 3 | 152/239 (64%) | 763k / 32k | 4.6 | 1.51 |
| **all** | **bare** | 18 | 2 | 13 | 1248/1366 (91%) | 5.98M / 241k | 37.1 | 10.32 |
| **all** | **se** | 18 | 2 | 13 | 1199/1366 (88%) | 5.04M / 224k | 38.3 | 9.65 |
