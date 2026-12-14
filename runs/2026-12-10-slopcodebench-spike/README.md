# SlopCodeBench spike: bare against SE, file_backup checkpoint 1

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

Run two starts of the workspace. "Git start" uses the configs as they are (`git_init` and `se_new` true). "No Git" sets `git_init: false` and `se_new: false` in both agent configs; the se arm then runs as `se-foreign`.

```sh
for arm in bare se; do
  uv run python /home/user/bench/harness/se/bench/scb/harness/run_scb.py run --agent $C/agent-$arm.yaml \
    --environment $C/env-host.yaml --prompt $C/just-solve-done.jinja --model anthropic/opus-5.5 -key SCB_DUMMY \
    --problem file_backup --no-live-progress save_dir=/home/user/bench/runs/spike-$arm
done
python3 /home/user/bench/harness/se/bench/scb/harness/measure.py ledger.jsonl bare=/home/user/bench/runs/spike-bare se=/home/user/bench/runs/spike-se
```

How the spike stopped after checkpoint 1: not kept.

## Results

Source: [`ledger.jsonl`](ledger.jsonl). One run per arm and start. Minutes and USD are sums.

| Problem | Arm | Checkpoints | Strict solved | Core solved | Tests passed | Tokens in / out | Minutes | USD |
|---|---|---|---|---|---|---|---|---|
| file_backup, Git start | bare | 1 | 0 | 1 | 28/32 (88%) | 177k / 9k | 1.2 | 0.36 |
| file_backup, Git start | se | 1 | 0 | 1 | 28/32 (88%) | 165k / 9k | 1.3 | 0.33 |
| file_backup, no Git | bare | 1 | 0 | 1 | 24/32 (75%) | 134k / 7k | 1.1 | 0.31 |
| file_backup, no Git | se-foreign | 1 | 0 | 1 | 28/32 (88%) | 132k / 10k | 1.4 | 0.47 |
| **all** | **bare** | 2 | 0 | 2 | 52/64 (81%) | 311k / 16k | 2.3 | 0.68 |
| **all** | **se** | 1 | 0 | 1 | 28/32 (88%) | 165k / 9k | 1.3 | 0.33 |
| **all** | **se-foreign** | 1 | 0 | 1 | 28/32 (88%) | 132k / 10k | 1.4 | 0.47 |
