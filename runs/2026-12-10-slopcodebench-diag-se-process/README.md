# SlopCodeBench diagnostic: arm se-process on file_backup

## What ran

| Item | Version |
|---|---|
| Benchmark | SlopCodeBench, https://github.com/SprocketLab/slop-code-bench at `de70a479acce7b565d2d0c772f48d7c881c15510` |
| Problems | https://github.com/gabeorlanski/scb-problems at `9cd9ca3a51c3d3e2a99d2488a25baf73a2204451` |
| SE | `7784d2c2a24bb14e7546f91351e6f79bf581726e` (tag `iteration-1`, SE 7.2.0) |
| Harness | `se/bench/scb` on branch `bench/scb-pilot` at `5acb33ad65963b07841ba4804204a39af52f3de6` |
| Agent CLI | `claude` 2.1.341, `claude -p`, `--permission-mode acceptEdits` with allowed tools |
| Model under test | `claude-opus-5-5`, default effort |
| Simulated person | stub answer "Your call. Decide, and note your decision.", no model |
| Evaluation | SlopCodeBench container image (python3.12, `uv`), host network; code quality by `scb-check` 0.1.3 |
| Tools | Go, `dockerd`, `uv`, Python 3, `unshare` |
| Limits | 15 USD and 2400 s per checkpoint; 8 stub answers at most |

The arm `se-process` is the pilot's se arm, plus `se` first on the agent's PATH and one prompt sentence to follow SE's process.

## Reproduce

Set-up (once, outside the repository). Follow "Set-up from nothing" in `se/bench/scb/README.md` on branch `bench/scb-pilot`:

```sh
mkdir -p /home/user/bench
git -C /home/user/SE fetch origin bench/scb-pilot && git -C /home/user/SE worktree add --detach /home/user/bench/harness 5acb33ad65963b07841ba4804204a39af52f3de6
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

Run (one problem, 4 checkpoints, one arm):

```sh
uv run python /home/user/bench/harness/se/bench/scb/harness/run_scb.py run --agent $C/agent-se-process.yaml --environment $C/env-host.yaml \
  --prompt $C/just-solve-process.jinja --model anthropic/opus-5.5 -key SCB_DUMMY --problem file_backup -n 1 \
  --no-live-progress save_dir=/home/user/bench/runs/diag-se-process
python3 /home/user/bench/harness/se/bench/scb/harness/measure.py ledger.jsonl se-process=/home/user/bench/runs/diag-se-process
```

## Results

Source: [`ledger.jsonl`](ledger.jsonl). One run. Compare with the bare and se rows of file_backup in the pilot record.

| Problem | Checkpoint | Arm | Strict solved | Tests passed | Tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|
| file_backup | checkpoint_1 | se-process | no | 28/32 (88%) | 1.07M / 32k | 4.5 | 1.22 |
| file_backup | checkpoint_2 | se-process | no | 41/50 (82%) | 1.70M / 31k | 4.5 | 1.45 |
| file_backup | checkpoint_3 | se-process | no | 53/68 (78%) | 952k / 14k | 2.1 | 0.80 |
| file_backup | checkpoint_4 | se-process | no | 70/89 (79%) | 1.28M / 21k | 3.0 | 1.09 |
